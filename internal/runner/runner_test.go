package runner

import (
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/emirmrkaljevic/behave/internal/spec"
)

func TestRunBasics(t *testing.T) {
	c := &spec.Case{Args: []string{"-c", "cat in.txt; cat; echo err >&2; exit 3"},
		Stdin: spec.NewBlob([]byte("B")), Files: map[string]string{"in.txt": "A"}}
	o, err := Run("sh", c, time.Second)
	if err != nil {
		t.Fatal(err)
	}
	r := o.Result
	if string(r.Stdout.Bytes()) != "AB" || string(r.Stderr.Bytes()) != "err\n" || r.Exit != 3 {
		t.Fatalf("%q %q %d", r.Stdout.Bytes(), r.Stderr.Bytes(), r.Exit)
	}
}

func TestRunCommandWithArguments(t *testing.T) {
	c := &spec.Case{Args: []string{"two"}}
	o, err := Run("echo one", c, time.Second)
	if err != nil {
		t.Fatal(err)
	}
	if got := string(o.Result.Stdout.Bytes()); got != "one two\n" {
		t.Fatalf("%q", got)
	}
}

func TestRunRelativeScriptArgument(t *testing.T) {
	dir := t.TempDir()
	if err := os.WriteFile(filepath.Join(dir, "tool.sh"), []byte("echo from-script \"$@\"\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	t.Chdir(dir)
	o, err := Run("sh ./tool.sh", &spec.Case{Args: []string{"x"}}, time.Second)
	if err != nil {
		t.Fatal(err)
	}
	if got := string(o.Result.Stdout.Bytes()); got != "from-script x\n" {
		t.Fatalf("%q", got)
	}
}

func TestSplitCommand(t *testing.T) {
	dir := filepath.Join(t.TempDir(), "my tools")
	if err := os.Mkdir(dir, 0o755); err != nil {
		t.Fatal(err)
	}
	spaced := filepath.Join(dir, "prog")
	if err := os.WriteFile(spaced, []byte("#!/bin/sh\n"), 0o755); err != nil {
		t.Fatal(err)
	}
	for _, tc := range []struct {
		in, prog string
		pre      []string
	}{
		{"sed", "sed", nil},
		{"busybox sed", "busybox", []string{"sed"}},
		{"  python3   tool.py ", "python3", []string{"tool.py"}},
		{spaced, spaced, nil},
	} {
		prog, pre := SplitCommand(tc.in)
		if prog != tc.prog || fmt.Sprint(pre) != fmt.Sprint(tc.pre) {
			t.Errorf("SplitCommand(%q) = %q %q", tc.in, prog, pre)
		}
	}
}

func TestTimeout(t *testing.T) {
	c := &spec.Case{Args: []string{"-c", "sleep 5 & sleep 5"}, TimeoutMS: 200}
	start := time.Now()
	o, err := Run("sh", c, 0)
	if err != nil {
		t.Fatal(err)
	}
	if !o.Result.TimedOut || time.Since(start) > 2*time.Second {
		t.Fatalf("timed_out=%v after %v", o.Result.TimedOut, time.Since(start))
	}
}

func TestMissingBinary(t *testing.T) {
	if _, err := Run("behave-no-such-binary", &spec.Case{}, time.Second); err == nil {
		t.Fatal("want error")
	}
}

func TestFilesGetFixedTimes(t *testing.T) {
	c := &spec.Case{Args: []string{"-c", `for f in b.txt a.txt d/c.txt d; do stat -c '%n %Y' "$f"; done`},
		Files: map[string]string{"b.txt": "b", "a.txt": "a", "d/c.txt": "c"}}
	out, err := Run("sh", c, 0)
	if err != nil {
		t.Fatal(err)
	}
	base := FileTime.Unix()
	want := fmt.Sprintf("b.txt %d\na.txt %d\nd/c.txt %d\nd %d\n", base+3600, base, base+7200, base)
	if got := string(out.Result.Stdout.Bytes()); got != want {
		t.Fatalf("got %q want %q", got, want)
	}
}

func TestRelativeCommandPath(t *testing.T) {
	dir := t.TempDir()
	if err := os.WriteFile(filepath.Join(dir, "tool"), []byte("#!/bin/sh\necho ok\n"), 0o755); err != nil {
		t.Fatal(err)
	}
	t.Chdir(dir)
	o, err := Run("./tool", &spec.Case{}, time.Second)
	if err != nil {
		t.Fatal(err)
	}
	if got := string(o.Result.Stdout.Bytes()); got != "ok\n" {
		t.Fatalf("stdout %q", got)
	}
}

func TestRunTracksWrittenFiles(t *testing.T) {
	c := &spec.Case{Args: []string{"-c", "printf new > out.txt; printf changed > a.txt; rm gone.txt; mkdir -p d; printf x > d/y; printf same > keep.txt"},
		Files: map[string]string{"a.txt": "old", "gone.txt": "bye", "keep.txt": "same"}}
	o, err := Run("sh", c, time.Second)
	if err != nil {
		t.Fatal(err)
	}
	r := o.Result
	want := spec.FileMap{"out.txt": "new", "a.txt": "changed", "d/y": "x"}
	if fmt.Sprint(r.Files) != fmt.Sprint(want) || fmt.Sprint(r.Removed) != "[gone.txt]" {
		t.Fatalf("files %v removed %v", r.Files, r.Removed)
	}
}

func TestRunNoFilesWhenNothingWritten(t *testing.T) {
	c := &spec.Case{Args: []string{"in.txt"}, Files: map[string]string{"in.txt": "A"}}
	o, err := Run("cat", c, time.Second)
	if err != nil {
		t.Fatal(err)
	}
	if o.Result.Files != nil || o.Result.Removed != nil {
		t.Fatalf("%v %v", o.Result.Files, o.Result.Removed)
	}
}

func TestFileTextBinary(t *testing.T) {
	if got := fileText([]byte{0xff, 0}); !strings.HasPrefix(got, "[binary, 2 bytes, sha256 ") {
		t.Fatal(got)
	}
}

func TestRunTracksSymlinks(t *testing.T) {
	c := &spec.Case{
		Args:  []string{"-c", "ln -s a.txt link; ln -s missing dangling; ln -sf a.txt replace.txt"},
		Files: map[string]string{"a.txt": "hello", "replace.txt": "old"},
	}
	o, err := Run("sh", c, time.Second)
	if err != nil {
		t.Fatal(err)
	}
	want := spec.FileMap{
		"link":        "[symlink -> a.txt]\n",
		"dangling":    "[symlink -> missing]\n",
		"replace.txt": "[symlink -> a.txt]\n",
	}
	if fmt.Sprint(o.Result.Files) != fmt.Sprint(want) || o.Result.Removed != nil {
		t.Fatalf("files %v removed %v", o.Result.Files, o.Result.Removed)
	}
}

func TestRunTracksEmptyDirs(t *testing.T) {
	c := &spec.Case{
		Args:  []string{"-c", "mkdir solo; mkdir -p a/b/c; mkdir -p withfile && printf hi > withfile/f; rmdir gone; rm sub/only"},
		Files: map[string]string{"gone/": "", "keep/": "", "sub/only": "x"},
	}
	o, err := Run("sh", c, time.Second)
	if err != nil {
		t.Fatal(err)
	}
	wantFiles := spec.FileMap{
		"solo/":      "[dir]\n",
		"a/b/c/":     "[dir]\n",
		"withfile/f": "hi",
	}
	if fmt.Sprint(o.Result.Files) != fmt.Sprint(wantFiles) || fmt.Sprint(o.Result.Removed) != "[gone/ sub/only]" {
		t.Fatalf("files %v removed %v", o.Result.Files, o.Result.Removed)
	}
}

func TestRunInputSymlinks(t *testing.T) {
	c := &spec.Case{
		Args: []string{"-c", "readlink keep; readlink sub/dangling; ln -sf b.txt retarget; rm gone; rm tofile && printf plain > tofile"},
		Files: map[string]string{
			"a.txt":        "alpha",
			"b.txt":        "beta",
			"keep":         "[symlink -> a.txt]\n",
			"sub/dangling": "[symlink -> missing.txt]",
			"retarget":     "[symlink -> a.txt]\n",
			"gone":         "[symlink -> a.txt]\n",
			"tofile":       "[symlink -> a.txt]\n",
		},
	}
	o, err := Run("sh", c, time.Second)
	if err != nil {
		t.Fatal(err)
	}
	if got := string(o.Result.Stdout.Bytes()); got != "a.txt\nmissing.txt\n" {
		t.Fatalf("stdout %q", got)
	}
	wantFiles := spec.FileMap{
		"retarget": "[symlink -> b.txt]\n",
		"tofile":   "plain",
	}
	if fmt.Sprint(o.Result.Files) != fmt.Sprint(wantFiles) || fmt.Sprint(o.Result.Removed) != "[gone]" {
		t.Fatalf("files %v removed %v", o.Result.Files, o.Result.Removed)
	}
}

func TestRunTracksModes(t *testing.T) {
	c := &spec.Case{
		Args: []string{"-c", "chmod 755 exec.sh; chmod 000 locked.txt; chmod 700 secret; chmod 1755 sticky; mkfifo -m 600 p"},
		Files: map[string]string{
			"exec.sh":    "#!/bin/sh\n",
			"locked.txt": "nope",
			"plain.txt":  "keep",
			"secret/":    "",
			"sticky/":    "",
		},
	}
	o, err := Run("sh", c, time.Second)
	if err != nil {
		t.Fatal(err)
	}
	wantModes := map[string]string{
		"exec.sh":    "0755",
		"locked.txt": "0000",
		"p":          "0600",
		"secret/":    "0700",
		"sticky/":    "1755",
	}
	if fmt.Sprint(o.Result.Modes) != fmt.Sprint(wantModes) {
		t.Fatalf("modes %v, want %v", o.Result.Modes, wantModes)
	}
}

func TestRunTracksHardLinks(t *testing.T) {
	c := &spec.Case{
		Args: []string{"-c", "ln a b && ln a c && cp a copy && ln x y"},
		Files: map[string]string{
			"a": "hello\n",
			"x": "world\n",
		},
	}
	o, err := Run("sh", c, time.Second)
	if err != nil {
		t.Fatal(err)
	}
	wantLinks := [][]string{{"a", "b", "c"}, {"x", "y"}}
	if fmt.Sprint(o.Result.Links) != fmt.Sprint(wantLinks) {
		t.Fatalf("links %v, want %v", o.Result.Links, wantLinks)
	}
}

func TestRunTracksMtimes(t *testing.T) {
	c := &spec.Case{
		Args: []string{"-c", "touch -t 202001020304.05 created existing d; touch -h -t 202001020304.05 lnk; touch nowfile"},
		Files: map[string]string{
			"existing":  "keep",
			"untouched": "keep",
			"d/":        "",
			"lnk":       "[symlink -> existing]\n",
		},
	}
	o, err := Run("sh", c, time.Second)
	if err != nil {
		t.Fatal(err)
	}
	wantMtimes := map[string]string{
		"created":  "2020-01-02T03:04:05Z",
		"d/":       "2020-01-02T03:04:05Z",
		"existing": "2020-01-02T03:04:05Z",
		"lnk":      "2020-01-02T03:04:05Z",
	}
	if fmt.Sprint(o.Result.Mtimes) != fmt.Sprint(wantMtimes) {
		t.Fatalf("mtimes %v, want %v", o.Result.Mtimes, wantMtimes)
	}
}

func TestRunTracksFIFOs(t *testing.T) {
	c := &spec.Case{
		Args: []string{"-c", "test -p keep && printf ok; mkdir sub && mkfifo created sub/pipe; rm gone; rm tofile && printf plain > tofile; rm topipe && mkfifo topipe"},
		Files: map[string]string{
			"keep":   "[fifo]\n",
			"gone":   "[fifo]\n",
			"tofile": "[fifo]",
			"topipe": "old",
		},
	}
	o, err := Run("sh", c, time.Second)
	if err != nil {
		t.Fatal(err)
	}
	if got := string(o.Result.Stdout.Bytes()); got != "ok" {
		t.Fatalf("stdout %q", got)
	}
	wantFiles := spec.FileMap{
		"created":  "[fifo]\n",
		"sub/pipe": "[fifo]\n",
		"tofile":   "plain",
		"topipe":   "[fifo]\n",
	}
	if fmt.Sprint(o.Result.Files) != fmt.Sprint(wantFiles) || fmt.Sprint(o.Result.Removed) != "[gone]" {
		t.Fatalf("files %v removed %v", o.Result.Files, o.Result.Removed)
	}
}

func TestRunEnvDeterministicAndOverride(t *testing.T) {
	c := &spec.Case{
		Env: map[string]string{
			"Z_VAR": "last",
			"A_VAR": "first",
			"M_VAR": "middle",
			"TZ":    "EST5",
		},
	}
	o1, err := Run("printenv", c, time.Second)
	if err != nil {
		t.Fatal(err)
	}
	o2, err := Run("printenv", c, time.Second)
	if err != nil {
		t.Fatal(err)
	}
	got1 := string(o1.Result.Stdout.Bytes())
	got2 := string(o2.Result.Stdout.Bytes())
	got1 = strings.ReplaceAll(got1, o1.WorkDir, "$WD")
	got2 = strings.ReplaceAll(got2, o2.WorkDir, "$WD")
	if got1 != got2 {
		t.Fatalf("non-deterministic env order:\nrun1:\n%s\nrun2:\n%s", got1, got2)
	}
	lines := strings.Split(strings.TrimSuffix(got1, "\n"), "\n")
	if len(lines) < 3 {
		t.Fatalf("too few env lines: %v", lines)
	}
	tail := lines[len(lines)-3:]
	wantTail := []string{"A_VAR=first", "M_VAR=middle", "Z_VAR=last"}
	if fmt.Sprint(tail) != fmt.Sprint(wantTail) {
		t.Fatalf("tail env = %v, want %v", tail, wantTail)
	}
	tzCount := 0
	for _, l := range lines {
		if strings.HasPrefix(l, "TZ=") {
			tzCount++
			if l != "TZ=EST5" {
				t.Fatalf("TZ = %q, want TZ=EST5", l)
			}
		}
	}
	if tzCount != 1 {
		t.Fatalf("TZ appeared %d times, want 1", tzCount)
	}
}

func TestRunCwdAndSymlink(t *testing.T) {
	c := &spec.Case{
		Args: []string{"-c", "pwd -L; pwd -P"},
		Files: map[string]string{
			"real/": "",
			"link":  "[symlink -> real]\n",
		},
		Cwd: "link",
	}
	o, err := Run("sh", c, time.Second)
	if err != nil {
		t.Fatal(err)
	}
	want := o.WorkDir + "/link\n" + o.WorkDir + "/real\n"
	if got := string(o.Result.Stdout.Bytes()); got != want {
		t.Fatalf("stdout = %q, want %q", got, want)
	}
}

func TestRunCwdRejectsEscape(t *testing.T) {
	for _, bad := range []string{"..", "../outside", "/tmp"} {
		if _, err := Run("sh", &spec.Case{Args: []string{"-c", "pwd"}, Cwd: bad}, time.Second); err == nil {
			t.Fatalf("expected error for cwd %q", bad)
		}
	}
}

func TestRunInputModes(t *testing.T) {
	c := &spec.Case{
		Args: []string{"-c", "./run.sh; test ! -w ro.txt && echo readonly"},
		Files: map[string]string{
			"run.sh": "#!/bin/sh\necho ran\n",
			"ro.txt": "locked\n",
		},
		Modes: map[string]string{
			"run.sh": "0755",
			"ro.txt": "0444",
		},
	}
	o, err := Run("sh", c, time.Second)
	if err != nil {
		t.Fatal(err)
	}
	if o.Result.Exit != 0 {
		t.Fatalf("exit %d, stderr %q", o.Result.Exit, o.Result.Stderr.Bytes())
	}
	if got := string(o.Result.Stdout.Bytes()); got != "ran\nreadonly\n" {
		t.Fatalf("stdout = %q, want %q", got, "ran\nreadonly\n")
	}
	if o.Result.Modes["run.sh"] != "0755" || o.Result.Modes["ro.txt"] != "0444" {
		t.Fatalf("modes = %v", o.Result.Modes)
	}
}

func TestRunInputModesReadOnlyParentDir(t *testing.T) {
	c := &spec.Case{
		Args: []string{"-c", "test -x dir/run.sh && test ! -w dir && echo ok"},
		Files: map[string]string{
			"dir/run.sh": "#!/bin/sh\necho hi\n",
		},
		Modes: map[string]string{
			"dir/":       "0555",
			"dir/run.sh": "0755",
		},
	}
	o, err := Run("sh", c, time.Second)
	if err != nil {
		t.Fatal(err)
	}
	if o.Result.Exit != 0 || string(o.Result.Stdout.Bytes()) != "ok\n" {
		t.Fatalf("exit %d stdout %q stderr %q", o.Result.Exit, o.Result.Stdout.Bytes(), o.Result.Stderr.Bytes())
	}
}

func TestRunInputModesRejectsInvalid(t *testing.T) {
	for _, tc := range []map[string]string{
		{"../escape": "0644"},
		{"/tmp/x": "0644"},
		{"a.txt": "999"},
		{"a.txt": "rwx"},
		{"a.txt": ""},
	} {
		if _, err := Run("sh", &spec.Case{
			Args:  []string{"-c", "true"},
			Files: map[string]string{"a.txt": "x"},
			Modes: tc,
		}, time.Second); err == nil {
			t.Fatalf("expected error for modes %v", tc)
		}
	}
}

func TestRunInputMtimes(t *testing.T) {
	c := &spec.Case{
		Args: []string{"-c", "stat -c '%y' a.txt d b.txt | cut -c1-19; TZ=UTC stat -c '%y' link | cut -c1-19"},
		Files: map[string]string{
			"a.txt": "a\n",
			"b.txt": "b\n",
			"d/":    "[dir]\n",
			"link":  "[symlink -> a.txt]\n",
		},
		Mtimes: map[string]string{
			"a.txt": "2020-01-02T03:04:05Z",
			"d/":    "2021-05-06T07:08:09.5Z",
			"link":  "2019-03-04T05:06:07Z",
		},
	}
	o, err := Run("sh", c, 5*time.Second)
	if err != nil {
		t.Fatal(err)
	}
	want := "2020-01-02 03:04:05\n2021-05-06 07:08:09\n2024-03-01 13:00:00\n2019-03-04 05:06:07\n"
	if got := string(o.Result.Stdout.Bytes()); got != want {
		t.Fatalf("stdout = %q, want %q (stderr %q)", got, want, o.Result.Stderr.Bytes())
	}
	// Unchanged inputs keep their initial times, so nothing is reported.
	if len(o.Result.Mtimes) != 0 {
		t.Fatalf("mtimes = %v, want none", o.Result.Mtimes)
	}
}

func TestRunInputMtimesChangedByCommand(t *testing.T) {
	c := &spec.Case{
		Args:   []string{"-c", "touch -d '2022-02-02T02:02:02Z' a.txt; touch -h -d '2023-03-03T03:03:03Z' link"},
		Files:  map[string]string{"a.txt": "a\n", "link": "[symlink -> a.txt]\n"},
		Mtimes: map[string]string{"a.txt": "2020-01-02T03:04:05Z", "link": "2019-03-04T05:06:07Z"},
	}
	o, err := Run("sh", c, 5*time.Second)
	if err != nil {
		t.Fatal(err)
	}
	if o.Result.Exit != 0 {
		t.Fatalf("exit %d, stderr %q", o.Result.Exit, o.Result.Stderr.Bytes())
	}
	if o.Result.Mtimes["a.txt"] != "2022-02-02T02:02:02Z" || o.Result.Mtimes["link"] != "2023-03-03T03:03:03Z" {
		t.Fatalf("mtimes = %v", o.Result.Mtimes)
	}
	if len(o.Result.Mtimes) != 2 {
		t.Fatalf("mtimes = %v, want a.txt and link", o.Result.Mtimes)
	}
}

func TestRunInputMtimesRejectsInvalid(t *testing.T) {
	for _, tc := range []map[string]string{
		{"../escape": "2020-01-02T03:04:05Z"},
		{"/tmp/x": "2020-01-02T03:04:05Z"},
		{".": "2020-01-02T03:04:05Z"},
		{"a.txt": "yesterday"},
		{"a.txt": "2020-01-02 03:04:05"},
		{"a.txt": ""},
		{"missing.txt": "2020-01-02T03:04:05Z"},
	} {
		if _, err := Run("sh", &spec.Case{
			Args:   []string{"-c", "true"},
			Files:  map[string]string{"a.txt": "x"},
			Mtimes: tc,
		}, time.Second); err == nil {
			t.Fatalf("expected error for mtimes %v", tc)
		}
	}
}

func TestRunInputMtimesDirWithoutSlash(t *testing.T) {
	c := &spec.Case{
		Args:   []string{"-c", "TZ=UTC stat -c '%y' d | cut -c1-19"},
		Files:  map[string]string{"d/f": "x\n", "d/g": "y\n"},
		Mtimes: map[string]string{"d": "2021-05-06T07:08:09Z"},
	}
	o, err := Run("sh", c, 5*time.Second)
	if err != nil {
		t.Fatal(err)
	}
	if got := string(o.Result.Stdout.Bytes()); got != "2021-05-06 07:08:09\n" {
		t.Fatalf("stdout = %q", got)
	}
	if len(o.Result.Mtimes) != 0 {
		t.Fatalf("mtimes = %v, want none", o.Result.Mtimes)
	}
}

func TestRunInputHardlinks(t *testing.T) {
	c := &spec.Case{
		Args: []string{"-c", "stat -c '%h' a.txt z.txt sub/mid.txt"},
		Files: map[string]string{
			"a.txt":       "[hardlink -> z.txt]\n",
			"sub/mid.txt": "[hardlink -> a.txt]\n",
			"z.txt":       "shared\n",
		},
		Mtimes: map[string]string{"z.txt": "2020-01-02T03:04:05Z"},
	}
	o, err := Run("sh", c, 5*time.Second)
	if err != nil {
		t.Fatal(err)
	}
	if o.Result.Exit != 0 {
		t.Fatalf("exit %d, stderr %q", o.Result.Exit, o.Result.Stderr.Bytes())
	}
	if got := string(o.Result.Stdout.Bytes()); got != "3\n3\n3\n" {
		t.Fatalf("stdout = %q, want 3 links each", got)
	}
	if len(o.Result.Files) != 0 {
		t.Fatalf("files = %v, want none (unchanged hardlinks)", o.Result.Files)
	}
	if len(o.Result.Mtimes) != 0 {
		t.Fatalf("mtimes = %v, want none (shared seeded mtime)", o.Result.Mtimes)
	}
	if len(o.Result.Links) != 1 || strings.Join(o.Result.Links[0], ",") != "a.txt,sub/mid.txt,z.txt" {
		t.Fatalf("links = %v, want [[a.txt sub/mid.txt z.txt]]", o.Result.Links)
	}
}

func TestRunInputHardlinkModifiedAndRemoved(t *testing.T) {
	c := &spec.Case{
		Args: []string{"-c", "printf 'updated\n' > b.txt; rm a.txt"},
		Files: map[string]string{
			"a.txt": "orig\n",
			"b.txt": "[hardlink -> a.txt]\n",
		},
	}
	o, err := Run("sh", c, 5*time.Second)
	if err != nil {
		t.Fatal(err)
	}
	if o.Result.Exit != 0 {
		t.Fatalf("exit %d, stderr %q", o.Result.Exit, o.Result.Stderr.Bytes())
	}
	if o.Result.Files["b.txt"] != "updated\n" || len(o.Result.Files) != 1 {
		t.Fatalf("files = %v, want only updated b.txt", o.Result.Files)
	}
	if strings.Join(o.Result.Removed, ",") != "a.txt" {
		t.Fatalf("removed = %v, want [a.txt]", o.Result.Removed)
	}
	if len(o.Result.Links) != 0 {
		t.Fatalf("links = %v, want none after removing one link", o.Result.Links)
	}
}

func TestRunInputHardlinksRejectsInvalid(t *testing.T) {
	for _, files := range []map[string]string{
		{"a.txt": "[hardlink -> ../escape]\n"},
		{"a.txt": "[hardlink -> /etc/passwd]\n"},
		{"a.txt": "[hardlink -> .]\n"},
		{"a.txt": "[hardlink -> missing.txt]\n"},
		{"d/": "", "a.txt": "[hardlink -> d/]\n"},
		{"a.txt": "[hardlink -> b.txt]\n", "b.txt": "[hardlink -> a.txt]\n"},
	} {
		if _, err := Run("sh", &spec.Case{
			Args:  []string{"-c", "true"},
			Files: files,
		}, time.Second); err == nil {
			t.Fatalf("expected error for hardlinks %v", files)
		}
	}
}

func TestRunInputBase64(t *testing.T) {
	// Bytes: 0x00, 0x01, 0xff, 0x80 (base64: AAH/gA==)
	c := &spec.Case{
		Args: []string{"-c", "od -An -tx1 bin.dat link.dat | tr -d ' \n'"},
		Files: map[string]string{
			"bin.dat":  "[base64: AAH/gA==]\n",
			"link.dat": "[hardlink -> bin.dat]\n",
		},
	}
	o, err := Run("sh", c, 5*time.Second)
	if err != nil {
		t.Fatal(err)
	}
	if o.Result.Exit != 0 {
		t.Fatalf("exit %d, stderr %q", o.Result.Exit, o.Result.Stderr.Bytes())
	}
	if got := string(o.Result.Stdout.Bytes()); got != "0001ff800001ff80" {
		t.Fatalf("stdout = %q, want 0001ff800001ff80", got)
	}
	if len(o.Result.Files) != 0 {
		t.Fatalf("files = %v, want none (unchanged binary input)", o.Result.Files)
	}
}

func TestRunInputBase64Modified(t *testing.T) {
	c := &spec.Case{
		Args: []string{"-c", "printf '\\0\\2\\377' > bin.dat; printf 'plain\\n' > text.dat"},
		Files: map[string]string{
			"bin.dat":  "[base64: AAH/gA==]\n",
			"text.dat": "[base64: AAH/gA==]",
		},
	}
	o, err := Run("sh", c, 5*time.Second)
	if err != nil {
		t.Fatal(err)
	}
	if o.Result.Exit != 0 {
		t.Fatalf("exit %d, stderr %q", o.Result.Exit, o.Result.Stderr.Bytes())
	}
	if !strings.HasPrefix(o.Result.Files["bin.dat"], "[binary, 3 bytes, sha256 ") {
		t.Fatalf("bin.dat = %q, want binary summary", o.Result.Files["bin.dat"])
	}
	if o.Result.Files["text.dat"] != "plain\n" {
		t.Fatalf("text.dat = %q, want plain\n", o.Result.Files["text.dat"])
	}
}

func TestRunInputBase64RejectsInvalid(t *testing.T) {
	for _, val := range []string{
		"[base64: !!!not-base64!!!]\n",
		"[base64: AAH/\ngA==]\n",
	} {
		if _, err := Run("sh", &spec.Case{
			Args:  []string{"-c", "true"},
			Files: map[string]string{"bin.dat": val},
		}, time.Second); err == nil {
			t.Fatalf("expected error for base64 value %q", val)
		}
	}
}

func TestRunUnsetEnv(t *testing.T) {
	c := &spec.Case{
		UnsetEnv: []string{"NO_COLOR", "TZ", "TERM", "NOT_SET_ANYWHERE"},
		Env:      map[string]string{"TERM": "vt100"},
	}
	o, err := Run("printenv", c, time.Second)
	if err != nil {
		t.Fatal(err)
	}
	got := "\n" + string(o.Result.Stdout.Bytes())
	for _, gone := range []string{"\nNO_COLOR=", "\nTZ="} {
		if strings.Contains(got, gone) {
			t.Errorf("%q still set:%s", gone[1:], got)
		}
	}
	for _, kept := range []string{"\nTERM=vt100\n", "\nLC_ALL=C.UTF-8\n"} {
		if !strings.Contains(got, kept) {
			t.Errorf("missing %q:%s", kept[1:], got)
		}
	}
}

func TestRunUnsetEnvRejectsBadName(t *testing.T) {
	for _, bad := range []string{"", "TZ=UTC"} {
		if _, err := Run("printenv", &spec.Case{UnsetEnv: []string{bad}}, time.Second); err == nil {
			t.Fatalf("expected error for name %q", bad)
		}
	}
}

func TestStdoutLimitEndsEndlessOutput(t *testing.T) {
	c := &spec.Case{Args: []string{"-c", "while :; do echo y; done"}, StdoutLimit: 6}
	o, err := Run("sh", c, 5*time.Second)
	if err != nil {
		t.Fatal(err)
	}
	r := o.Result
	if r.TimedOut || string(r.Stdout.Bytes()) != "y\ny\ny\n" || r.Exit != 141 {
		t.Fatalf("timed out %v, stdout %q, exit %d", r.TimedOut, r.Stdout.Bytes(), r.Exit)
	}
}

func TestStdoutLimitAboveOutput(t *testing.T) {
	c := &spec.Case{Args: []string{"-c", "echo short; exit 2"}, StdoutLimit: 100}
	o, err := Run("sh", c, time.Second)
	if err != nil {
		t.Fatal(err)
	}
	if got := string(o.Result.Stdout.Bytes()); got != "short\n" || o.Result.Exit != 2 {
		t.Fatalf("%q %d", got, o.Result.Exit)
	}
}
