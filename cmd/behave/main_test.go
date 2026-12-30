package main

import (
	"encoding/json"
	"flag"
	"io"
	"os"
	"os/exec"
	"path/filepath"
	"reflect"
	"strings"
	"testing"

	"github.com/emirmrkaljevic/behave/internal/spec"
)

func TestAddFlagsAfterSpecDir(t *testing.T) {
	dir := filepath.Join(t.TempDir(), "spec")
	s := &spec.Spec{Dir: dir, Meta: spec.Meta{Command: "cat", TimeoutMS: 5000}}
	if err := s.SaveMeta(); err != nil {
		t.Fatal(err)
	}
	if err := os.MkdirAll(filepath.Join(dir, "cases"), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := cmdAdd([]string{dir, "--name", "cat stdin", "--stdin", "hi\n", "--", "-"}); err != nil {
		t.Fatal(err)
	}
	s, err := spec.Load(dir)
	if err != nil {
		t.Fatal(err)
	}
	if len(s.Cases) != 1 {
		t.Fatalf("got %d cases", len(s.Cases))
	}
	c := s.Cases[0]
	if c.Name != "cat stdin" || !reflect.DeepEqual(c.Args, []string{"-"}) {
		t.Fatalf("name %q args %q", c.Name, c.Args)
	}
	if got := string(c.Expect.Stdout.Bytes()); got != "hi\n" {
		t.Fatalf("stdout %q", got)
	}
}

func TestParseDashDash(t *testing.T) {
	fs := flag.NewFlagSet("t", flag.ContinueOnError)
	stdin := fs.String("stdin", "", "")
	v := fs.Bool("v", false, "")
	pos, err := parse(fs, []string{"spec", "--stdin", "--", "-v", "--", "-d,", "-f2"})
	if err != nil {
		t.Fatal(err)
	}
	if *stdin != "--" || !*v {
		t.Fatalf("stdin %q v %v", *stdin, *v)
	}
	if want := []string{"spec", "--", "-d,", "-f2"}; !reflect.DeepEqual(pos, want) {
		t.Fatalf("pos %q, want %q", pos, want)
	}
}

// --runs on add works like on record: a case that changes on its 4th run
// is only marked flaky with more than 3 runs, and a bad count is refused
// before anything is written.
func TestAddRuns(t *testing.T) {
	tmp := t.TempDir()
	counter := filepath.Join(tmp, "n")
	cmd := filepath.Join(tmp, "rare")
	os.WriteFile(cmd, []byte("#!/bin/sh\n[ \"$1\" = --version ] && exit 1\nn=$(cat "+counter+" 2>/dev/null || echo 0); n=$((n+1)); echo $n >"+counter+"; if [ $n -eq 4 ]; then echo other; else echo same; fi\n"), 0o755)
	dir := filepath.Join(tmp, "spec")
	s := &spec.Spec{Dir: dir, Meta: spec.Meta{Command: cmd, TimeoutMS: 5000}}
	if err := s.SaveMeta(); err != nil {
		t.Fatal(err)
	}
	if err := cmdAdd([]string{dir, "--runs", "0", "--", "a"}); err == nil {
		t.Fatal("--runs 0 accepted")
	}
	for i, runs := range []string{"3", "5"} {
		os.Remove(counter)
		if err := cmdAdd([]string{dir, "--runs", runs, "--", runs}); err != nil {
			t.Fatal(err)
		}
		s, err := spec.Load(dir)
		if err != nil {
			t.Fatal(err)
		}
		if len(s.Cases) != i+1 || s.Cases[i].Flaky != (runs == "5") {
			t.Fatalf("runs %s: %d cases, flaky %v", runs, len(s.Cases), s.Cases[i].Flaky)
		}
	}
}

func TestListCases(t *testing.T) {
	dir := filepath.Join(t.TempDir(), "spec")
	s := &spec.Spec{Dir: dir, Meta: spec.Meta{Command: "cat", TimeoutMS: 5000}}
	if err := s.SaveMeta(); err != nil {
		t.Fatal(err)
	}
	write := func(file, name string, args, tags []string, exit *int, flaky bool) {
		c := &spec.Case{Name: name, Args: args, Tags: tags, Flaky: flaky, File: filepath.Join(dir, "cases", file)}
		if exit != nil {
			c.Expect = &spec.Result{Exit: *exit}
		}
		if err := s.SaveCase(c); err != nil {
			t.Fatal(err)
		}
	}
	zero, one := 0, 1
	write("0001-plain.yaml", "plain", nil, nil, &zero, false)
	write("0002-spaces.yaml", "spaces in arg", []string{"a b"}, []string{"manual"}, &one, false)
	write("0003-random.yaml", "random", []string{"--random"}, []string{"manual"}, &zero, true)
	write("0004-unrecorded.yaml", "unrecorded", []string{"-u"}, nil, nil, false)

	got, err := captureStdout(t, func() error { return cmdList([]string{dir}) })
	if err != nil {
		t.Fatal(err)
	}
	want := []string{
		"FILE|EXIT|NAME|COMMAND",
		"0001-plain.yaml|0|plain|$ cat",
		"0002-spaces.yaml|1|spaces in arg|$ cat 'a b'",
		"0003-random.yaml|0|random (flaky)|$ cat --random",
		"0004-unrecorded.yaml|-|unrecorded|$ cat -u",
		"4 cases (1 flaky)",
	}
	if g := columns(got); !reflect.DeepEqual(g, want) {
		t.Fatalf("list columns:\n%q\nwant:\n%q", g, want)
	}

	got, err = captureStdout(t, func() error { return cmdList([]string{dir, "--tag", "manual", "--case", "random"}) })
	if err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(got, "0003-random.yaml") || strings.Contains(got, "0002-spaces.yaml") || !strings.HasSuffix(got, "1 cases (1 flaky)\n") {
		t.Fatalf("filtered list:\n%s", got)
	}

	got, err = captureStdout(t, func() error { return cmdList([]string{dir, "--flaky"}) })
	if err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(got, "0003-random.yaml") || strings.Contains(got, "0001-plain.yaml") || !strings.HasSuffix(got, "1 cases (1 flaky)\n") {
		t.Fatalf("--flaky list:\n%s", got)
	}

	got, err = captureStdout(t, func() error { return cmdList([]string{dir, "--unrecorded"}) })
	if err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(got, "0004-unrecorded.yaml") || strings.Contains(got, "0003-random.yaml") || !strings.HasSuffix(got, "1 cases\n") {
		t.Fatalf("--unrecorded list:\n%s", got)
	}

	got, err = captureStdout(t, func() error { return cmdList([]string{dir, "--skip-tag", "manual", "--json"}) })
	if err != nil {
		t.Fatal(err)
	}
	var out struct {
		Total int `json:"total"`
		Cases []struct {
			File string `json:"file"`
			Exit *int   `json:"exit"`
		} `json:"cases"`
	}
	if err := json.Unmarshal([]byte(got), &out); err != nil {
		t.Fatal(err)
	}
	if out.Total != 2 || out.Cases[1].File != "0004-unrecorded.yaml" || out.Cases[1].Exit != nil {
		t.Fatalf("json list: %s", got)
	}
}

func captureStdout(t *testing.T, f func() error) (string, error) {
	t.Helper()
	r, w, err := os.Pipe()
	if err != nil {
		t.Fatal(err)
	}
	old := os.Stdout
	os.Stdout = w
	ferr := f()
	w.Close()
	os.Stdout = old
	b, err := io.ReadAll(r)
	if err != nil {
		t.Fatal(err)
	}
	return string(b), ferr
}

// columns splits tabwriter output into rows of cells, ignoring padding.
func columns(s string) []string {
	var rows []string
	for _, line := range strings.Split(strings.TrimRight(s, "\n"), "\n") {
		var cells []string
		for _, c := range strings.Split(line, "  ") {
			if c = strings.TrimSpace(c); c != "" {
				cells = append(cells, c)
			}
		}
		rows = append(rows, strings.Join(cells, "|"))
	}
	return rows
}

func TestRunAndDiffUsage(t *testing.T) {
	_, err := cmdRun(nil, false)
	if err == nil || !strings.HasPrefix(err.Error(), "usage: behave run ") {
		t.Fatalf("run usage: %v", err)
	}
	_, err = cmdRun([]string{"spec"}, true)
	if err == nil || !strings.HasPrefix(err.Error(), "usage: behave diff ") || !strings.Contains(err.Error(), "--impl") {
		t.Fatalf("diff usage: %v", err)
	}
}

func TestFileNote(t *testing.T) {
	for _, tc := range []struct {
		r    *spec.Result
		want string
	}{
		{nil, ""},
		{&spec.Result{}, ""},
		{&spec.Result{Files: spec.FileMap{"a": "x"}}, ", 1 file written"},
		{&spec.Result{Files: spec.FileMap{"a": "x", "b": "y"}, Removed: []string{"in"}}, ", 2 files written, 1 file removed"},
	} {
		if got := fileNote(tc.r); got != tc.want {
			t.Errorf("fileNote(%+v) = %q, want %q", tc.r, got, tc.want)
		}
	}
}

func TestCmdAddEnvAndTags(t *testing.T) {
	dir := t.TempDir()
	sp := &spec.Spec{
		Dir:  dir,
		Meta: spec.Meta{Command: "sh"},
	}
	if err := sp.SaveMeta(); err != nil {
		t.Fatal(err)
	}
	out, err := captureStdout(t, func() error {
		return cmdAdd([]string{
			dir,
			"--name", "print env",
			"--env", "GREETING=hello=world",
			"--tag", "env-test",
			"--tag", "manual",
			"--tag", "env-test",
			"--", "-c", "printf '%s' \"$GREETING\"",
		})
	})
	if err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(out, "exit 0") {
		t.Fatalf("unexpected add output: %q", out)
	}
	loaded, err := spec.Load(dir)
	if err != nil {
		t.Fatal(err)
	}
	if len(loaded.Cases) != 1 {
		t.Fatalf("expected 1 case, got %d", len(loaded.Cases))
	}
	c := loaded.Cases[0]
	if c.Env["GREETING"] != "hello=world" {
		t.Fatalf("env = %v", c.Env)
	}
	if got := strings.Join(c.Tags, ","); got != "manual,env-test" {
		t.Fatalf("tags = %q, want manual,env-test", got)
	}
	if got := string(c.Expect.Stdout.Bytes()); got != "hello=world" {
		t.Fatalf("stdout = %q, want hello=world", got)
	}
	for _, bad := range []string{"NOEQUALS", "=val"} {
		if err := cmdAdd([]string{dir, "--env", bad, "--", "-c", "true"}); err == nil {
			t.Fatalf("--env %q should fail", bad)
		}
	}
}

func TestCmdRecordSubset(t *testing.T) {
	dir := t.TempDir()
	sp := &spec.Spec{
		Dir:  dir,
		Meta: spec.Meta{Command: "printf", RecordedFrom: "recorded-before"},
	}
	if err := sp.SaveMeta(); err != nil {
		t.Fatal(err)
	}
	cases := []*spec.Case{
		{Name: "alpha", Args: []string{"new-alpha"}, Tags: []string{"a"}, Expect: &spec.Result{Stdout: spec.NewBlob([]byte("old-alpha"))}},
		{Name: "beta", Args: []string{"new-beta"}, Tags: []string{"b"}, Expect: &spec.Result{Stdout: spec.NewBlob([]byte("old-beta"))}},
		{Name: "gamma", Args: []string{"new-gamma"}, Tags: []string{"a", "skipme"}, Expect: &spec.Result{Stdout: spec.NewBlob([]byte("old-gamma"))}},
	}
	for _, c := range cases {
		if err := sp.SaveCase(c); err != nil {
			t.Fatal(err)
		}
	}

	out, err := captureStdout(t, func() error {
		return cmdRecord([]string{dir, "--tag", "a", "--skip-tag", "skipme", "--runs", "1"})
	})
	if err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(out, "recorded 1 cases") {
		t.Fatalf("unexpected output: %q", out)
	}
	loaded, err := spec.Load(dir)
	if err != nil {
		t.Fatal(err)
	}
	if loaded.Meta.RecordedFrom != "recorded-before" {
		t.Fatalf("partial record changed recorded_from to %q", loaded.Meta.RecordedFrom)
	}
	want := []string{"new-alpha", "old-beta", "old-gamma"}
	for i, w := range want {
		if got := string(loaded.Cases[i].Expect.Stdout.Bytes()); got != w {
			t.Errorf("case %d stdout = %q, want %q", i, got, w)
		}
	}

	if _, err := captureStdout(t, func() error {
		return cmdRecord([]string{dir, "--case", "^beta$", "--runs", "1"})
	}); err != nil {
		t.Fatal(err)
	}
	loaded, err = spec.Load(dir)
	if err != nil {
		t.Fatal(err)
	}
	if got := string(loaded.Cases[1].Expect.Stdout.Bytes()); got != "new-beta" {
		t.Fatalf("beta stdout = %q, want new-beta", got)
	}
	if got := string(loaded.Cases[2].Expect.Stdout.Bytes()); got != "old-gamma" {
		t.Fatalf("gamma stdout = %q, want old-gamma", got)
	}
}

func TestRunAndDiffExitStatus(t *testing.T) {
	if os.Getenv("BEHAVE_TEST_USAGE_SUBPROCESS") == "1" {
		os.Args = append([]string{"behave"}, os.Args[3:]...)
		main()
	}
	for _, subcommand := range []string{"run", "diff"} {
		t.Run(subcommand, func(t *testing.T) {
			cmd := exec.Command(os.Args[0], "-test.run=^TestRunAndDiffExitStatus$", "--", subcommand)
			cmd.Env = append(os.Environ(), "BEHAVE_TEST_USAGE_SUBPROCESS=1")
			out, err := cmd.CombinedOutput()
			exit, ok := err.(*exec.ExitError)
			if !ok || exit.ExitCode() != 2 || !strings.Contains(string(out), "usage: behave "+subcommand) {
				t.Fatalf("want usage and exit 2, got %v: %s", err, out)
			}
		})
	}
}

func TestCmdAddUnsetEnv(t *testing.T) {
	dir := filepath.Join(t.TempDir(), "spec")
	s := &spec.Spec{Dir: dir, Meta: spec.Meta{Command: "printenv", TimeoutMS: 5000}}
	if err := s.SaveMeta(); err != nil {
		t.Fatal(err)
	}
	if err := cmdAdd([]string{dir, "--unset-env", "TZ=UTC", "--", "TZ"}); err == nil {
		t.Fatal("--unset-env with a value accepted")
	}
	if err := cmdAdd([]string{dir, "--unset-env", "TZ", "--", "TZ"}); err != nil {
		t.Fatal(err)
	}
	s, err := spec.Load(dir)
	if err != nil {
		t.Fatal(err)
	}
	if len(s.Cases) != 1 {
		t.Fatalf("got %d cases", len(s.Cases))
	}
	c := s.Cases[0]
	if !reflect.DeepEqual(c.UnsetEnv, []string{"TZ"}) || c.Expect.Exit != 1 {
		t.Fatalf("unset_env %v exit %d", c.UnsetEnv, c.Expect.Exit)
	}
}

func TestCmdAddNormalizeAndReplace(t *testing.T) {
	dir := filepath.Join(t.TempDir(), "spec")
	s := &spec.Spec{Dir: dir, Meta: spec.Meta{Command: "printf", TimeoutMS: 5000}}
	if err := s.SaveMeta(); err != nil {
		t.Fatal(err)
	}
	for _, args := range [][]string{
		{dir, "--normalize", "nosuch", "--", "hi"},
		{dir, "--replace", "noarrow", "--", "hi"},
		{dir, "--replace", "=>val", "--", "hi"},
		{dir, "--replace", "[unclosed=>x", "--", "hi"},
	} {
		if err := cmdAdd(args); err == nil {
			t.Fatalf("cmdAdd(%v) should fail", args)
		}
	}
	if loaded, err := spec.Load(dir); err != nil || len(loaded.Cases) != 0 {
		t.Fatalf("invalid add wrote cases: %d, err=%v", len(loaded.Cases), err)
	}

	if _, err := captureStdout(t, func() error {
		return cmdAdd([]string{
			dir,
			"--name", "norm replace",
			"--normalize", "trailspace",
			"--replace", "id=[0-9]+=>id=N",
			"--", "id=42   \n",
		})
	}); err != nil {
		t.Fatal(err)
	}
	loaded, err := spec.Load(dir)
	if err != nil {
		t.Fatal(err)
	}
	if len(loaded.Cases) != 1 {
		t.Fatalf("got %d cases, want 1", len(loaded.Cases))
	}
	c := loaded.Cases[0]
	if !reflect.DeepEqual(c.Normalize, []string{"trailspace"}) {
		t.Fatalf("normalize = %v", c.Normalize)
	}
	if !reflect.DeepEqual(c.Replace, []spec.Rule{{Pattern: "id=[0-9]+", With: "id=N"}}) {
		t.Fatalf("replace = %+v", c.Replace)
	}
	if got := string(c.Expect.Stdout.Bytes()); got != "id=N\n" {
		t.Fatalf("stdout = %q, want %q", got, "id=N\n")
	}
}

func TestCmdAddTimeout(t *testing.T) {
	dir := filepath.Join(t.TempDir(), "spec")
	s := &spec.Spec{Dir: dir, Meta: spec.Meta{Command: "sleep", TimeoutMS: 5000}}
	if err := s.SaveMeta(); err != nil {
		t.Fatal(err)
	}
	if err := cmdAdd([]string{dir, "--timeout", "-1", "--", "0"}); err == nil {
		t.Fatal("negative --timeout should fail")
	}
	if loaded, err := spec.Load(dir); err != nil || len(loaded.Cases) != 0 {
		t.Fatalf("invalid add wrote cases: %d, err=%v", len(loaded.Cases), err)
	}

	if _, err := captureStdout(t, func() error {
		return cmdAdd([]string{dir, "--name", "short timeout", "--timeout", "100", "--runs", "1", "--", "5"})
	}); err != nil {
		t.Fatal(err)
	}
	loaded, err := spec.Load(dir)
	if err != nil {
		t.Fatal(err)
	}
	if len(loaded.Cases) != 1 {
		t.Fatalf("got %d cases, want 1", len(loaded.Cases))
	}
	c := loaded.Cases[0]
	if c.TimeoutMS != 100 || !c.Expect.TimedOut {
		t.Fatalf("timeout_ms=%d timed_out=%v, want 100 and true", c.TimeoutMS, c.Expect.TimedOut)
	}
}

func TestCmdProbeEnvAndUnsetEnv(t *testing.T) {
	dir := t.TempDir()
	bin := filepath.Join(dir, "showenv")
	body := "#!/bin/sh\nif [ \"$1\" = \"--help\" ]; then echo 'usage: showenv'; exit 0; fi\nprintf 'FOO=%s TZ=%s\\n' \"${FOO-<unset>}\" \"${TZ-<unset>}\"\n"
	if err := os.WriteFile(bin, []byte(body), 0o755); err != nil {
		t.Fatal(err)
	}
	specDir := filepath.Join(dir, "spec")
	if err := cmdProbe([]string{bin, "--out", specDir, "--env", "BAD", "--runs", "1"}); err == nil {
		t.Fatal("invalid --env should fail")
	}
	if err := cmdProbe([]string{bin, "--out", specDir, "--unset-env", "TZ=UTC", "--runs", "1"}); err == nil {
		t.Fatal("invalid --unset-env should fail")
	}
	if _, err := captureStdout(t, func() error {
		return cmdProbe([]string{bin, "--out", specDir, "--env", "FOO=bar", "--unset-env", "TZ", "--no-file-input", "--max", "2", "--runs", "1"})
	}); err != nil {
		t.Fatal(err)
	}
	loaded, err := spec.Load(specDir)
	if err != nil {
		t.Fatal(err)
	}
	if loaded.Meta.Env["FOO"] != "bar" || len(loaded.Meta.UnsetEnv) != 1 || loaded.Meta.UnsetEnv[0] != "TZ" {
		t.Fatalf("meta env=%v unset_env=%v", loaded.Meta.Env, loaded.Meta.UnsetEnv)
	}
	found := false
	for _, c := range loaded.Cases {
		if c.Expect != nil && string(c.Expect.Stdout.Bytes()) == "FOO=bar TZ=<unset>\n" {
			found = true
			break
		}
	}
	if !found {
		t.Fatalf("expected at least one case observing FOO=bar TZ=<unset>")
	}
}

func TestCmdProbeNormalizeAndReplace(t *testing.T) {
	dir := t.TempDir()
	bin := filepath.Join(dir, "ids")
	body := "#!/bin/sh\nif [ \"$1\" = \"--help\" ]; then echo 'usage: ids'; exit 0; fi\nprintf 'id=42   \\n'\n"
	if err := os.WriteFile(bin, []byte(body), 0o755); err != nil {
		t.Fatal(err)
	}
	specDir := filepath.Join(dir, "spec")
	for _, bad := range [][]string{
		{bin, "--out", specDir, "--normalize", "nosuch", "--runs", "1"},
		{bin, "--out", specDir, "--replace", "noarrow", "--runs", "1"},
		{bin, "--out", specDir, "--replace", "=>x", "--runs", "1"},
		{bin, "--out", specDir, "--replace", "[unclosed=>x", "--runs", "1"},
	} {
		if err := cmdProbe(bad); err == nil {
			t.Fatalf("cmdProbe(%v) should fail", bad)
		}
	}
	if _, err := os.Stat(specDir); !os.IsNotExist(err) {
		t.Fatalf("invalid probe wrote a spec: err=%v", err)
	}
	if _, err := captureStdout(t, func() error {
		return cmdProbe([]string{bin, "--out", specDir, "--normalize", "trailspace", "--replace", "id=[0-9]+=>id=N", "--no-file-input", "--max", "2", "--runs", "1"})
	}); err != nil {
		t.Fatal(err)
	}
	loaded, err := spec.Load(specDir)
	if err != nil {
		t.Fatal(err)
	}
	if !contains(loaded.Meta.Normalize, "trailspace") || !contains(loaded.Meta.Normalize, "timestamp") {
		t.Fatalf("normalize = %v", loaded.Meta.Normalize)
	}
	if !reflect.DeepEqual(loaded.Meta.Replace, []spec.Rule{{Pattern: "id=[0-9]+", With: "id=N"}}) {
		t.Fatalf("replace = %+v", loaded.Meta.Replace)
	}
	if len(loaded.Cases) == 0 {
		t.Fatal("no cases recorded")
	}
	found := false
	for _, c := range loaded.Cases {
		if c.Expect == nil {
			continue
		}
		got := string(c.Expect.Stdout.Bytes())
		if strings.Contains(got, "id=42") {
			t.Fatalf("case %s stdout = %q, replace rule was not applied", c.Name, got)
		}
		if got == "id=N\n" {
			found = true
		}
	}
	if !found {
		t.Fatal("expected a case recorded as id=N")
	}
}

func TestRunTimeoutOverride(t *testing.T) {
	dir := filepath.Join(t.TempDir(), "spec")
	s := &spec.Spec{Dir: dir, Meta: spec.Meta{Command: "sleep", TimeoutMS: 5000}}
	if err := s.SaveMeta(); err != nil {
		t.Fatal(err)
	}
	if err := cmdAdd([]string{dir, "--name", "half second", "--", "0.5"}); err != nil {
		t.Fatal(err)
	}
	if code, err := cmdRun([]string{dir, "--timeout", "-1"}, false); code != 2 || err == nil {
		t.Fatalf("negative --timeout: code %d err %v", code, err)
	}
	if code, err := cmdRun([]string{dir}, false); code != 0 || err != nil {
		t.Fatalf("default timeout: code %d err %v", code, err)
	}
	if code, _ := cmdRun([]string{dir, "--timeout", "50"}, false); code != 1 {
		t.Fatalf("--timeout 50: code %d, want 1", code)
	}
	loaded, err := spec.Load(dir)
	if err != nil || loaded.Meta.TimeoutMS != 5000 {
		t.Fatalf("spec on disk changed: %+v, err=%v", loaded.Meta, err)
	}
}

// --file-from copies a file from disk into the case: text as is, binary
// contents in the [base64: ...] notation the runner decodes back to bytes.
func TestCmdAddFileFrom(t *testing.T) {
	dir := t.TempDir()
	sp := &spec.Spec{Dir: dir, Meta: spec.Meta{Command: "od"}}
	if err := sp.SaveMeta(); err != nil {
		t.Fatal(err)
	}
	src := t.TempDir()
	bin := filepath.Join(src, "bin")
	txt := filepath.Join(src, "txt")
	os.WriteFile(bin, []byte{0, 1, 0xff, '\n'}, 0o644)
	os.WriteFile(txt, []byte("plain\n"), 0o644)
	_, err := captureStdout(t, func() error {
		return cmdAdd([]string{dir, "--name", "bytes", "--file-from", "a=" + bin, "--file-from", "b=" + txt, "--", "-An", "-tx1", "a", "b"})
	})
	if err != nil {
		t.Fatal(err)
	}
	loaded, err := spec.Load(dir)
	if err != nil {
		t.Fatal(err)
	}
	c := loaded.Cases[0]
	if c.Files["a"] != "[base64: AAH/Cg==]" || c.Files["b"] != "plain\n" {
		t.Fatalf("files = %q", c.Files)
	}
	if got := string(c.Expect.Stdout.Bytes()); !strings.Contains(got, "00 01 ff 0a") {
		t.Fatalf("stdout = %q, want the decoded bytes", got)
	}
	for _, bad := range []string{"noequals", "x=", "x=" + filepath.Join(src, "missing")} {
		if err := cmdAdd([]string{dir, "--file-from", bad, "--", "a"}); err == nil {
			t.Errorf("--file-from %q: want an error", bad)
		}
	}
}
