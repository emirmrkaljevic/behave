// Package diff compares an expected result with an actual one and renders
// a compact, line-based explanation of the differences.
package diff

import (
	"fmt"
	"slices"
	"sort"
	"strconv"
	"strings"
	"unicode/utf8"

	"github.com/emirmrkaljevic/behave/internal/spec"
)

// Options selects which parts of a result are compared.
type Options struct {
	IgnoreStderr bool
	IgnoreExit   bool
}

// Mismatch describes one differing field.
type Mismatch struct {
	Field string // exit, stdout, stderr, timeout, files
	Text  string // human readable diff
}

// Compare returns nil when the results match.
func Compare(want, got *spec.Result, o Options) []Mismatch {
	var ms []Mismatch
	if want.TimedOut != got.TimedOut {
		ms = append(ms, Mismatch{"timeout", fmt.Sprintf("timed_out: want %v, got %v", want.TimedOut, got.TimedOut)})
	}
	if !o.IgnoreExit && want.Exit != got.Exit {
		ms = append(ms, Mismatch{"exit", fmt.Sprintf("exit: want %d, got %d", want.Exit, got.Exit)})
	}
	if w, g := string(want.Stdout.Bytes()), string(got.Stdout.Bytes()); w != g {
		ms = append(ms, Mismatch{"stdout", Lines(w, g)})
	}
	if !o.IgnoreStderr {
		if w, g := string(want.Stderr.Bytes()), string(got.Stderr.Bytes()); w != g {
			ms = append(ms, Mismatch{"stderr", Lines(w, g)})
		}
	}
	if want.Files != nil || want.Removed != nil {
		ms = append(ms, compareFiles(want, got)...)
	}
	if want.Modes != nil {
		ms = append(ms, compareModes(want, got)...)
	}
	if want.Mtimes != nil {
		ms = append(ms, compareMtimes(want, got)...)
	}
	if len(want.Links) > 0 {
		ms = append(ms, compareLinks(want, got)...)
	}
	return ms
}

func compareFiles(want, got *spec.Result) []Mismatch {
	var ms []Mismatch
	names := map[string]bool{}
	for k := range want.Files {
		names[k] = true
	}
	for k := range got.Files {
		names[k] = true
	}
	keys := make([]string, 0, len(names))
	for k := range names {
		keys = append(keys, k)
	}
	sort.Strings(keys)
	for _, k := range keys {
		w, wok := want.Files[k]
		g, gok := got.Files[k]
		switch {
		case !gok:
			ms = append(ms, Mismatch{"files", fmt.Sprintf("file %s: not written", k)})
		case !wok:
			ms = append(ms, Mismatch{"files", fmt.Sprintf("file %s: written, not expected", k)})
		case w != g:
			ms = append(ms, Mismatch{"files", "file " + k + ":\n" + Lines(w, g)})
		}
	}
	if !slices.Equal(want.Removed, got.Removed) {
		quoted := needsQuoting(append(append([]string(nil), want.Removed...), got.Removed...))
		ms = append(ms, Mismatch{"files", fmt.Sprintf("removed: want [%s], got [%s]",
			fileList(want.Removed, " ", quoted), fileList(got.Removed, " ", quoted))})
	}
	return ms
}

// needsQuoting reports whether file names contain whitespace or delimiters,
// which would make a joined list ambiguous.
func needsQuoting(names []string) bool {
	for _, n := range names {
		if n == "" {
			return true
		}
		if strconv.Quote(n) != "\""+n+"\"" || strings.ContainsAny(n, " ,[]\\") {
			return true
		}
	}
	return false
}

func fileList(names []string, sep string, quoted bool) string {
	if !quoted {
		return strings.Join(names, sep)
	}
	out := make([]string, len(names))
	for i, n := range names {
		out[i] = strconv.Quote(n)
	}
	return strings.Join(out, sep)
}

func compareModes(want, got *spec.Result) []Mismatch {
	var ms []Mismatch
	names := map[string]bool{}
	for k := range want.Modes {
		names[k] = true
	}
	for k := range got.Modes {
		names[k] = true
	}
	keys := make([]string, 0, len(names))
	for k := range names {
		keys = append(keys, k)
	}
	sort.Strings(keys)
	for _, k := range keys {
		w, wok := want.Modes[k]
		g, gok := got.Modes[k]
		switch {
		case !gok:
			ms = append(ms, Mismatch{"modes", fmt.Sprintf("mode %s: want %s, got default", k, w)})
		case !wok:
			ms = append(ms, Mismatch{"modes", fmt.Sprintf("mode %s: want default, got %s", k, g)})
		case w != g:
			ms = append(ms, Mismatch{"modes", fmt.Sprintf("mode %s: want %s, got %s", k, w, g)})
		}
	}
	return ms
}

func compareMtimes(want, got *spec.Result) []Mismatch {
	var ms []Mismatch
	names := map[string]bool{}
	for k := range want.Mtimes {
		names[k] = true
	}
	for k := range got.Mtimes {
		names[k] = true
	}
	keys := make([]string, 0, len(names))
	for k := range names {
		keys = append(keys, k)
	}
	sort.Strings(keys)
	for _, k := range keys {
		w, wok := want.Mtimes[k]
		g, gok := got.Mtimes[k]
		switch {
		case !gok:
			ms = append(ms, Mismatch{"mtimes", fmt.Sprintf("mtime %s: want %s, got unchanged/now", k, w)})
		case !wok:
			ms = append(ms, Mismatch{"mtimes", fmt.Sprintf("mtime %s: want unchanged/now, got %s", k, g)})
		case w != g:
			ms = append(ms, Mismatch{"mtimes", fmt.Sprintf("mtime %s: want %s, got %s", k, w, g)})
		}
	}
	return ms
}

func compareLinks(want, got *spec.Result) []Mismatch {
	quoted := false
	for _, groups := range [][][]string{want.Links, got.Links} {
		for _, g := range groups {
			quoted = quoted || needsQuoting(g)
		}
	}
	canon := func(groups [][]string) map[string]string {
		set := make(map[string]string, len(groups))
		for _, g := range groups {
			cp := append([]string(nil), g...)
			sort.Strings(cp)
			// Prefix each name with its length so different groups never
			// share a key.
			var key strings.Builder
			for _, n := range cp {
				fmt.Fprintf(&key, "%d:%s", len(n), n)
			}
			set[key.String()] = "[" + fileList(cp, ", ", quoted) + "]"
		}
		return set
	}
	wantSet, gotSet := canon(want.Links), canon(got.Links)
	all := map[string]string{}
	for k, g := range wantSet {
		all[k] = g
	}
	for k, g := range gotSet {
		all[k] = g
	}
	keys := make([]string, 0, len(all))
	for k := range all {
		keys = append(keys, k)
	}
	sort.Slice(keys, func(i, j int) bool {
		if all[keys[i]] != all[keys[j]] {
			return all[keys[i]] < all[keys[j]]
		}
		return keys[i] < keys[j]
	})
	var ms []Mismatch
	for _, k := range keys {
		_, inWant := wantSet[k]
		_, inGot := gotSet[k]
		switch {
		case inWant && !inGot:
			ms = append(ms, Mismatch{"links", fmt.Sprintf("hard link %s: missing", all[k])})
		case !inWant && inGot:
			ms = append(ms, Mismatch{"links", fmt.Sprintf("hard link %s: unexpected", all[k])})
		}
	}
	return ms
}

// MaxLines bounds how many diff lines are rendered per field.
var MaxLines = 20

// Lines renders a minimal line diff (LCS) with -/+ prefixes and a little context.
func Lines(want, got string) string {
	a, b := split(want), split(got)
	if len(a)*len(b) > 4_000_000 { // too big for LCS; show heads
		return fmt.Sprintf("- (%d lines)\n+ (%d lines)\n", len(a), len(b))
	}
	n, m := len(a), len(b)
	lcs := make([][]int, n+1)
	for i := range lcs {
		lcs[i] = make([]int, m+1)
	}
	for i := n - 1; i >= 0; i-- {
		for j := m - 1; j >= 0; j-- {
			if a[i] == b[j] {
				lcs[i][j] = lcs[i+1][j+1] + 1
			} else {
				lcs[i][j] = max(lcs[i+1][j], lcs[i][j+1])
			}
		}
	}
	type op struct {
		k byte
		s string
	}
	var ops []op
	i, j := 0, 0
	for i < n || j < m {
		switch {
		case i < n && j < m && a[i] == b[j]:
			ops = append(ops, op{' ', a[i]})
			i, j = i+1, j+1
		case j < m && (i == n || lcs[i][j+1] > lcs[i+1][j]):
			ops = append(ops, op{'+', b[j]})
			j++
		default:
			ops = append(ops, op{'-', a[i]})
			i++
		}
	}
	var sb strings.Builder
	shown := 0
	for k, o := range ops {
		if o.k == ' ' && !near(ops, k, func(x op) bool { return x.k != ' ' }) {
			continue
		}
		if shown == MaxLines {
			sb.WriteString("  …\n")
			break
		}
		fmt.Fprintf(&sb, "%c %s\n", o.k, o.s)
		shown++
	}
	return sb.String()
}

func near[T any](xs []T, k int, f func(T) bool) bool {
	for d := -1; d <= 1; d++ {
		if k+d >= 0 && k+d < len(xs) && f(xs[k+d]) {
			return true
		}
	}
	return false
}

func split(s string) []string {
	if s == "" {
		return nil
	}
	lines := strings.SplitAfter(s, "\n")
	if lines[len(lines)-1] == "" {
		lines = lines[:len(lines)-1]
	}
	for i, l := range lines {
		if !utf8.ValidString(l) || strings.ContainsAny(l, "\x00\r") {
			q := strconv.Quote(l)
			l = q[1 : len(q)-1]
			if strings.HasSuffix(l, `\n`) {
				l = strings.TrimSuffix(l, `\n`) + "\n"
			}
		}
		if strings.HasSuffix(l, "\n") {
			lines[i] = strings.TrimSuffix(l, "\n")
		} else {
			lines[i] = l + "⏎̸" // marks a missing trailing newline
		}
	}
	return lines
}
