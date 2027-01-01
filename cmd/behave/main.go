// Command behave records how a CLI behaves and checks that another
// implementation behaves the same.
package main

import (
	"bytes"
	"context"
	"encoding/base64"
	"encoding/json"
	"errors"
	"flag"
	"fmt"
	"os"
	"path/filepath"
	"sort"
	"strings"
	"text/tabwriter"
	"unicode/utf8"

	"github.com/emirmrkaljevic/behave/internal/diff"
	"github.com/emirmrkaljevic/behave/internal/engine"
	"github.com/emirmrkaljevic/behave/internal/junit"
	"github.com/emirmrkaljevic/behave/internal/markdown"
	behavemcp "github.com/emirmrkaljevic/behave/internal/mcp"
	"github.com/emirmrkaljevic/behave/internal/normalize"
	"github.com/emirmrkaljevic/behave/internal/probe"
	"github.com/emirmrkaljevic/behave/internal/spec"
)

var version = "0.1.0-dev"

const usage = `behave - record how a CLI behaves, prove a rewrite behaves the same

Usage:
  behave probe <cmd> [flags]            discover flags, generate and record cases
  behave add <spec-dir> [flags] -- ARGS  add (and record) one hand-written case
  behave record <spec-dir>              (re)record expectations from the original
  behave run <spec-dir>                 replay against the original (regression check)
  behave diff <spec-dir> --impl <bin>   replay against another implementation
  behave list <spec-dir>                list the cases in a spec (file, exit, name)
  behave coverage <spec-dir>            which documented flags the cases exercise
  behave mcp                            serve the MCP tools over stdio
  behave normalizers                    list built-in output normalizers
  behave version

Run 'behave <command> -h' for flags.
`

type multi []string

func (m *multi) String() string     { return strings.Join(*m, ",") }
func (m *multi) Set(v string) error { *m = append(*m, v); return nil }

func main() {
	if len(os.Args) < 2 {
		fmt.Fprint(os.Stderr, usage)
		os.Exit(2)
	}
	var err error
	code := 0
	args := os.Args[2:]
	switch os.Args[1] {
	case "probe":
		err = cmdProbe(args)
	case "add":
		err = cmdAdd(args)
	case "record":
		err = cmdRecord(args)
	case "run":
		code, err = cmdRun(args, false)
	case "diff":
		code, err = cmdRun(args, true)
	case "list":
		err = cmdList(args)
	case "coverage":
		code, err = cmdCoverage(args)
	case "mcp":
		err = behavemcp.Run(context.Background(), version)
	case "normalizers":
		for _, n := range normalize.Names() {
			fmt.Println(n)
		}
	case "version", "--version":
		fmt.Println("behave", version)
	case "-h", "--help", "help":
		fmt.Print(usage)
	default:
		fmt.Fprintf(os.Stderr, "behave: unknown command %q\n\n%s", os.Args[1], usage)
		os.Exit(2)
	}
	if err != nil {
		fmt.Fprintln(os.Stderr, "behave:", err)
		if errors.Is(err, flag.ErrHelp) {
			os.Exit(2)
		}
		if code != 0 {
			os.Exit(code)
		}
		os.Exit(1)
	}
	os.Exit(code)
}

// parse lets flags appear after positional arguments. Everything from the
// first "--" in flag position on is returned unparsed, "--" included.
func parse(fs *flag.FlagSet, args []string) ([]string, error) {
	args, rest := splitDashDash(fs, args)
	var pos []string
	for {
		if err := fs.Parse(args); err != nil {
			return nil, err
		}
		args = fs.Args()
		if len(args) == 0 {
			return append(pos, rest...), nil
		}
		pos = append(pos, args[0])
		args = args[1:]
	}
}

// splitDashDash splits args at the first "--" that is not the value of a flag.
func splitDashDash(fs *flag.FlagSet, args []string) (before, rest []string) {
	for i := 0; i < len(args); i++ {
		a := args[i]
		if a == "--" {
			return args[:i], args[i:]
		}
		if len(a) < 2 || a[0] != '-' || strings.Contains(a, "=") {
			continue
		}
		f := fs.Lookup(strings.TrimLeft(a, "-"))
		if f == nil {
			continue
		}
		if b, ok := f.Value.(interface{ IsBoolFlag() bool }); ok && b.IsBoolFlag() {
			continue
		}
		i++ // skip the flag's value
	}
	return args, nil
}

func cmdProbe(args []string) error {
	fs := flag.NewFlagSet("probe", flag.ContinueOnError)
	out := fs.String("out", "", "spec directory to write (default: behave-<cmd>)")
	var argSamples, skip, helpArgs, envs, unsetEnvs, norms, replaces multi
	fs.Var(&argSamples, "arg", "positional argument sample, repeatable (e.g. a jq filter)")
	fs.Var(&skip, "skip-flag", "never use this flag, repeatable")
	fs.Var(&helpArgs, "help-arg", "argument that prints help (default --help, then -h)")
	fs.Var(&envs, "env", "spec-wide environment variable KEY=VALUE, repeatable")
	fs.Var(&unsetEnvs, "unset-env", "default environment variable to remove for every case, repeatable")
	fs.Var(&norms, "normalize", "extra spec-wide built-in normalizer added to the default set, repeatable")
	fs.Var(&replaces, "replace", "spec-wide regex replacement PATTERN=>WITH, repeatable")
	inputs := fs.String("inputs", "auto", "stdin samples: text, json, both, auto")
	max := fs.Int("max", 500, "maximum number of cases")
	timeout := fs.Int("timeout", 5000, "per-case timeout in ms")
	noFile := fs.Bool("no-file-input", false, "do not pass samples as file arguments")
	sample := fs.String("sample-files", "auto", "create a small sample directory tree in each case's work dir: auto, on, off")
	dry := fs.Bool("dry-run", false, "print discovered flags and case count, write nothing")
	runs := fs.Int("runs", engine.DefaultRuns, "run each case this many times while recording; any difference marks it flaky")
	pos, err := parse(fs, args)
	if err != nil {
		return err
	}
	if len(pos) != 1 {
		return errors.New("usage: behave probe <cmd> [flags]")
	}
	if err := checkRuns(*runs); err != nil {
		return err
	}
	if *timeout < 0 {
		return fmt.Errorf("--timeout %d: must be >= 0", *timeout)
	}
	var envMap map[string]string
	for _, e := range envs {
		k, v, ok := strings.Cut(e, "=")
		if !ok || k == "" {
			return fmt.Errorf("--env %q: want KEY=VALUE", e)
		}
		if envMap == nil {
			envMap = map[string]string{}
		}
		envMap[k] = v
	}
	for _, k := range unsetEnvs {
		if k == "" || strings.Contains(k, "=") {
			return fmt.Errorf("--unset-env %q: want a variable name", k)
		}
	}
	var rules []spec.Rule
	for _, r := range replaces {
		p, w, ok := strings.Cut(r, "=>")
		if !ok || p == "" {
			return fmt.Errorf("--replace %q: want PATTERN=>WITH", r)
		}
		rules = append(rules, spec.Rule{Pattern: p, With: w})
	}
	if _, err := normalize.New(norms, rules); err != nil {
		return err
	}
	command := pos[0]
	if _, err := engine.Resolve(command); err != nil {
		return err
	}
	help := probe.HelpText(command, helpArgs)
	flags := probe.ParseHelp(help)
	ins, mode, err := probe.InputsFor(*inputs, help)
	if err != nil {
		return err
	}
	opts := probe.Options{Args: argSamples, Inputs: ins, Skip: skip, Max: *max, FileInput: !*noFile}
	switch *sample {
	case "on":
		opts.SampleFiles = probe.SampleDir
	case "auto":
		if probe.WantsSampleDir(help) {
			opts.SampleFiles = probe.SampleDir
		}
	case "off":
	default:
		return fmt.Errorf("--sample-files must be auto, on or off, got %q", *sample)
	}
	cases := probe.Generate(flags, opts)
	extra := ""
	if opts.SampleFiles != nil {
		extra = ", sample files in work dir"
	}
	fmt.Printf("discovered %d flags, generated %d cases (%s inputs%s)\n", len(flags), len(cases), mode, extra)
	if *dry {
		for _, f := range flags {
			vals := ""
			if len(f.Values) > 0 {
				vals = "  {" + strings.Join(f.Values, ",") + "}"
			}
			fmt.Printf("  %-4s %-28s %s%s\n", f.Short, f.Long, f.Value, vals)
		}
		return nil
	}
	dir := *out
	if dir == "" {
		dir = "behave-" + spec.Slug(filepath.Base(command))
	}
	sp, st, err := engine.Create(dir, command, cases, engine.CreateOptions{
		TimeoutMS:  *timeout,
		RecordedBy: "behave " + version,
		Env:        envMap,
		UnsetEnv:   unsetEnvs,
		Normalize:  norms,
		Replace:    rules,
		Runs:       *runs,
	})
	if err != nil {
		return err
	}
	fmt.Printf("recorded %d cases from %s into %s (%d flaky, %d timed out)\n", st.Recorded, command, sp.Dir, st.Flaky, st.TimedOut)
	printFixes(st.Fixes)
	return nil
}

func cmdRecord(args []string) error {
	fs := flag.NewFlagSet("record", flag.ContinueOnError)
	missing := fs.Bool("missing", false, "only record cases without expectations")
	runs := fs.Int("runs", engine.DefaultRuns, "run each case this many times; any difference marks it flaky")
	var tags, skipTags multi
	fs.Var(&tags, "tag", "only record cases with this tag, repeatable")
	fs.Var(&skipTags, "skip-tag", "skip cases with this tag, repeatable")
	caseRe := fs.String("case", "", "only record cases whose name or file name matches this regexp")
	pos, err := parse(fs, args)
	if err != nil {
		return err
	}
	if err := checkRuns(*runs); err != nil {
		return err
	}
	if len(pos) != 1 {
		return errors.New("usage: behave record <spec-dir> [--missing] [--runs N] [--tag T] [--skip-tag T] [--case regexp]")
	}
	s, err := spec.Load(pos[0])
	if err != nil {
		return err
	}
	partial := len(tags) > 0 || len(skipTags) > 0 || *caseRe != ""
	s.Cases = filterCases(s.Cases, tags, skipTags)
	if *caseRe != "" {
		s.Cases, err = spec.SelectCases(s.Cases, *caseRe)
		if err != nil {
			return err
		}
	}
	st, err := engine.Record(s, engine.RecordOptions{OnlyMissing: *missing, Partial: partial, Runs: *runs})
	if err != nil {
		return err
	}
	fmt.Printf("recorded %d cases (%d flaky, %d timed out)\n", st.Recorded, st.Flaky, st.TimedOut)
	printFixes(st.Fixes)
	return nil
}

// printFixes names built-in normalizers that would make flaky cases stable.
func printFixes(fixes map[string]int) {
	names := make([]string, 0, len(fixes))
	for k := range fixes {
		names = append(names, k)
	}
	sort.Strings(names)
	for _, k := range names {
		fmt.Printf("  %d flaky case(s) would be stable with the %q normalizer (add it to normalize: in behave.yaml and run behave record)\n", fixes[k], k)
	}
}

// checkRuns validates --runs. One run turns flaky detection off; more runs
// catch output that only changes now and then.
func checkRuns(n int) error {
	if err := engine.CheckRuns(n); err != nil {
		return fmt.Errorf("--%w", err)
	}
	return nil
}

func cmdAdd(args []string) error {
	fs := flag.NewFlagSet("add", flag.ContinueOnError)
	name := fs.String("name", "", "case name")
	stdin := fs.String("stdin", "", "stdin content")
	cwd := fs.String("cwd", "", "relative subdirectory inside the work dir to run in")
	var files, fileFroms, modes, mtimes, envs, unsetEnvs, norms, replaces, tags multi
	fs.Var(&files, "file", "input file NAME=CONTENT, repeatable")
	fs.Var(&fileFroms, "file-from", "input file NAME=PATH, contents read from PATH (binary is stored as base64), repeatable")
	fs.Var(&modes, "mode", "input file mode PATH=OCTAL, repeatable")
	fs.Var(&mtimes, "mtime", "input file modification time PATH=RFC3339, repeatable")
	fs.Var(&envs, "env", "environment variable KEY=VALUE, repeatable")
	fs.Var(&unsetEnvs, "unset-env", "default environment variable to remove, repeatable")
	fs.Var(&norms, "normalize", "extra built-in normalizer for this case, repeatable")
	fs.Var(&replaces, "replace", "extra regex replacement PATTERN=>WITH for this case, repeatable")
	fs.Var(&tags, "tag", "tag to attach to the case, repeatable")
	timeout := fs.Int("timeout", 0, "per-case timeout in ms (0 uses spec default)")
	stdoutLimit := fs.Int("stdout-limit", 0, "close stdout after this many bytes, like piping into head -c (0 reads it all)")
	runs := fs.Int("runs", engine.DefaultRuns, "run the case this many times; any difference marks it flaky")
	rest, err := parse(fs, args)
	if err != nil {
		return err
	}
	if len(rest) < 1 || rest[0] == "--" {
		return errors.New("usage: behave add <spec-dir> [--name N] [--stdin S] [--file N=C] [--mode P=OCTAL] [--mtime P=TIME] [--env K=V] [--unset-env K] [--cwd DIR] [--normalize N] [--replace P=>W] [--tag T] [--timeout MS] [--stdout-limit N] [--runs N] -- ARGS...")
	}
	if err := checkRuns(*runs); err != nil {
		return err
	}
	if *timeout < 0 {
		return fmt.Errorf("--timeout %d: must be >= 0", *timeout)
	}
	if *stdoutLimit < 0 {
		return fmt.Errorf("--stdout-limit %d: must be >= 0", *stdoutLimit)
	}
	s, err := spec.Load(rest[0])
	if err != nil {
		return err
	}
	cargs := rest[1:]
	if len(cargs) > 0 && cargs[0] == "--" {
		cargs = cargs[1:]
	}
	c := &spec.Case{Name: *name, Args: append([]string{}, cargs...), Cwd: *cwd, UnsetEnv: unsetEnvs, Normalize: norms, TimeoutMS: *timeout, StdoutLimit: *stdoutLimit, Tags: []string{"manual"}}
	for _, t := range tags {
		if t != "" && !contains(c.Tags, t) {
			c.Tags = append(c.Tags, t)
		}
	}
	if c.Name == "" {
		c.Name = "manual " + strings.Join(cargs, " ")
	}
	if *stdin != "" {
		c.Stdin = spec.NewBlob([]byte(*stdin))
	}
	for _, f := range files {
		k, v, ok := strings.Cut(f, "=")
		if !ok {
			return fmt.Errorf("--file %q: want NAME=CONTENT", f)
		}
		if c.Files == nil {
			c.Files = map[string]string{}
		}
		c.Files[k] = v
	}
	for _, f := range fileFroms {
		k, path, ok := strings.Cut(f, "=")
		if !ok || k == "" || path == "" {
			return fmt.Errorf("--file-from %q: want NAME=PATH", f)
		}
		data, err := os.ReadFile(path)
		if err != nil {
			return fmt.Errorf("--file-from %s: %w", k, err)
		}
		if c.Files == nil {
			c.Files = map[string]string{}
		}
		if utf8.Valid(data) && !bytes.ContainsRune(data, 0) {
			c.Files[k] = string(data)
		} else {
			c.Files[k] = "[base64: " + base64.StdEncoding.EncodeToString(data) + "]"
		}
	}
	for _, m := range modes {
		k, v, ok := strings.Cut(m, "=")
		if !ok || k == "" || v == "" {
			return fmt.Errorf("--mode %q: want PATH=OCTAL", m)
		}
		if c.Modes == nil {
			c.Modes = map[string]string{}
		}
		c.Modes[k] = v
	}
	for _, m := range mtimes {
		k, v, ok := strings.Cut(m, "=")
		if !ok || k == "" || v == "" {
			return fmt.Errorf("--mtime %q: want PATH=RFC3339", m)
		}
		if c.Mtimes == nil {
			c.Mtimes = map[string]string{}
		}
		c.Mtimes[k] = v
	}
	for _, e := range envs {
		k, v, ok := strings.Cut(e, "=")
		if !ok || k == "" {
			return fmt.Errorf("--env %q: want KEY=VALUE", e)
		}
		if c.Env == nil {
			c.Env = map[string]string{}
		}
		c.Env[k] = v
	}
	for _, k := range unsetEnvs {
		if k == "" || strings.Contains(k, "=") {
			return fmt.Errorf("--unset-env %q: want a variable name", k)
		}
	}
	for _, r := range replaces {
		p, w, ok := strings.Cut(r, "=>")
		if !ok || p == "" {
			return fmt.Errorf("--replace %q: want PATTERN=>WITH", r)
		}
		c.Replace = append(c.Replace, spec.Rule{Pattern: p, With: w})
	}
	if _, err := normalize.New(c.Normalize, c.Replace); err != nil {
		return err
	}
	if err := s.SaveCase(c); err != nil {
		return err
	}
	if _, err := engine.Record(s, engine.RecordOptions{OnlyMissing: true, Runs: *runs}); err != nil {
		return err
	}
	flaky := ""
	if c.Flaky {
		flaky = ", flaky"
	}
	fmt.Printf("added %s (exit %d%s%s)\n", c.File, c.Expect.Exit, flaky, fileNote(c.Expect))
	return nil
}

// fileNote says how many files a recorded case wrote and removed, so add
// shows that they are part of the expectation.
func fileNote(r *spec.Result) string {
	if r == nil {
		return ""
	}
	var parts []string
	if n := len(r.Files); n > 0 {
		parts = append(parts, plural(n, "file")+" written")
	}
	if n := len(r.Removed); n > 0 {
		parts = append(parts, plural(n, "file")+" removed")
	}
	if len(parts) == 0 {
		return ""
	}
	return ", " + strings.Join(parts, ", ")
}

func plural(n int, word string) string {
	if n == 1 {
		return "1 " + word
	}
	return fmt.Sprintf("%d %ss", n, word)
}

func cmdRun(args []string, needImpl bool) (int, error) {
	name, usage := "run", "usage: behave run <spec-dir> [flags]"
	if needImpl {
		name, usage = "diff", "usage: behave diff <spec-dir> --impl <bin> [flags]"
	}
	fs := flag.NewFlagSet(name, flag.ContinueOnError)
	impl := fs.String("impl", "", "implementation to test, may include leading arguments like \"busybox sed\" (default: the recorded command)")
	ignStderr := fs.Bool("ignore-stderr", false, "do not compare stderr (error message wording)")
	ignExit := fs.Bool("ignore-exit", false, "do not compare exit codes")
	verbose := fs.Bool("v", false, "show every failing case")
	maxFail := fs.Int("max-failures", 10, "failing cases to show in detail")
	asJSON := fs.Bool("json", false, "print a JSON report")
	junitPath := fs.String("junit", "", "write a JUnit XML report to this file")
	mdPath := fs.String("markdown", "", "append a Markdown report to this file (e.g. $GITHUB_STEP_SUMMARY)")
	var tags, skipTags multi
	fs.Var(&tags, "tag", "only run cases with this tag, repeatable")
	fs.Var(&skipTags, "skip-tag", "skip cases with this tag, repeatable (e.g. meta for --help/--version)")
	caseRe := fs.String("case", "", "only run cases whose name or file name matches this regexp")
	jobs := fs.Int("jobs", engine.Jobs, "parallel jobs")
	timeout := fs.Int("timeout", 0, "per-case timeout in ms for this replay, replacing the spec and case timeouts (0 keeps them)")
	pos, err := parse(fs, args)
	if err != nil {
		return 2, err
	}
	if len(pos) != 1 || (needImpl && *impl == "") {
		return 2, errors.New(usage)
	}
	if *timeout < 0 {
		return 2, fmt.Errorf("--timeout %d: must be >= 0", *timeout)
	}
	engine.Jobs = *jobs
	s, err := spec.Load(pos[0])
	if err != nil {
		return 2, err
	}
	s.Cases = filterCases(s.Cases, tags, skipTags)
	if *caseRe != "" {
		s.Cases, err = spec.SelectCases(s.Cases, *caseRe)
		if err != nil {
			return 2, err
		}
	}
	engine.OverrideTimeout(s, *timeout)
	rep, err := engine.Replay(s, *impl, diff.Options{IgnoreStderr: *ignStderr, IgnoreExit: *ignExit})
	if err != nil {
		return 2, err
	}
	if *asJSON {
		printJSON(rep)
	} else {
		printReport(s, rep, *verbose, *maxFail)
	}
	if *junitPath != "" {
		f, err := os.Create(*junitPath)
		if err != nil {
			return 2, err
		}
		err = junit.Write(f, rep)
		closeErr := f.Close()
		if err != nil {
			return 2, err
		}
		if closeErr != nil {
			return 2, closeErr
		}
	}
	if *mdPath != "" {
		f, err := os.OpenFile(*mdPath, os.O_APPEND|os.O_CREATE|os.O_WRONLY, 0o644)
		if err != nil {
			return 2, err
		}
		limit := *maxFail
		if *verbose {
			limit = 0
		}
		err = markdown.Write(f, rep, s.Meta.Command, limit)
		closeErr := f.Close()
		if err != nil {
			return 2, err
		}
		if closeErr != nil {
			return 2, closeErr
		}
	}
	if rep.Fail+rep.Error > 0 {
		return 1, nil
	}
	return 0, nil
}

func contains(xs []string, x string) bool {
	for _, y := range xs {
		if x == y {
			return true
		}
	}
	return false
}

func color(code, s string) string {
	if os.Getenv("NO_COLOR") != "" {
		return s
	}
	if fi, err := os.Stdout.Stat(); err != nil || fi.Mode()&os.ModeCharDevice == 0 {
		return s
	}
	return "\x1b[" + code + "m" + s + "\x1b[0m"
}

func printReport(s *spec.Spec, rep *engine.Report, verbose bool, maxFail int) {
	shown := 0
	for _, r := range rep.Results {
		if r.Err == nil && len(r.Mismatches) == 0 {
			continue
		}
		if !verbose && shown == maxFail {
			fmt.Printf("… %d more failing cases (use -v)\n\n", rep.Fail+rep.Error-shown)
			break
		}
		shown++
		fmt.Printf("%s %s  %s\n", color("31", "✗"), r.Case.Name, color("2", filepath.Base(r.Case.File)))
		fmt.Printf("  %s %s\n", color("2", "$ "+filepath.Base(rep.Command)), spec.QuoteArgs(r.Case.Args))
		if r.Err != nil {
			fmt.Printf("  error: %v\n", r.Err)
		}
		for _, m := range r.Mismatches {
			fmt.Printf("  %s\n", color("33", m.Field+":"))
			for _, l := range strings.Split(strings.TrimRight(m.Text, "\n"), "\n") {
				switch {
				case strings.HasPrefix(l, "-"):
					l = color("31", l)
				case strings.HasPrefix(l, "+"):
					l = color("32", l)
				}
				fmt.Printf("    %s\n", l)
			}
		}
		fmt.Println()
	}
	printFlagTable(rep)
	total := len(rep.Results)
	var fields []string
	for f, n := range rep.ByField {
		fields = append(fields, fmt.Sprintf("%s %d", f, n))
	}
	sort.Strings(fields)
	printVersions(s, rep)
	fmt.Printf("%s vs %s: %s, %s, %d skipped", s.Meta.Command, rep.Command,
		color("32", fmt.Sprintf("%d/%d passed", rep.Pass, total)), color("31", fmt.Sprintf("%d failed", rep.Fail)), rep.Skip)
	if rep.Error > 0 {
		fmt.Printf(", %d errors", rep.Error)
	}
	if len(fields) > 0 {
		fmt.Printf("  (differs in: %s)", strings.Join(fields, ", "))
	}
	fmt.Printf("  [%.1fs]\n", rep.Elapsed.Seconds())
	printDiffFixes(rep.Fixes)
}

// printDiffFixes names built-in normalizers that would hide every difference
// in some failing cases. The differences may still be real, so this only
// points at them; it does not suggest turning the normalizer on.
func printDiffFixes(fixes map[string]int) {
	names := make([]string, 0, len(fixes))
	for k := range fixes {
		names = append(names, k)
	}
	sort.Strings(names)
	for _, k := range names {
		fmt.Printf("  %d failing case(s) differ only in what the %q normalizer removes\n", fixes[k], k)
	}
}

// printVersions says which release the expectations come from and what was
// replayed, and warns when a failing plain run hits a different version of the original.
func printVersions(s *spec.Spec, rep *engine.Report) {
	if rep.RecordedFrom == "" {
		return
	}
	now := rep.Version
	if now == "" {
		now = "unknown version"
	}
	fmt.Println(color("2", fmt.Sprintf("recorded from: %s, replayed on: %s", rep.RecordedFrom, now)))
	if rep.Command == s.Meta.Command && rep.Fail+rep.Error > 0 && rep.Version != "" && rep.Version != rep.RecordedFrom {
		fmt.Println(color("33", "note: the original is now a different version than the one recorded;"+
			" differences may come from that upgrade (re-record with 'behave record' to accept them)"))
	}
}

func printJSON(rep *engine.Report) {
	type jcase struct {
		Name       string          `json:"name"`
		File       string          `json:"file"`
		Status     string          `json:"status"`
		Mismatches []diff.Mismatch `json:"mismatches,omitempty"`
		Error      string          `json:"error,omitempty"`
	}
	out := struct {
		Command      string         `json:"command"`
		RecordedFrom string         `json:"recorded_from,omitempty"`
		Version      string         `json:"version,omitempty"`
		Pass         int            `json:"pass"`
		Fail         int            `json:"fail"`
		Skip         int            `json:"skip"`
		Error        int            `json:"error"`
		ByField      map[string]int `json:"by_field"`
		Fixes        map[string]int `json:"normalizer_fixes,omitempty"`
		Cases        []jcase        `json:"cases"`
	}{Command: rep.Command, RecordedFrom: rep.RecordedFrom, Version: rep.Version, Pass: rep.Pass, Fail: rep.Fail, Skip: rep.Skip, Error: rep.Error, ByField: rep.ByField, Fixes: rep.Fixes}
	for _, r := range rep.Results {
		j := jcase{Name: r.Case.Name, File: r.Case.File, Status: "pass", Mismatches: r.Mismatches}
		switch {
		case r.Skipped != "":
			j.Status = "skip"
		case r.Err != nil:
			j.Status, j.Error = "error", r.Err.Error()
		case len(r.Mismatches) > 0:
			j.Status = "fail"
		}
		out.Cases = append(out.Cases, j)
	}
	enc := json.NewEncoder(os.Stdout)
	enc.SetIndent("", "  ")
	enc.Encode(out)
}

// printFlagTable lists the flags whose cases fail most, using "flag:" tags.
func printFlagTable(rep *engine.Report) {
	type st struct {
		name        string
		fail, total int
	}
	m := map[string]*st{}
	for _, r := range rep.Results {
		if r.Skipped != "" || contains(r.Case.Tags, "pair") {
			continue // pairs would blame a flag for its partner's difference
		}
		for _, t := range r.Case.Tags {
			name, ok := strings.CutPrefix(t, "flag:")
			if !ok {
				continue
			}
			if m[name] == nil {
				m[name] = &st{name: name}
			}
			m[name].total++
			if r.Err != nil || len(r.Mismatches) > 0 {
				m[name].fail++
			}
		}
	}
	var rows []*st
	for _, v := range m {
		if v.fail > 0 {
			rows = append(rows, v)
		}
	}
	if len(rows) == 0 {
		return
	}
	sort.Slice(rows, func(i, j int) bool {
		if rows[i].fail*rows[j].total != rows[j].fail*rows[i].total {
			return rows[i].fail*rows[j].total > rows[j].fail*rows[i].total
		}
		return rows[i].name < rows[j].name
	})
	fmt.Println("flags with differences:")
	for i, r := range rows {
		if i == 12 {
			fmt.Printf("  … %d more\n", len(rows)-i)
			break
		}
		fmt.Printf("  %-28s %3d/%-3d cases differ\n", r.name, r.fail, r.total)
	}
	fmt.Printf("flags fully compatible: %d of %d\n\n", len(m)-len(rows), len(m))
}

func cmdCoverage(args []string) (int, error) {
	fs := flag.NewFlagSet("coverage", flag.ContinueOnError)
	var helpArgs multi
	fs.Var(&helpArgs, "help-arg", "argument that prints help (default --help, then -h)")
	min := fs.Float64("min", 0, "exit 1 if fewer than this percent of flags are covered")
	asJSON := fs.Bool("json", false, "print the report as JSON")
	all := fs.Bool("all", false, "list covered flags too, not just the missing ones")
	pos, err := parse(fs, args)
	if err != nil {
		return 0, err
	}
	if len(pos) != 1 {
		return 0, errors.New("usage: behave coverage <spec-dir> [--min PCT] [--all] [--help-arg ARG] [--json]")
	}
	sp, err := spec.Load(pos[0])
	if err != nil {
		return 0, err
	}
	if _, err := engine.Resolve(sp.Meta.Command); err != nil {
		return 0, err
	}
	flags := probe.ParseHelp(probe.HelpText(sp.Meta.Command, helpArgs))
	if len(flags) == 0 {
		return 0, fmt.Errorf("no flags found in %s help output (try --help-arg)", sp.Meta.Command)
	}
	var lists [][]string
	for _, c := range sp.Cases {
		lists = append(lists, c.Args)
	}
	cov := probe.MeasureCoverage(flags, lists)
	pct := 100 * float64(cov.Covered()) / float64(len(flags))
	if *asJSON {
		type row struct {
			Flag          string         `json:"flag"`
			Short         string         `json:"short,omitempty"`
			Cases         int            `json:"cases"`
			Values        map[string]int `json:"values,omitempty"`
			MissingValues []string       `json:"missing_values,omitempty"`
		}
		vc, vn := cov.ValuesCovered()
		out := struct {
			Command       string   `json:"command"`
			Cases         int      `json:"cases"`
			Flags         int      `json:"flags"`
			Covered       int      `json:"covered"`
			Percent       float64  `json:"percent"`
			Values        int      `json:"values,omitempty"`
			ValuesCovered int      `json:"values_covered,omitempty"`
			PerFlag       []row    `json:"per_flag"`
			Undocumented  []string `json:"undocumented,omitempty"`
		}{sp.Meta.Command, len(sp.Cases), len(flags), cov.Covered(), pct, vn, vc, nil, cov.Unknown}
		for _, u := range cov.Flags {
			out.PerFlag = append(out.PerFlag, row{u.Flag.Name(), u.Flag.Short, u.Cases, u.ValueCases, u.MissingValues()})
		}
		b, _ := json.MarshalIndent(out, "", "  ")
		fmt.Println(string(b))
	} else {
		fmt.Printf("%s: %d cases exercise %d of %d documented flags (%.0f%%)\n", sp.Meta.Command, len(sp.Cases), cov.Covered(), len(flags), pct)
		var missing []string
		for _, u := range cov.Flags {
			if u.Cases == 0 {
				missing = append(missing, u.Flag.Name())
			} else if *all {
				fmt.Printf("  %-28s %d cases\n", u.Flag.Name(), u.Cases)
			}
		}
		if len(missing) > 0 {
			fmt.Printf("not exercised (%d): %s\n", len(missing), strings.Join(missing, " "))
		}
		if vc, vn := cov.ValuesCovered(); vn > 0 {
			fmt.Printf("listed values: %d of %d exercised (%.0f%%)\n", vc, vn, 100*float64(vc)/float64(vn))
			for _, u := range cov.Flags {
				if len(u.Flag.Values) == 0 {
					continue
				}
				if m := u.MissingValues(); len(m) > 0 {
					fmt.Printf("  %-28s missing %s\n", u.Flag.Name(), strings.Join(m, " "))
				} else if *all {
					fmt.Printf("  %-28s all %d values\n", u.Flag.Name(), len(u.Flag.Values))
				}
			}
		}
		if len(cov.Unknown) > 0 {
			fmt.Printf("used but not in help: %s\n", strings.Join(cov.Unknown, " "))
		}
	}
	if pct < *min {
		if !*asJSON {
			fmt.Printf("coverage %.0f%% is below --min %.0f%%\n", pct, *min)
		}
		return 1, nil
	}
	return 0, nil
}

// cmdList prints the cases in a spec without running anything, the same
// information the MCP behave_list_cases tool returns.
func cmdList(args []string) error {
	fs := flag.NewFlagSet("list", flag.ContinueOnError)
	var tags, skipTags multi
	fs.Var(&tags, "tag", "only list cases with this tag, repeatable")
	fs.Var(&skipTags, "skip-tag", "skip cases with this tag, repeatable")
	caseRe := fs.String("case", "", "only list cases whose name or file name matches this regexp")
	asJSON := fs.Bool("json", false, "print the list as JSON")
	flakyOnly := fs.Bool("flaky", false, "only list cases marked flaky (skipped by run and diff)")
	unrecorded := fs.Bool("unrecorded", false, "only list cases with no recorded expectation (what record --missing fills in)")
	pos, err := parse(fs, args)
	if err != nil {
		return err
	}
	if len(pos) != 1 {
		return errors.New("usage: behave list <spec-dir> [--tag T] [--skip-tag T] [--case regexp] [--flaky] [--unrecorded] [--json]")
	}
	s, err := spec.Load(pos[0])
	if err != nil {
		return err
	}
	cases := filterCases(s.Cases, tags, skipTags)
	if *caseRe != "" {
		cases, err = spec.SelectCases(cases, *caseRe)
		if err != nil {
			return err
		}
	}
	type row struct {
		File  string   `json:"file"`
		Name  string   `json:"name"`
		Args  []string `json:"args"`
		Exit  *int     `json:"exit"`
		Flaky bool     `json:"flaky,omitempty"`
		Tags  []string `json:"tags,omitempty"`
	}
	rows := make([]row, 0, len(cases))
	for _, c := range cases {
		if (*flakyOnly && !c.Flaky) || (*unrecorded && c.Expect != nil) {
			continue
		}
		r := row{File: filepath.Base(c.File), Name: c.Name, Args: c.Args, Flaky: c.Flaky, Tags: c.Tags}
		if r.Args == nil {
			r.Args = []string{}
		}
		if c.Expect != nil {
			exit := c.Expect.Exit
			r.Exit = &exit
		}
		rows = append(rows, r)
	}
	if *asJSON {
		b, _ := json.MarshalIndent(struct {
			Command string `json:"command"`
			Total   int    `json:"total"`
			Cases   []row  `json:"cases"`
		}{s.Meta.Command, len(rows), rows}, "", "  ")
		fmt.Println(string(b))
		return nil
	}
	w := tabwriter.NewWriter(os.Stdout, 0, 0, 2, ' ', 0)
	fmt.Fprintln(w, "FILE\tEXIT\tNAME\tCOMMAND")
	flaky := 0
	for _, r := range rows {
		exit := "-"
		if r.Exit != nil {
			exit = fmt.Sprint(*r.Exit)
		}
		name := r.Name
		if r.Flaky {
			name += " (flaky)"
			flaky++
		}
		cmd := strings.TrimSpace(s.Meta.Command + " " + spec.QuoteArgs(r.Args))
		fmt.Fprintf(w, "%s\t%s\t%s\t$ %s\n", r.File, exit, name, cmd)
	}
	w.Flush()
	if flaky > 0 {
		fmt.Printf("%d cases (%d flaky)\n", len(rows), flaky)
	} else {
		fmt.Printf("%d cases\n", len(rows))
	}
	return nil
}

// filterCases drops cases carrying a skip tag and, when tags is set, keeps
// only cases carrying one of them.
func filterCases(cases []*spec.Case, tags, skipTags []string) []*spec.Case {
	var keep []*spec.Case
	for _, c := range cases {
		skip := false
		for _, t := range c.Tags {
			skip = skip || contains(skipTags, t)
		}
		if skip {
			continue
		}
		if len(tags) > 0 {
			hit := false
			for _, t := range c.Tags {
				hit = hit || contains(tags, t)
			}
			if !hit {
				continue
			}
		}
		keep = append(keep, c)
	}
	return keep
}
