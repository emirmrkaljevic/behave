package spec

import (
	"bytes"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestRoundTrip(t *testing.T) {
	dir := t.TempDir()
	s := &Spec{Dir: dir, Meta: Meta{Command: "cat"}}
	if err := s.SaveMeta(); err != nil {
		t.Fatal(err)
	}
	bin := []byte{0xff, 0x00, 'a'}
	c := &Case{Name: "Binary & text!", Args: []string{"-n"}, Stdin: NewBlob([]byte("a\nb\n")),
		Expect: &Result{Exit: 1, Stdout: NewBlob(bin), Stderr: NewBlob([]byte("oops "))}}
	if err := s.SaveCase(c); err != nil {
		t.Fatal(err)
	}
	got, err := Load(dir)
	if err != nil {
		t.Fatal(err)
	}
	if len(got.Cases) != 1 {
		t.Fatalf("cases=%d", len(got.Cases))
	}
	g := got.Cases[0]
	if !bytes.Equal(g.Expect.Stdout.Bytes(), bin) || string(g.Stdin.Bytes()) != "a\nb\n" ||
		string(g.Expect.Stderr.Bytes()) != "oops " || g.Expect.Exit != 1 {
		t.Fatalf("mismatch: %+v", g)
	}
	if Slug("Binary & text!") != "binary-text" {
		t.Fatal(Slug("Binary & text!"))
	}
}

func TestBlobEdgeRoundTrip(t *testing.T) {
	dir := t.TempDir()
	s := &Spec{Dir: dir, Meta: Meta{Command: "x"}}
	s.SaveMeta()
	vals := []string{"\n", "\n\n", "\na\n", "a\n\n\n", "a\n", "a", "", "  a\n", "a \nb\n", "a\r\n", "x\ty\n", "a\nb", "a\n\n"}
	for i, v := range vals {
		c := &Case{Name: "v", Expect: &Result{Stdout: NewBlob([]byte(v)), Stderr: NewBlob(nil)}}
		c.File = dir + "/cases/" + string(rune('a'+i)) + ".yaml"
		if err := s.SaveCase(c); err != nil {
			t.Fatal(err)
		}
	}
	got, err := Load(dir)
	if err != nil {
		t.Fatal(err)
	}
	for i, c := range got.Cases {
		if string(c.Expect.Stdout.Bytes()) != vals[i] {
			t.Errorf("%q round-tripped to %q", vals[i], c.Expect.Stdout.Bytes())
		}
	}
}

func TestSaveCaseCreatesCasesDir(t *testing.T) {
	dir := t.TempDir()
	// behave.yaml present, but no cases/ yet — mirrors hand-written bootstrap for `behave add`
	if err := os.WriteFile(filepath.Join(dir, "behave.yaml"), []byte("command: fold\ntimeout_ms: 5000\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	s, err := Load(dir)
	if err != nil {
		t.Fatal(err)
	}
	c := &Case{Name: "basic", Args: []string{"-w", "10"}, Tags: []string{"manual"}, Expect: &Result{Exit: 0, Stdout: NewBlob([]byte("hi\n")), Stderr: NewBlob(nil)}}
	if err := s.SaveCase(c); err != nil {
		t.Fatal(err)
	}
	if _, err := os.Stat(filepath.Join(dir, "cases")); err != nil {
		t.Fatalf("cases/ not created: %v", err)
	}
	got, err := Load(dir)
	if err != nil {
		t.Fatal(err)
	}
	if len(got.Cases) != 1 || got.Cases[0].Name != "basic" {
		t.Fatalf("reload: %+v", got.Cases)
	}
}

func TestSaveCaseSkipsUsedNumbers(t *testing.T) {
	dir := t.TempDir()
	if err := os.MkdirAll(filepath.Join(dir, "cases"), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(dir, "behave.yaml"), []byte("command: cat\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	// two cases with a gap, as after deleting 0002
	for _, f := range []string{"0001-a.yaml", "0003-c.yaml"} {
		if err := os.WriteFile(filepath.Join(dir, "cases", f), []byte("name: x\nargs: []\n"), 0o644); err != nil {
			t.Fatal(err)
		}
	}
	s, err := Load(dir)
	if err != nil {
		t.Fatal(err)
	}
	c := &Case{Name: "new one"}
	if err := s.SaveCase(c); err != nil {
		t.Fatal(err)
	}
	if got := filepath.Base(c.File); got != "0004-new-one.yaml" {
		t.Fatalf("file name = %s, want 0004-new-one.yaml", got)
	}
}

func TestFileContentsRoundTrip(t *testing.T) {
	dir := t.TempDir()
	s := &Spec{Dir: dir, Meta: Meta{Command: "x"}}
	s.SaveMeta()
	files := FileMap{"tab": "\tc\n", "mixed": "a\tb\n", "lead": "  x\ny\n", "crlf": "a\r\n", "plain": "a\nb\n", "empty": ""}
	c := &Case{Name: "files", Files: files, Expect: &Result{Stdout: NewBlob(nil), Stderr: NewBlob(nil)}}
	if err := s.SaveCase(c); err != nil {
		t.Fatal(err)
	}
	got, err := Load(dir)
	if err != nil {
		t.Fatal(err)
	}
	for k, v := range files {
		if got.Cases[0].Files[k] != v {
			t.Errorf("%s: %q round-tripped to %q", k, v, got.Cases[0].Files[k])
		}
	}
}

func TestCaseNormalizeReplaceRoundTrip(t *testing.T) {
	dir := t.TempDir()
	s := &Spec{Dir: dir, Meta: Meta{Command: "x"}}
	if err := s.SaveMeta(); err != nil {
		t.Fatal(err)
	}
	c := &Case{
		Name:      "scoped",
		Args:      []string{"-a"},
		Normalize: []string{"sortlines", "trailspace"},
		Replace:   []Rule{{Pattern: "id=[0-9]+", With: "id=$ID"}},
		Expect:    &Result{Stdout: NewBlob([]byte("ok\n")), Stderr: NewBlob(nil)},
	}
	if err := s.SaveCase(c); err != nil {
		t.Fatal(err)
	}
	got, err := Load(dir)
	if err != nil {
		t.Fatal(err)
	}
	g := got.Cases[0]
	if len(g.Normalize) != 2 || g.Normalize[0] != "sortlines" || g.Normalize[1] != "trailspace" {
		t.Fatalf("normalize = %v", g.Normalize)
	}
	if len(g.Replace) != 1 || g.Replace[0].Pattern != "id=[0-9]+" || g.Replace[0].With != "id=$ID" {
		t.Fatalf("replace = %+v", g.Replace)
	}
}

func TestUnsetEnvRoundTrip(t *testing.T) {
	s := &Spec{Dir: t.TempDir(), Meta: Meta{Command: "printenv"}}
	if err := s.SaveMeta(); err != nil {
		t.Fatal(err)
	}
	if err := s.SaveCase(&Case{Name: "unset", Args: []string{"TZ"}, UnsetEnv: []string{"TZ", "HOME"}}); err != nil {
		t.Fatal(err)
	}
	got, err := Load(s.Dir)
	if err != nil {
		t.Fatal(err)
	}
	if u := got.Cases[0].UnsetEnv; len(u) != 2 || u[0] != "TZ" || u[1] != "HOME" {
		t.Fatalf("unset_env = %v", u)
	}
}

func TestMetaEnvRoundTrip(t *testing.T) {
	dir := t.TempDir()
	s := &Spec{
		Dir: dir,
		Meta: Meta{
			Command:  "env",
			Env:      map[string]string{"FOO": "bar", "EMPTY": ""},
			UnsetEnv: []string{"NO_COLOR", "TZ"},
		},
	}
	if err := s.SaveMeta(); err != nil {
		t.Fatal(err)
	}
	got, err := Load(dir)
	if err != nil {
		t.Fatal(err)
	}
	if got.Meta.Env["FOO"] != "bar" || got.Meta.Env["EMPTY"] != "" || len(got.Meta.Env) != 2 {
		t.Fatalf("Meta.Env = %#v", got.Meta.Env)
	}
	if len(got.Meta.UnsetEnv) != 2 || got.Meta.UnsetEnv[0] != "NO_COLOR" || got.Meta.UnsetEnv[1] != "TZ" {
		t.Fatalf("Meta.UnsetEnv = %#v", got.Meta.UnsetEnv)
	}
}

func TestLoadLiteralDirectory(t *testing.T) {
	for _, name := range []string{"tests[1]", "tests*", "tests?", "tests[", "tests\\"} {
		dir := filepath.Join(t.TempDir(), name)
		s := &Spec{Dir: dir, Meta: Meta{Command: "cat"}}
		if err := s.SaveMeta(); err != nil {
			t.Fatal(err)
		}
		empty, err := Load(dir)
		if err != nil || len(empty.Cases) != 0 {
			t.Fatalf("%q without cases: %+v, %v", name, empty, err)
		}
		for _, n := range []string{"first", "second"} {
			if err := s.SaveCase(&Case{Name: n}); err != nil {
				t.Fatal(err)
			}
		}
		if err := os.WriteFile(filepath.Join(dir, "cases", "notes.txt"), []byte("ignore"), 0o644); err != nil {
			t.Fatal(err)
		}
		got, err := Load(dir)
		if err != nil {
			t.Fatalf("%q: %v", name, err)
		}
		if len(got.Cases) != 2 || got.Cases[0].Name != "first" || got.Cases[1].Name != "second" {
			t.Fatalf("%q: unexpected cases %+v", name, got.Cases)
		}
	}

	dir := t.TempDir()
	if err := os.WriteFile(filepath.Join(dir, "behave.yaml"), []byte("command: cat\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	got, err := Load(dir)
	if err != nil || len(got.Cases) != 0 {
		t.Fatalf("missing cases dir: %+v, %v", got, err)
	}
}

func TestLoadRejectsUnknownFields(t *testing.T) {
	tests := []struct {
		name, meta, cas, file, want string
	}{
		{"meta", "command: cat\nnormalise: [ansi]\n", "name: a\n", "behave.yaml", "normalise"},
		{"case", "command: cat\n", "name: a\ntimeout: 100\n", "0001-a.yaml", "timeout"},
		{"expect", "command: cat\n", "name: a\nexpect:\n  exitt: 1\n", "0001-a.yaml", "exitt"},
		{"replace", "command: cat\nreplace:\n  - patern: a\n    with: b\n", "name: a\n", "behave.yaml", "patern"},
		{"binary", "command: cat\n", "name: a\nstdin:\n  base32: AA==\n", "0001-a.yaml", "base64"},
		{"binary extra", "command: cat\n", "name: a\nexpect:\n  stdout: {base64: AA==, text: x}\n", "0001-a.yaml", "base64"},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			dir := t.TempDir()
			if err := os.MkdirAll(filepath.Join(dir, "cases"), 0o755); err != nil {
				t.Fatal(err)
			}
			if err := os.WriteFile(filepath.Join(dir, "behave.yaml"), []byte(tt.meta), 0o644); err != nil {
				t.Fatal(err)
			}
			if err := os.WriteFile(filepath.Join(dir, "cases", "0001-a.yaml"), []byte(tt.cas), 0o644); err != nil {
				t.Fatal(err)
			}
			_, err := Load(dir)
			if err == nil || !strings.Contains(err.Error(), tt.file) || !strings.Contains(err.Error(), tt.want) {
				t.Fatalf("want error naming %s and %s, got %v", tt.file, tt.want, err)
			}
		})
	}
}

func TestLoadCommentsAndEmptyFiles(t *testing.T) {
	dir := t.TempDir()
	s := &Spec{Dir: dir, Meta: Meta{Command: "cat"}}
	if err := s.SaveMeta(); err != nil {
		t.Fatal(err)
	}
	data := map[string]string{
		"0001.yaml": "",
		"0002.yaml": "# only a comment\n",
		"0003.yaml": "---\n# user-defined names are fine\nname: a\nenv: {ANYTHING: x}\nfiles: {stdin: x}\nstdin: {base64: AA==}\n",
	}
	for name, body := range data {
		if err := os.WriteFile(filepath.Join(dir, "cases", name), []byte(body), 0o644); err != nil {
			t.Fatal(err)
		}
	}
	got, err := Load(dir)
	if err != nil {
		t.Fatal(err)
	}
	if len(got.Cases) != 3 || got.Cases[2].Env["ANYTHING"] != "x" || !bytes.Equal(got.Cases[2].Stdin.Bytes(), []byte{0}) {
		t.Fatalf("unexpected cases: %+v", got.Cases)
	}
}

func TestLoadCommittedExamples(t *testing.T) {
	metas, err := filepath.Glob("../../examples/*/behave.yaml")
	if err != nil {
		t.Fatal(err)
	}
	if len(metas) == 0 {
		t.Fatal("no example specs found")
	}
	for _, m := range metas {
		if _, err := Load(filepath.Dir(m)); err != nil {
			t.Errorf("%s: %v", filepath.Dir(m), err)
		}
	}
}
