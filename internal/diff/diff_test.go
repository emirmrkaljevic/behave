package diff

import (
	"strings"
	"testing"

	"github.com/emirmrkaljevic/behave/internal/spec"
)

func r(exit int, out, errs string) *spec.Result {
	return &spec.Result{Exit: exit, Stdout: spec.NewBlob([]byte(out)), Stderr: spec.NewBlob([]byte(errs))}
}

func TestCompare(t *testing.T) {
	if ms := Compare(r(0, "a\n", ""), r(0, "a\n", ""), Options{}); ms != nil {
		t.Fatal(ms)
	}
	ms := Compare(r(0, "a\nb\nc\n", "x"), r(1, "a\nB\nc\n", "y"), Options{IgnoreStderr: true})
	if len(ms) != 2 || ms[0].Field != "exit" || ms[1].Field != "stdout" {
		t.Fatalf("%+v", ms)
	}
	if !strings.Contains(ms[1].Text, "- b\n+ B\n") {
		t.Fatal(ms[1].Text)
	}
	if !strings.Contains(Lines("a\n", "a"), "⏎̸") {
		t.Fatal("trailing newline not marked")
	}
}

func TestBinaryRendering(t *testing.T) {
	got := Lines("ok\n", "ok\n\xff\x00\r\n")
	if !strings.Contains(got, `+ \xff\x00\r`) {
		t.Fatal(got)
	}
}

func TestCompareFiles(t *testing.T) {
	want, got := r(0, "", ""), r(0, "", "")
	if Compare(want, got, Options{}) != nil {
		t.Fatal("no files on either side should match")
	}
	got.Files = spec.FileMap{"x00": "a\n"}
	if Compare(want, got, Options{}) != nil {
		t.Fatal("files are only compared when the expectation lists some")
	}
	want.Files = spec.FileMap{"x00": "b\n", "x01": "c\n"}
	got.Removed = []string{"in"}
	ms := Compare(want, got, Options{})
	if len(ms) != 3 || !strings.Contains(ms[0].Text, "- b\n+ a\n") || !strings.Contains(ms[1].Text, "x01: not written") || !strings.Contains(ms[2].Text, "removed: want [], got [in]") {
		t.Fatalf("%+v", ms)
	}
}

func TestCompareModes(t *testing.T) {
	want, got := r(0, "", ""), r(0, "", "")
	got.Modes = map[string]string{"a.txt": "0755"}
	if Compare(want, got, Options{}) != nil {
		t.Fatal("modes are only compared when the expectation lists some")
	}
	want.Modes = map[string]string{"a.txt": "0600", "b.txt": "0755"}
	got.Modes = map[string]string{"a.txt": "0755", "c.txt": "0700"}
	ms := Compare(want, got, Options{})
	if len(ms) != 3 || ms[0].Field != "modes" ||
		!strings.Contains(ms[0].Text, "a.txt: want 0600, got 0755") ||
		!strings.Contains(ms[1].Text, "b.txt: want 0755, got default") ||
		!strings.Contains(ms[2].Text, "c.txt: want default, got 0700") {
		t.Fatalf("%+v", ms)
	}
}

func TestCompareLinks(t *testing.T) {
	want, got := r(0, "", ""), r(0, "", "")
	got.Links = [][]string{{"a", "b"}}
	if Compare(want, got, Options{}) != nil {
		t.Fatal("links are only compared when the expectation lists some")
	}
	want.Links = [][]string{{"b", "a"}, {"c", "d"}}
	got.Links = [][]string{{"a", "b"}, {"e", "f"}}
	ms := Compare(want, got, Options{})
	if len(ms) != 2 || ms[0].Field != "links" ||
		!strings.Contains(ms[0].Text, "hard link [c, d]: missing") ||
		!strings.Contains(ms[1].Text, "hard link [e, f]: unexpected") {
		t.Fatalf("%+v", ms)
	}
}

func TestCompareMtimes(t *testing.T) {
	want, got := r(0, "", ""), r(0, "", "")
	got.Mtimes = map[string]string{"a.txt": "2020-01-02T03:04:05Z"}
	if Compare(want, got, Options{}) != nil {
		t.Fatal("mtimes are only compared when the expectation lists some")
	}
	want.Mtimes = map[string]string{"a.txt": "2020-01-02T03:04:05Z", "b.txt": "2021-01-01T00:00:00Z"}
	got.Mtimes = map[string]string{"a.txt": "2020-01-02T03:04:06Z", "c.txt": "2022-01-01T00:00:00Z"}
	ms := Compare(want, got, Options{})
	if len(ms) != 3 || ms[0].Field != "mtimes" ||
		!strings.Contains(ms[0].Text, "a.txt: want 2020-01-02T03:04:05Z, got 2020-01-02T03:04:06Z") ||
		!strings.Contains(ms[1].Text, "b.txt: want 2021-01-01T00:00:00Z, got unchanged/now") ||
		!strings.Contains(ms[2].Text, "c.txt: want unchanged/now, got 2022-01-01T00:00:00Z") {
		t.Fatalf("%+v", ms)
	}
}

func TestCompareFileListsWithDelimiters(t *testing.T) {
	want, got := r(0, "", ""), r(0, "", "")
	want.Removed = []string{"a b"}
	got.Removed = []string{"a", "b"}
	ms := Compare(want, got, Options{})
	if len(ms) != 1 || ms[0].Field != "files" || ms[0].Text != "removed: want [\"a b\"], got [\"a\" \"b\"]" {
		t.Fatalf("different removed files: %+v", ms)
	}
	want.Removed = []string{"a b", "c"}
	got.Removed = []string{"a b", "c"}
	if ms := Compare(want, got, Options{}); ms != nil {
		t.Fatalf("same removed files: %+v", ms)
	}

	want, got = r(0, "", ""), r(0, "", "")
	want.Links = [][]string{{"a, b", "c"}}
	got.Links = [][]string{{"c", "b", "a"}}
	ms = Compare(want, got, Options{})
	if len(ms) != 2 || ms[0].Field != "links" || ms[1].Field != "links" {
		t.Fatalf("different hard links: %+v", ms)
	}
	got.Links = [][]string{{"c", "a, b"}}
	if ms := Compare(want, got, Options{}); ms != nil {
		t.Fatalf("same hard links: %+v", ms)
	}
}
