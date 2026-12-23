// Package normalize removes run-specific noise (temp paths, timestamps, colors,
// program name) so outputs from different runs or implementations compare equal.
package normalize

import (
	"fmt"
	"path/filepath"
	"regexp"
	"sort"
	"strings"

	"github.com/emirmrkaljevic/behave/internal/spec"
)

// Context carries per-run values that some normalizers need.
type Context struct {
	WorkDir string // temp dir the case ran in
	Command string // program that produced the output
}

type builtin struct {
	desc string
	fn   func([]byte, Context) []byte
}

var (
	ansiRe = regexp.MustCompile(`\x1b\[[0-9;?]*[ -/]*[@-~]|\x1b\][^\x07\x1b]*(?:\x07|\x1b\\)`)
	isoRe  = regexp.MustCompile(`\d{4}-\d{2}-\d{2}[T ]\d{2}:\d{2}(:\d{2}(\.\d+)?)?(Z|[+-]\d{2}:?\d{2})?`)
	// ls -l / du --time style: "Oct 17 08:18", "Oct  7  2025"
	monRe   = regexp.MustCompile(`\b(Jan|Feb|Mar|Apr|May|Jun|Jul|Aug|Sep|Oct|Nov|Dec) [ \d]\d (\d{2}:\d{2}|\s?\d{4})\b`)
	timeRe  = regexp.MustCompile(`\b\d{2}:\d{2}:\d{2}(\.\d+)?\b`)
	hexRe   = regexp.MustCompile(`\b0x[0-9a-fA-F]{6,16}\b`)
	durRe   = regexp.MustCompile(`\b\d+(\.\d+)?\s?(ns|µs|us|ms|s)\b`)
	pidRe   = regexp.MustCompile(`\bpid[ =:]?\d+\b`)
	trailRe = regexp.MustCompile(`(?m)[ \t]+(\r?)$`)
	crlfRe  = regexp.MustCompile(`\r+\n`)
	// mktemp's default template is tmp.XXXXXXXXXX; -t and --tmpdir keep it.
	tmpNameRe = regexp.MustCompile(`\btmp\.[A-Za-z0-9]{6,}\b`)
	uuidRe    = regexp.MustCompile(`\b[0-9a-fA-F]{8}-[0-9a-fA-F]{4}-[0-9a-fA-F]{4}-[0-9a-fA-F]{4}-[0-9a-fA-F]{12}\b`)
	// quoteRep maps the curly quotes some tools print in UTF-8 locales
	// (GNU coreutils writes ‘file’) to the ASCII ones printed under LC_ALL=C.
	quoteRep = strings.NewReplacer("\u2018", "'", "\u2019", "'", "\u201c", "\"", "\u201d", "\"")
)

var builtins = map[string]builtin{
	"ansi":    {"strip ANSI color/escape sequences", func(b []byte, _ Context) []byte { return ansiRe.ReplaceAll(b, nil) }},
	"workdir": {"replace the case's temp work dir with $WORKDIR", workdir},
	"cmd":     {"replace the program name (e.g. 'jq:' vs 'gojq:') with $CMD", cmdName},
	"timestamp": {"replace ISO dates, HH:MM:SS times and ls-style dates with $TIME", func(b []byte, _ Context) []byte {
		b = monRe.ReplaceAll(isoRe.ReplaceAll(b, []byte("$$TIME")), []byte("$$TIME"))
		return timeRe.ReplaceAll(b, []byte("$$TIME"))
	}},
	"hexaddr":    {"replace 0x… addresses with $ADDR", func(b []byte, _ Context) []byte { return hexRe.ReplaceAll(b, []byte("$$ADDR")) }},
	"duration":   {"replace durations like 12ms with $DURATION", func(b []byte, _ Context) []byte { return durRe.ReplaceAll(b, []byte("$$DURATION")) }},
	"quotes":     {"turn curly quotes into ASCII ' and \"", func(b []byte, _ Context) []byte { return []byte(quoteRep.Replace(string(b))) }},
	"pid":        {"replace 'pid 1234' with pid $PID", func(b []byte, _ Context) []byte { return pidRe.ReplaceAll(b, []byte("pid $$PID")) }},
	"sortlines":  {"sort output lines, for tools whose output order is unspecified", sortLines},
	"trailspace": {"drop spaces and tabs at the end of each line (column padding)", func(b []byte, _ Context) []byte { return trailRe.ReplaceAll(b, []byte("$1")) }},
	"crlf":       {"turn CRLF line endings into LF (tools built for or run on Windows)", func(b []byte, _ Context) []byte { return crlfRe.ReplaceAll(b, []byte("\n")) }},
	"uuid":       {"replace UUIDs (request ids, temp names) with $UUID", func(b []byte, _ Context) []byte { return uuidRe.ReplaceAll(b, []byte("$$UUID")) }},
	"tmpname":    {"replace mktemp-style names like tmp.Xk3j2Qa9Lm with $TMPNAME", func(b []byte, _ Context) []byte { return tmpNameRe.ReplaceAll(b, []byte("$$TMPNAME")) }},
}

// Default is the normalizer set used for new specs.
var Default = []string{"ansi", "workdir", "cmd", "timestamp"}

// Names lists built-in normalizers with descriptions.
func Names() []string {
	var out []string
	for k, v := range builtins {
		out = append(out, fmt.Sprintf("%-10s %s", k, v.desc))
	}
	sort.Strings(out)
	return out
}

// Builtins lists the names of the built-in normalizers, sorted.
func Builtins() []string {
	out := make([]string, 0, len(builtins))
	for k := range builtins {
		out = append(out, k)
	}
	sort.Strings(out)
	return out
}

// Normalizer applies a configured chain.
type Normalizer struct {
	fns   []func([]byte, Context) []byte
	rules []*regexp.Regexp
	with  []string
}

func New(names []string, rules []spec.Rule) (*Normalizer, error) {
	n := &Normalizer{}
	for _, name := range names {
		b, ok := builtins[name]
		if !ok {
			if near := closest(name); near != "" {
				return nil, fmt.Errorf("unknown normalizer %q (did you mean %q?)", name, near)
			}
			return nil, fmt.Errorf("unknown normalizer %q (see behave normalizers)", name)
		}
		n.fns = append(n.fns, b.fn)
	}
	for _, r := range rules {
		re, err := regexp.Compile(r.Pattern)
		if err != nil {
			return nil, fmt.Errorf("replace %q: %w", r.Pattern, err)
		}
		n.rules = append(n.rules, re)
		n.with = append(n.with, r.With)
	}
	return n, nil
}

func (n *Normalizer) Apply(b []byte, ctx Context) []byte {
	for _, f := range n.fns {
		b = f(b, ctx)
	}
	for i, re := range n.rules {
		b = re.ReplaceAll(b, []byte(n.with[i]))
	}
	return b
}

// Result normalizes stdout, stderr and written file names and contents in place.
func (n *Normalizer) Result(r *spec.Result, ctx Context) {
	r.Stdout = spec.NewBlob(n.Apply(r.Stdout.Bytes(), ctx))
	r.Stderr = spec.NewBlob(n.Apply(r.Stderr.Bytes(), ctx))
	if r.Files != nil {
		files := spec.FileMap{}
		for name, body := range r.Files {
			files[string(n.Apply([]byte(name), ctx))] = string(n.Apply([]byte(body), ctx))
		}
		r.Files = files
	}
	if r.Removed != nil {
		removed := make([]string, len(r.Removed))
		for i, name := range r.Removed {
			removed[i] = string(n.Apply([]byte(name), ctx))
		}
		r.Removed = removed
	}
	if r.Modes != nil {
		modes := make(map[string]string, len(r.Modes))
		for name, mode := range r.Modes {
			modes[string(n.Apply([]byte(name), ctx))] = mode
		}
		r.Modes = modes
	}
	if r.Mtimes != nil {
		mtimes := make(map[string]string, len(r.Mtimes))
		for name, mt := range r.Mtimes {
			mtimes[string(n.Apply([]byte(name), ctx))] = mt
		}
		r.Mtimes = mtimes
	}
	if len(r.Links) > 0 {
		links := make([][]string, len(r.Links))
		for i, g := range r.Links {
			ng := make([]string, len(g))
			for j, name := range g {
				ng[j] = string(n.Apply([]byte(name), ctx))
			}
			sort.Strings(ng)
			links[i] = ng
		}
		sort.Slice(links, func(i, j int) bool {
			return strings.Join(links[i], "\x00") < strings.Join(links[j], "\x00")
		})
		r.Links = links
	}
}

func workdir(b []byte, ctx Context) []byte {
	if ctx.WorkDir == "" {
		return b
	}
	s := string(b)
	s = strings.ReplaceAll(s, ctx.WorkDir+"/", "")
	s = strings.ReplaceAll(s, ctx.WorkDir, "$WORKDIR")
	return []byte(s)
}

func cmdName(b []byte, ctx Context) []byte {
	if ctx.Command == "" {
		return b
	}
	// Replace full path first, then the base name as a whole word. For a
	// command with arguments ("busybox sed") the last word is the name the
	// tool reports itself under.
	s := string(b)
	if strings.Contains(ctx.Command, "/") {
		s = strings.ReplaceAll(s, ctx.Command, "$CMD")
	}
	name := ctx.Command
	if f := strings.Fields(name); len(f) > 1 {
		name = f[len(f)-1]
		if strings.Contains(name, "/") {
			s = strings.ReplaceAll(s, name, "$CMD")
		}
	}
	base := filepath.Base(name)
	re := regexp.MustCompile(`(^|[\s'"(\[/])` + regexp.QuoteMeta(base) + `\b`)
	return re.ReplaceAll([]byte(s), []byte("${1}$$CMD"))
}

// sortLines sorts the lines of b, for tools that print the same set of lines
// in a different order (find vs bfs, which walks breadth-first). A missing
// final newline stays missing.
func sortLines(b []byte, _ Context) []byte {
	if len(b) == 0 {
		return b
	}
	s := string(b)
	nl := strings.HasSuffix(s, "\n")
	lines := strings.Split(strings.TrimSuffix(s, "\n"), "\n")
	sort.Strings(lines)
	out := strings.Join(lines, "\n")
	if nl {
		out += "\n"
	}
	return []byte(out)
}

// closest returns the built-in name within edit distance 2 of name, or "".
func closest(name string) string {
	best, bestD := "", 3
	for _, k := range Builtins() {
		if d := editDistance(strings.ToLower(name), k); d < bestD {
			best, bestD = k, d
		}
	}
	return best
}

func editDistance(a, b string) int {
	prev := make([]int, len(b)+1)
	for j := range prev {
		prev[j] = j
	}
	for i := 1; i <= len(a); i++ {
		cur := make([]int, len(b)+1)
		cur[0] = i
		for j := 1; j <= len(b); j++ {
			cost := 1
			if a[i-1] == b[j-1] {
				cost = 0
			}
			cur[j] = min(prev[j]+1, cur[j-1]+1, prev[j-1]+cost)
		}
		prev = cur
	}
	return prev[len(b)]
}
