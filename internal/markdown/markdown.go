// Package markdown writes a diff report as GitHub flavored Markdown, for a
// CI job summary ($GITHUB_STEP_SUMMARY) or for pasting into an issue.
package markdown

import (
	"fmt"
	"io"
	"path/filepath"
	"sort"
	"strings"

	"github.com/emirmrkaljevic/behave/internal/engine"
	"github.com/emirmrkaljevic/behave/internal/spec"
)

// Write renders rep. original is the recorded command, maxFail caps how many
// failing cases get a details block (0 or less means all of them).
func Write(w io.Writer, rep *engine.Report, original string, maxFail int) error {
	var b strings.Builder
	impl := filepath.Base(rep.Command)
	fmt.Fprintf(&b, "### behave: %s vs %s\n\n", code(filepath.Base(original)), code(impl))
	fmt.Fprintf(&b, "**%d/%d passed**, %d failed, %d skipped", rep.Pass, len(rep.Results), rep.Fail, rep.Skip)
	if rep.Error > 0 {
		fmt.Fprintf(&b, ", %d errors", rep.Error)
	}
	if len(rep.ByField) > 0 {
		var fields []string
		for f, n := range rep.ByField {
			fields = append(fields, fmt.Sprintf("%s %d", f, n))
		}
		sort.Strings(fields)
		fmt.Fprintf(&b, " (differs in: %s)", strings.Join(fields, ", "))
	}
	b.WriteString("\n\n")
	if rep.RecordedFrom != "" {
		now := rep.Version
		if now == "" {
			now = "unknown version"
		}
		fmt.Fprintf(&b, "Recorded from %s, replayed on %s.\n\n", code(rep.RecordedFrom), code(now))
	}
	shown := 0
	for _, r := range rep.Results {
		if r.Err == nil && len(r.Mismatches) == 0 {
			continue
		}
		if maxFail > 0 && shown == maxFail {
			fmt.Fprintf(&b, "%d more failing cases not shown.\n\n", rep.Fail+rep.Error-shown)
			break
		}
		shown++
		var what []string
		if r.Err != nil {
			what = append(what, "error")
		}
		for _, m := range r.Mismatches {
			what = append(what, m.Field)
		}
		fmt.Fprintf(&b, "<details><summary>%s (%s): %s</summary>\n\n",
			htmlCode(r.Case.Name), htmlEscape(filepath.Base(r.Case.File)), strings.Join(what, ", "))
		block(&b, "sh", "$ "+impl+" "+spec.QuoteArgs(r.Case.Args))
		if r.Err != nil {
			block(&b, "", r.Err.Error())
		}
		for _, m := range r.Mismatches {
			fmt.Fprintf(&b, "%s:\n\n", m.Field)
			block(&b, "diff", strings.TrimRight(m.Text, "\n"))
		}
		b.WriteString("</details>\n\n")
	}
	_, err := io.WriteString(w, b.String())
	return err
}

// block writes a fenced code block whose fence is longer than any backtick
// run in text, so output containing fences cannot break out of it.
func block(b *strings.Builder, lang, text string) {
	fence := strings.Repeat("`", max(3, longestRun(text, '`')+1))
	fmt.Fprintf(b, "%s%s\n%s\n%s\n\n", fence, lang, text, fence)
}

func longestRun(s string, c byte) int {
	best, n := 0, 0
	for i := 0; i < len(s); i++ {
		if s[i] == c {
			n++
			best = max(best, n)
		} else {
			n = 0
		}
	}
	return best
}

// code formats s as inline code outside HTML.
func code(s string) string {
	n := longestRun(s, '`') + 1
	f := strings.Repeat("`", n)
	if n > 1 || strings.HasPrefix(s, "`") || strings.HasSuffix(s, "`") {
		return f + " " + s + " " + f
	}
	return f + s + f
}

// htmlCode formats s as inline code inside an HTML element, where Markdown
// code spans are not parsed.
func htmlCode(s string) string { return "<code>" + htmlEscape(s) + "</code>" }

func htmlEscape(s string) string {
	return strings.NewReplacer("&", "&amp;", "<", "&lt;", ">", "&gt;", "\"", "&quot;").Replace(s)
}
