// Package engine records expectations and replays specs against an implementation.
package engine

import (
	"context"
	"fmt"
	"os/exec"
	"path/filepath"
	"runtime"
	"slices"
	"strings"
	"sync"
	"time"

	"github.com/emirmrkaljevic/behave/internal/diff"
	"github.com/emirmrkaljevic/behave/internal/normalize"
	"github.com/emirmrkaljevic/behave/internal/runner"
	"github.com/emirmrkaljevic/behave/internal/spec"
)

// Jobs is the parallelism used for running cases.
var Jobs = runtime.NumCPU()

// Exec runs a case and returns the normalized result.
func Exec(s *spec.Spec, n *normalize.Normalizer, command string, c *spec.Case) (*spec.Result, time.Duration, error) {
	r, _, d, err := execCtx(s, n, command, c)
	return r, d, err
}

func execCtx(s *spec.Spec, n *normalize.Normalizer, command string, c *spec.Case) (*spec.Result, normalize.Context, time.Duration, error) {
	o, err := runner.Run(command, effectiveCase(s.Meta, c), time.Duration(s.Meta.TimeoutMS)*time.Millisecond)
	if err != nil {
		return nil, normalize.Context{}, 0, err
	}
	ctx := normalize.Context{WorkDir: o.WorkDir, Command: command}
	n.Result(&o.Result, ctx)
	return &o.Result, ctx, o.Elapsed, nil
}

// effectiveCase merges spec-wide env and unset_env defaults with case-level
// overrides without mutating c. Precedence: base env -> spec unset_env ->
// spec env -> case unset_env -> case env.
func effectiveCase(m spec.Meta, c *spec.Case) *spec.Case {
	if len(m.Env) == 0 && len(m.UnsetEnv) == 0 {
		return c
	}
	cp := *c
	if len(m.UnsetEnv) > 0 || len(c.UnsetEnv) > 0 {
		unset := make([]string, 0, len(m.UnsetEnv)+len(c.UnsetEnv))
		unset = append(unset, m.UnsetEnv...)
		unset = append(unset, c.UnsetEnv...)
		cp.UnsetEnv = unset
	}
	if len(m.Env) > 0 || len(c.Env) > 0 {
		env := make(map[string]string, len(m.Env)+len(c.Env))
		for k, v := range m.Env {
			env[k] = v
		}
		for _, k := range c.UnsetEnv {
			delete(env, k)
		}
		for k, v := range c.Env {
			env[k] = v
		}
		cp.Env = env
	}
	return &cp
}

type caseNorm struct {
	norm *normalize.Normalizer
	used []string
}

func buildCaseNormalizers(s *spec.Spec) ([]caseNorm, error) {
	base, err := normalize.New(s.Meta.Normalize, s.Meta.Replace)
	if err != nil {
		return nil, err
	}
	out := make([]caseNorm, len(s.Cases))
	for i, c := range s.Cases {
		if len(c.Normalize) == 0 && len(c.Replace) == 0 {
			out[i] = caseNorm{norm: base, used: s.Meta.Normalize}
			continue
		}
		names := make([]string, 0, len(s.Meta.Normalize)+len(c.Normalize))
		names = append(names, s.Meta.Normalize...)
		names = append(names, c.Normalize...)
		rules := make([]spec.Rule, 0, len(s.Meta.Replace)+len(c.Replace))
		rules = append(rules, s.Meta.Replace...)
		rules = append(rules, c.Replace...)
		n, err := normalize.New(names, rules)
		if err != nil {
			return nil, fmt.Errorf("case %q: %w", c.Name, err)
		}
		out[i] = caseNorm{norm: n, used: names}
	}
	return out, nil
}

// fixers returns the built-in normalizers, not already in use, that each on
// their own make two differing runs of a case compare equal.
func fixers(used []string, a, b *spec.Result, ca, cb normalize.Context, o diff.Options) []string {
	var out []string
	for _, name := range normalize.Builtins() {
		if slices.Contains(used, name) {
			continue
		}
		n, _ := normalize.New([]string{name}, nil)
		x, y := *a, *b
		n.Result(&x, ca)
		n.Result(&y, cb)
		if diff.Compare(&x, &y, o) == nil {
			out = append(out, name)
		}
	}
	return out
}

// Resolve checks that a command can be executed.
func Resolve(command string) (string, error) {
	prog, _ := runner.SplitCommand(command)
	p, err := exec.LookPath(prog)
	if err != nil {
		return "", fmt.Errorf("cannot find %q: %w", command, err)
	}
	return p, nil
}

func each(cases []*spec.Case, f func(int, *spec.Case)) {
	var wg sync.WaitGroup
	ch := make(chan int)
	jobs := max(Jobs, 1)
	for w := 0; w < jobs; w++ {
		wg.Add(1)
		go func() {
			defer wg.Done()
			for i := range ch {
				f(i, cases[i])
			}
		}()
	}
	for i := range cases {
		ch <- i
	}
	close(ch)
	wg.Wait()
}

// DefaultRuns is how many times each case runs while recording unless
// RecordOptions.Runs says otherwise; any difference between runs marks the
// case flaky (excluded from diffs). MaxRuns caps the count.
const (
	DefaultRuns = 3
	MaxRuns     = 50
)

// CheckRuns reports whether n is a usable run count.
func CheckRuns(n int) error {
	if n < 1 || n > MaxRuns {
		return fmt.Errorf("runs must be between 1 and %d, got %d", MaxRuns, n)
	}
	return nil
}

// RecordOptions control a record pass.
type RecordOptions struct {
	// OnlyMissing records only cases that have no expectation yet.
	OnlyMissing bool
	// Partial avoids overwriting recorded_from when only a subset of cases is recorded.
	Partial bool
	// Runs is how many times each case runs; 0 means DefaultRuns and 1
	// turns flaky detection off.
	Runs int
}

// RecordStats summarizes a record pass.
type RecordStats struct {
	Recorded, Flaky, TimedOut int
	// Fixes counts, per built-in normalizer not in the spec, the flaky
	// cases whose runs would compare equal with it.
	Fixes map[string]int
}

// Record runs every case o.Runs times against the spec's command and stores the
// normalized result; cases whose runs differ are marked flaky.
func Record(s *spec.Spec, o RecordOptions) (RecordStats, error) {
	var st RecordStats
	runs := o.Runs
	if runs == 0 {
		runs = DefaultRuns
	}
	if err := CheckRuns(runs); err != nil {
		return st, err
	}
	onlyMissing := o.OnlyMissing
	norms, err := buildCaseNormalizers(s)
	if err != nil {
		return st, err
	}
	if _, err := Resolve(s.Meta.Command); err != nil {
		return st, err
	}
	var mu sync.Mutex
	var firstErr error
	each(s.Cases, func(i int, c *spec.Case) {
		if onlyMissing && c.Expect != nil {
			return
		}
		cn := norms[i]
		r1, c1, _, err := execCtx(s, cn.norm, s.Meta.Command, c)
		flaky := false
		var fix []string
		for k := 1; k < runs && err == nil && !flaky; k++ {
			var r2 *spec.Result
			var c2 normalize.Context
			if r2, c2, _, err = execCtx(s, cn.norm, s.Meta.Command, c); err == nil {
				flaky = diff.Compare(r1, r2, diff.Options{}) != nil
				if flaky {
					fix = fixers(cn.used, r1, r2, c1, c2, diff.Options{})
				}
			}
		}
		mu.Lock()
		defer mu.Unlock()
		if err != nil {
			if firstErr == nil {
				firstErr = err
			}
			return
		}
		c.Expect = r1
		c.Flaky = flaky
		if c.Flaky {
			st.Flaky++
			for _, f := range fix {
				if st.Fixes == nil {
					st.Fixes = map[string]int{}
				}
				st.Fixes[f]++
			}
		}
		if r1.TimedOut {
			st.TimedOut++
		}
		st.Recorded++
	})
	if firstErr != nil {
		return st, firstErr
	}
	for _, c := range s.Cases {
		if err := s.SaveCase(c); err != nil {
			return st, err
		}
	}
	if v := VersionLine(s.Meta.Command); v != "" && ((!onlyMissing && !o.Partial) || s.Meta.RecordedFrom == "") && v != s.Meta.RecordedFrom {
		s.Meta.RecordedFrom = v
		if err := s.SaveMeta(); err != nil {
			return st, err
		}
	}
	return st, nil
}

// VersionLine returns the first non-empty line that `command --version` prints,
// or "" if the command has no working --version.
func VersionLine(command string) string {
	path, err := Resolve(command)
	if err != nil {
		return ""
	}
	_, pre := runner.SplitCommand(command)
	ctx, cancel := context.WithTimeout(context.Background(), 2*time.Second)
	defer cancel()
	cmd := exec.CommandContext(ctx, path, append(pre, "--version")...)
	out, err := cmd.Output()
	if err != nil {
		return ""
	}
	for _, l := range strings.Split(string(out), "\n") {
		if l = strings.TrimSpace(l); l != "" {
			// Some tools (GNU sed, for one) print argv[0] here, which is the
			// resolved path; keep only the program name so the spec does not
			// carry a path from the recording machine.
			if rest, ok := strings.CutPrefix(l, path); ok {
				l = filepath.Base(path) + rest
			}
			if len(l) > 120 {
				l = l[:120]
			}
			return l
		}
	}
	return ""
}

// CaseResult is the outcome of replaying one case.
type CaseResult struct {
	Case       *spec.Case
	Got        *spec.Result
	Mismatches []diff.Mismatch
	Skipped    string
	Err        error
	Elapsed    time.Duration
}

// Report is the outcome of a replay.
type Report struct {
	Command                 string
	RecordedFrom            string // version line the expectations were recorded from
	Version                 string // version line of the command replayed now
	Results                 []CaseResult
	Pass, Fail, Skip, Error int
	ByField                 map[string]int
	// Fixes counts, per built-in normalizer not in the spec, the failing
	// cases that differ only in what that normalizer removes.
	Fixes   map[string]int
	Elapsed time.Duration
}

// Replay runs all cases against command (the spec's own command if empty).
func Replay(s *spec.Spec, command string, o diff.Options) (*Report, error) {
	if command == "" {
		command = s.Meta.Command
	}
	path, err := Resolve(command)
	if err != nil {
		return nil, err
	}
	_ = path
	norms, err := buildCaseNormalizers(s)
	if err != nil {
		return nil, err
	}
	rep := &Report{Command: command, Results: make([]CaseResult, len(s.Cases)), ByField: map[string]int{},
		RecordedFrom: s.Meta.RecordedFrom, Version: VersionLine(command)}
	start := time.Now()
	var mu sync.Mutex
	each(s.Cases, func(i int, c *spec.Case) {
		cr := CaseResult{Case: c}
		cn := norms[i]
		var fix []string
		switch {
		case c.Expect == nil:
			cr.Skipped = "not recorded"
		case c.Flaky:
			cr.Skipped = "flaky"
		default:
			var ctx normalize.Context
			cr.Got, ctx, cr.Elapsed, cr.Err = execCtx(s, cn.norm, command, c)
			if cr.Err == nil {
				cr.Mismatches = diff.Compare(c.Expect, cr.Got, o)
				if len(cr.Mismatches) > 0 {
					// The expectation is already normalized; give its side
					// the recorded command so cmd still has a name to replace.
					fix = fixers(cn.used, c.Expect, cr.Got, normalize.Context{Command: s.Meta.Command}, ctx, o)
				}
			}
		}
		mu.Lock()
		rep.Results[i] = cr
		for _, f := range fix {
			if rep.Fixes == nil {
				rep.Fixes = map[string]int{}
			}
			rep.Fixes[f]++
		}
		mu.Unlock()
	})
	rep.Elapsed = time.Since(start)
	for _, r := range rep.Results {
		switch {
		case r.Skipped != "":
			rep.Skip++
		case r.Err != nil:
			rep.Error++
		case len(r.Mismatches) > 0:
			rep.Fail++
			for _, m := range r.Mismatches {
				rep.ByField[m.Field]++
			}
		default:
			rep.Pass++
		}
	}
	return rep, nil
}
