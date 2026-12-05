package markdown

import (
	"errors"
	"strings"
	"testing"

	"github.com/emirmrkaljevic/behave/internal/diff"
	"github.com/emirmrkaljevic/behave/internal/engine"
	"github.com/emirmrkaljevic/behave/internal/spec"
)

func report() *engine.Report {
	return &engine.Report{
		Command:      "/usr/local/bin/uu-fmt",
		RecordedFrom: "fmt (GNU coreutils) 9.12",
		Results: []engine.CaseResult{
			{Case: &spec.Case{Name: "ok", File: "/s/0001.yaml"}},
			{Case: &spec.Case{Name: "width <a>", File: "/s/0002.yaml", Args: []string{"-w", "5 6"}},
				Mismatches: []diff.Mismatch{{Field: "stdout", Text: "-a b\n+a\n+```\n"}, {Field: "exit", Text: "exit: want 0, got 1"}}},
			{Case: &spec.Case{Name: "boom", File: "/s/0003.yaml"}, Err: errors.New("exec: not found")},
		},
		Pass: 1, Fail: 1, Error: 1,
		ByField: map[string]int{"stdout": 1, "exit": 1},
	}
}

func TestWrite(t *testing.T) {
	var b strings.Builder
	if err := Write(&b, report(), "/usr/bin/fmt", 0); err != nil {
		t.Fatal(err)
	}
	out := b.String()
	for _, want := range []string{
		"### behave: `fmt` vs `uu-fmt`",
		"**1/3 passed**, 1 failed, 0 skipped, 1 errors (differs in: exit 1, stdout 1)",
		"Recorded from `fmt (GNU coreutils) 9.12`, replayed on `unknown version`.",
		"<summary><code>width &lt;a&gt;</code> (0002.yaml): stdout, exit</summary>",
		"$ uu-fmt -w '5 6'",
		"````diff\n-a b\n+a\n+```\n````\n",
		"<summary><code>boom</code> (0003.yaml): error</summary>",
		"exec: not found",
	} {
		if !strings.Contains(out, want) {
			t.Errorf("missing %q in:\n%s", want, out)
		}
	}
	if strings.Contains(out, "<code>ok</code>") {
		t.Error("passing case should not be listed")
	}
}

func TestWriteMaxFail(t *testing.T) {
	var b strings.Builder
	if err := Write(&b, report(), "fmt", 1); err != nil {
		t.Fatal(err)
	}
	out := b.String()
	if strings.Contains(out, "boom") || !strings.Contains(out, "1 more failing cases not shown.") {
		t.Errorf("max 1 failing case expected:\n%s", out)
	}
}
