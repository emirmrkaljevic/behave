package normalize

import (
	"strings"
	"testing"

	"github.com/emirmrkaljevic/behave/internal/spec"
)

func TestBuiltins(t *testing.T) {
	n, err := New([]string{"ansi", "workdir", "cmd", "timestamp", "hexaddr"},
		[]spec.Rule{{Pattern: `v\d+\.\d+`, With: "vX"}})
	if err != nil {
		t.Fatal(err)
	}
	ctx := Context{WorkDir: "/tmp/behave-123", Command: "/home/u/bin/gojq"}
	cases := map[string]string{
		"\x1b[31mred\x1b[0m":                         "red",
		"gojq: error: cannot open /tmp/behave-123/x": "$CMD: error: cannot open x",
		"usage: gojq [OPTIONS]":                      "usage: $CMD [OPTIONS]",
		"at 2026-10-14T01:02:03Z and 10:11:12":       "at $TIME and $TIME",
		"4\t2026-10-17 08:18\t.":                     "4\t$TIME\t.",
		"-rw-r--r-- 1 u u 6 Oct 17 08:18 a.txt":      "-rw-r--r-- 1 u u 6 $TIME a.txt",
		"-rw-r--r-- 1 u u 6 Oct  7  2025 a.txt":      "-rw-r--r-- 1 u u 6 $TIME a.txt",
		"ptr 0xdeadbeef00 v1.7":                      "ptr $ADDR vX",
		"gojqx stays":                                "gojqx stays",
		"in $TMP: /tmp/behave-123":                   "in $TMP: $WORKDIR",
	}
	for in, want := range cases {
		if got := string(n.Apply([]byte(in), ctx)); got != want {
			t.Errorf("%q -> %q, want %q", in, got, want)
		}
	}
	if _, err := New([]string{"nope"}, nil); err == nil {
		t.Fatal("want error")
	}
}

func TestCmdBareName(t *testing.T) {
	n, _ := New([]string{"cmd"}, nil)
	got := string(n.Apply([]byte("sort: option '--sort' requires an argument; resort"), Context{Command: "sort"}))
	if got != "$CMD: option '--sort' requires an argument; resort" {
		t.Fatal(got)
	}
}

func TestCmdWithArguments(t *testing.T) {
	n, _ := New([]string{"cmd"}, nil)
	ctx := Context{Command: "busybox sed"}
	if got := string(n.Apply([]byte("sed: unsupported command F"), ctx)); got != "$CMD: unsupported command F" {
		t.Fatal(got)
	}
	ctx = Context{Command: "python3 ./bin/tool.py"}
	if got := string(n.Apply([]byte("usage: ./bin/tool.py [-h]"), ctx)); got != "usage: $CMD [-h]" {
		t.Fatal(got)
	}
}

func TestANSIStripsOSC8BothTerminators(t *testing.T) {
	n, err := New([]string{"ansi"}, nil)
	if err != nil {
		t.Fatal(err)
	}
	bel := "\x1b]8;;file://h/x/a.txt\x07a.txt\x1b]8;;\x07\n"
	st := "\x1b]8;;file://h/x/a.txt\x1b\\a.txt\x1b]8;;\x1b\\\n"
	for _, in := range []string{bel, st} {
		if got := string(n.Apply([]byte(in), Context{})); got != "a.txt\n" {
			t.Errorf("%q -> %q", in, got)
		}
	}
}

func TestQuotes(t *testing.T) {
	n, _ := New([]string{"quotes"}, nil)
	in := "ls: cannot access \u2018nope\u2019: No such file or directory; \u201cx\u201d"
	want := "ls: cannot access 'nope': No such file or directory; \"x\""
	if got := string(n.Apply([]byte(in), Context{})); got != want {
		t.Errorf("got %q, want %q", got, want)
	}
}

func TestSortLines(t *testing.T) {
	n, _ := New([]string{"sortlines"}, nil)
	for in, want := range map[string]string{
		"t\nt/c\nt/a\nt/a/b\n": "t\nt/a\nt/a/b\nt/c\n",
		"b\na":                 "a\nb",
		"":                     "",
		"x\n":                  "x\n",
	} {
		if got := string(n.Apply([]byte(in), Context{})); got != want {
			t.Errorf("%q -> %q, want %q", in, got, want)
		}
	}
}

func TestTrailSpace(t *testing.T) {
	n, err := New([]string{"trailspace"}, nil)
	if err != nil {
		t.Fatal(err)
	}
	in := "a  b   \nc\t\n  \nd \r\n\ne  "
	want := "a  b\nc\n\nd\r\n\ne"
	if got := string(n.Apply([]byte(in), Context{})); got != want {
		t.Fatalf("got %q want %q", got, want)
	}
}

func TestCRLF(t *testing.T) {
	n, err := New([]string{"crlf"}, nil)
	if err != nil {
		t.Fatal(err)
	}
	in := "a\r\nb\n\r\nc\r\r\nd\re"
	want := "a\nb\n\nc\nd\re"
	if got := string(n.Apply([]byte(in), Context{})); got != want {
		t.Fatalf("got %q want %q", got, want)
	}
}

func TestUUID(t *testing.T) {
	n, err := New([]string{"uuid"}, nil)
	if err != nil {
		t.Fatal(err)
	}
	in := "id=3F2504E0-4F89-11D3-9A0C-0305E82C3301 run 123e4567-e89b-12d3-a456-426614174000.log\nshort 123e4567-e89b-12d3-a456-42661417400 glued x123e4567-e89b-12d3-a456-426614174000\n"
	want := "id=$UUID run $UUID.log\nshort 123e4567-e89b-12d3-a456-42661417400 glued x123e4567-e89b-12d3-a456-426614174000\n"
	if got := string(n.Apply([]byte(in), Context{})); got != want {
		t.Fatalf("got %q want %q", got, want)
	}
}

func TestTmpName(t *testing.T) {
	n, err := New([]string{"tmpname"}, nil)
	if err != nil {
		t.Fatal(err)
	}
	for in, want := range map[string]string{
		"tmp.Xk3j2Qa9Lm\n":                 "$TMPNAME\n",
		"/var/tmp/tmp.AbCdEf/x.txt\n":      "/var/tmp/$TMPNAME/x.txt\n",
		"created 'tmp.abc123' and tmp.a\n": "created '$TMPNAME' and tmp.a\n",
		"mytmp.Xk3j2Qa9Lm tmp.conf\n":      "mytmp.Xk3j2Qa9Lm tmp.conf\n",
	} {
		if got := string(n.Apply([]byte(in), Context{})); got != want {
			t.Errorf("%q: got %q, want %q", in, got, want)
		}
	}
}

func TestUnknownNormalizerSuggestsName(t *testing.T) {
	_, err := New([]string{"timestamps"}, nil)
	if err == nil || !strings.Contains(err.Error(), "did you mean \"timestamp\"") {
		t.Fatalf("got %v", err)
	}
	_, err = New([]string{"nonsense"}, nil)
	if err == nil || strings.Contains(err.Error(), "did you mean") {
		t.Fatalf("got %v", err)
	}
}
