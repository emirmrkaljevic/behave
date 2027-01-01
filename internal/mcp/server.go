// Package mcp exposes behave as an MCP server so a coding assistant can
// explore a command-line tool, grow a spec, and check a port against it.
package mcp

import (
	"context"
	"errors"
	"fmt"
	"path/filepath"
	"strings"
	"time"

	"github.com/modelcontextprotocol/go-sdk/mcp"

	"github.com/emirmrkaljevic/behave/internal/diff"
	"github.com/emirmrkaljevic/behave/internal/engine"
	"github.com/emirmrkaljevic/behave/internal/normalize"
	"github.com/emirmrkaljevic/behave/internal/probe"
	"github.com/emirmrkaljevic/behave/internal/runner"
	"github.com/emirmrkaljevic/behave/internal/spec"
)

// NewServer builds the behave MCP server.
func NewServer(version string) *mcp.Server {
	s := mcp.NewServer(&mcp.Implementation{Name: "behave", Version: version}, &mcp.ServerOptions{
		Instructions: "behave records how a command-line tool behaves and checks whether another " +
			"implementation behaves the same. Typical flow: behave_exec to explore, behave_probe to " +
			"generate and record a spec, behave_add_case for interesting cases you find, then " +
			"behave_diff with impl set to the new implementation. Fix differences and re-run behave_diff.",
	})
	mcp.AddTool(s, &mcp.Tool{Name: "behave_exec", Description: "Run a command once in an isolated temp " +
		"directory and return its exit code, stdout and stderr. Nothing is saved. Use it to explore a tool."}, execTool)
	mcp.AddTool(s, &mcp.Tool{Name: "behave_probe", Description: "Read a command's --help/man page, generate " +
		"test cases (flags, flag pairs, edge-case stdin, files, error paths) and record the command's behavior " +
		"into a new spec directory."}, probeTool(version))
	mcp.AddTool(s, &mcp.Tool{Name: "behave_add_case", Description: "Add one case to a spec and record the " +
		"original command's behavior for it."}, addTool)
	mcp.AddTool(s, &mcp.Tool{Name: "behave_list_cases", Description: "List the cases in a spec with their " +
		"arguments and recorded exit codes."}, listTool)
	mcp.AddTool(s, &mcp.Tool{Name: "behave_diff", Description: "Replay a spec against an implementation " +
		"(the recorded command if impl is empty) and report which cases and flags behave differently."}, diffTool)
	mcp.AddTool(s, &mcp.Tool{Name: "behave_coverage", Description: "Compare the flags documented in the " +
		"recorded command's --help with the flags the spec's cases use, and list the ones no case exercises. " +
		"Use it to decide which cases to add next."}, coverageTool)
	return s
}

// Run serves over stdio until the client disconnects.
func Run(ctx context.Context, version string) error {
	return NewServer(version).Run(ctx, &mcp.StdioTransport{})
}

type ExecIn struct {
	Command     string            `json:"command" jsonschema:"program name or path"`
	Args        []string          `json:"args,omitempty" jsonschema:"arguments"`
	Stdin       string            `json:"stdin,omitempty" jsonschema:"standard input"`
	Env         map[string]string `json:"env,omitempty" jsonschema:"environment variables, name to value"`
	UnsetEnv    []string          `json:"unset_env,omitempty" jsonschema:"default environment variables to remove, e.g. TZ or HOME"`
	Files       map[string]string `json:"files,omitempty" jsonschema:"files to create in the work dir, name to content"`
	Modes       map[string]string `json:"modes,omitempty" jsonschema:"initial octal modes for input files or directories, path to octal"`
	Mtimes      map[string]string `json:"mtimes,omitempty" jsonschema:"initial modification times for input files or directories, path to RFC3339 timestamp"`
	Cwd         string            `json:"cwd,omitempty" jsonschema:"relative subdirectory inside the work dir to run in"`
	TimeoutMS   int               `json:"timeout_ms,omitempty" jsonschema:"timeout in milliseconds (default 5000)"`
	StdoutLimit int               `json:"stdout_limit,omitempty" jsonschema:"close stdout after this many bytes, like piping into head -c (for commands that never stop writing)"`
}

type ExecOut struct {
	Exit      int               `json:"exit"`
	TimedOut  bool              `json:"timed_out,omitempty"`
	Stdout    string            `json:"stdout"`
	Stderr    string            `json:"stderr"`
	Files     map[string]string `json:"files_written,omitempty" jsonschema:"files the command created or changed in the work dir, name to content"`
	Removed   []string          `json:"files_removed,omitempty" jsonschema:"input files the command deleted"`
	Modes     map[string]string `json:"file_modes,omitempty" jsonschema:"non-default octal permission bits for files and dirs in the work dir"`
	Mtimes    map[string]string `json:"file_mtimes,omitempty" jsonschema:"explicit non-current UTC RFC3339 modification times set on files and dirs"`
	Links     [][]string        `json:"hard_links,omitempty" jsonschema:"groups of work-dir paths sharing an inode"`
	ElapsedMS int64             `json:"elapsed_ms"`
}

func execTool(_ context.Context, _ *mcp.CallToolRequest, in ExecIn) (*mcp.CallToolResult, ExecOut, error) {
	if in.Command == "" {
		return nil, ExecOut{}, errors.New("command is required")
	}
	c := &spec.Case{Args: in.Args, Env: in.Env, UnsetEnv: in.UnsetEnv, Files: in.Files, Modes: in.Modes, Mtimes: in.Mtimes, Cwd: in.Cwd, TimeoutMS: in.TimeoutMS, StdoutLimit: in.StdoutLimit}
	if in.Stdin != "" {
		c.Stdin = spec.NewBlob([]byte(in.Stdin))
	}
	o, err := runner.Run(in.Command, c, runner.DefaultTimeout)
	if err != nil {
		return nil, ExecOut{}, err
	}
	return nil, ExecOut{Exit: o.Result.Exit, TimedOut: o.Result.TimedOut, Stdout: clip(o.Result.Stdout.Bytes()),
		Stderr: clip(o.Result.Stderr.Bytes()), Files: clipFiles(o.Result.Files), Removed: o.Result.Removed, Modes: o.Result.Modes, Mtimes: o.Result.Mtimes, Links: o.Result.Links,
		ElapsedMS: o.Elapsed.Milliseconds()}, nil
}

type ProbeIn struct {
	Command   string            `json:"command" jsonschema:"program to probe"`
	Dir       string            `json:"dir" jsonschema:"spec directory to create"`
	Args      []string          `json:"args,omitempty" jsonschema:"positional argument samples, e.g. jq filters"`
	Inputs    string            `json:"inputs,omitempty" jsonschema:"stdin samples: text, json, both or auto (default)"`
	SkipFlags []string          `json:"skip_flags,omitempty" jsonschema:"flags never to use"`
	Max       int               `json:"max,omitempty" jsonschema:"maximum number of cases (default 500)"`
	Env       map[string]string `json:"env,omitempty" jsonschema:"spec-wide environment variables for every case, name to value"`
	UnsetEnv  []string          `json:"unset_env,omitempty" jsonschema:"default environment variables to remove for every case, e.g. TZ or HOME"`
	Normalize []string          `json:"normalize,omitempty" jsonschema:"extra spec-wide built-in normalizers added to the default set, e.g. quotes or sortlines"`
	Replace   []ReplaceRule     `json:"replace,omitempty" jsonschema:"spec-wide regex replacements applied to stdout and stderr"`
	Sample    string            `json:"sample_files,omitempty" jsonschema:"create a small sample directory tree in each work dir: auto (default; on when help mentions the current directory or recursion), on, off"`
	Runs      *int              `json:"runs,omitempty" jsonschema:"run each case this many times while recording, 1 to 50 (default 3); any difference marks the case flaky, 1 turns the check off"`
}

type ProbeOut struct {
	Dir      string   `json:"dir"`
	Flags    []string `json:"flags"`
	Cases    int      `json:"cases"`
	Flaky    int      `json:"flaky"`
	TimedOut int      `json:"timed_out"`
	// FlakyFixes maps a built-in normalizer to the number of flaky cases it
	// would make stable if added to the spec.
	FlakyFixes map[string]int `json:"flaky_fixes,omitempty"`
}

func probeTool(version string) mcp.ToolHandlerFor[ProbeIn, ProbeOut] {
	return func(_ context.Context, _ *mcp.CallToolRequest, in ProbeIn) (*mcp.CallToolResult, ProbeOut, error) {
		if in.Command == "" || in.Dir == "" {
			return nil, ProbeOut{}, errors.New("command and dir are required")
		}
		runs, err := runsArg(in.Runs)
		if err != nil {
			return nil, ProbeOut{}, err
		}
		if _, err := engine.Resolve(in.Command); err != nil {
			return nil, ProbeOut{}, err
		}
		help := probe.HelpText(in.Command, nil)
		flags := probe.ParseHelp(help)
		ins, _, err := probe.InputsFor(in.Inputs, help)
		if err != nil {
			return nil, ProbeOut{}, err
		}
		opts := probe.Options{Args: in.Args, Inputs: ins, Skip: in.SkipFlags, Max: in.Max, FileInput: true}
		if in.Sample == "on" || (in.Sample != "off" && probe.WantsSampleDir(help)) {
			opts.SampleFiles = probe.SampleDir
		}
		cases := probe.Generate(flags, opts)
		var rules []spec.Rule
		for _, r := range in.Replace {
			if r.Pattern == "" {
				return nil, ProbeOut{}, errors.New("replace: pattern is required")
			}
			rules = append(rules, spec.Rule{Pattern: r.Pattern, With: r.With})
		}
		sp, st, err := engine.Create(in.Dir, in.Command, cases, engine.CreateOptions{
			TimeoutMS:  5000,
			RecordedBy: "behave " + version,
			Env:        in.Env,
			UnsetEnv:   in.UnsetEnv,
			Normalize:  in.Normalize,
			Replace:    rules,
			Runs:       runs,
		})
		if err != nil {
			return nil, ProbeOut{}, err
		}
		out := ProbeOut{Dir: sp.Dir, Cases: len(sp.Cases), Flaky: st.Flaky, TimedOut: st.TimedOut, FlakyFixes: st.Fixes, Flags: []string{}}
		for _, f := range flags {
			out.Flags = append(out.Flags, f.Name())
		}
		return nil, out, nil
	}
}

type ReplaceRule struct {
	Pattern string `json:"pattern" jsonschema:"regular expression pattern"`
	With    string `json:"with" jsonschema:"replacement text"`
}

type AddIn struct {
	Dir         string            `json:"dir" jsonschema:"spec directory"`
	Name        string            `json:"name,omitempty" jsonschema:"short description of the case"`
	Args        []string          `json:"args" jsonschema:"arguments"`
	Stdin       string            `json:"stdin,omitempty" jsonschema:"standard input"`
	Env         map[string]string `json:"env,omitempty" jsonschema:"environment variables, name to value"`
	UnsetEnv    []string          `json:"unset_env,omitempty" jsonschema:"default environment variables to remove, e.g. TZ or HOME"`
	Files       map[string]string `json:"files,omitempty" jsonschema:"input files, name to content"`
	Modes       map[string]string `json:"modes,omitempty" jsonschema:"initial octal modes for input files or directories, path to octal"`
	Mtimes      map[string]string `json:"mtimes,omitempty" jsonschema:"initial modification times for input files or directories, path to RFC3339 timestamp"`
	Cwd         string            `json:"cwd,omitempty" jsonschema:"relative subdirectory inside the work dir to run in"`
	Normalize   []string          `json:"normalize,omitempty" jsonschema:"extra built-in normalizers for this case"`
	Replace     []ReplaceRule     `json:"replace,omitempty" jsonschema:"extra regex replacements for this case"`
	TimeoutMS   int               `json:"timeout_ms,omitempty" jsonschema:"per-case timeout in milliseconds (0 uses spec default)"`
	StdoutLimit int               `json:"stdout_limit,omitempty" jsonschema:"close stdout after this many bytes, like piping into head -c (0 reads it all)"`
	Tags        []string          `json:"tags,omitempty" jsonschema:"extra tags to attach to the case (manual is always included)"`
	Runs        *int              `json:"runs,omitempty" jsonschema:"run the case this many times while recording, 1 to 50 (default 3); any difference marks it flaky, 1 turns the check off"`
}

type CaseOut struct {
	File       string            `json:"file"`
	Name       string            `json:"name"`
	Args       []string          `json:"args"`
	Exit       int               `json:"exit"`
	TimedOut   bool              `json:"timed_out,omitempty"`
	Flaky      bool              `json:"flaky,omitempty"`
	Unrecorded bool              `json:"unrecorded,omitempty"`
	Stdout     string            `json:"stdout,omitempty"`
	Stderr     string            `json:"stderr,omitempty"`
	Files      map[string]string `json:"files_written,omitempty"`
	Removed    []string          `json:"files_removed,omitempty"`
	Modes      map[string]string `json:"file_modes,omitempty"`
	Mtimes     map[string]string `json:"file_mtimes,omitempty"`
	Links      [][]string        `json:"hard_links,omitempty"`
}

func addTool(_ context.Context, _ *mcp.CallToolRequest, in AddIn) (*mcp.CallToolResult, CaseOut, error) {
	runs, err := runsArg(in.Runs)
	if err != nil {
		return nil, CaseOut{}, err
	}
	if in.TimeoutMS < 0 {
		return nil, CaseOut{}, fmt.Errorf("timeout_ms %d: must be >= 0", in.TimeoutMS)
	}
	if in.StdoutLimit < 0 {
		return nil, CaseOut{}, fmt.Errorf("stdout_limit %d: must be >= 0", in.StdoutLimit)
	}
	s, err := spec.Load(in.Dir)
	if err != nil {
		return nil, CaseOut{}, err
	}
	c := &spec.Case{Name: in.Name, Args: append([]string{}, in.Args...), Env: in.Env, UnsetEnv: in.UnsetEnv, Files: in.Files, Modes: in.Modes, Mtimes: in.Mtimes, Cwd: in.Cwd, Normalize: in.Normalize, TimeoutMS: in.TimeoutMS, StdoutLimit: in.StdoutLimit, Tags: []string{"manual"}}
	for _, t := range in.Tags {
		if t != "" && !has(c.Tags, t) {
			c.Tags = append(c.Tags, t)
		}
	}
	if c.Name == "" {
		c.Name = "manual " + strings.Join(in.Args, " ")
	}
	if in.Stdin != "" {
		c.Stdin = spec.NewBlob([]byte(in.Stdin))
	}
	for _, k := range in.UnsetEnv {
		if k == "" || strings.Contains(k, "=") {
			return nil, CaseOut{}, fmt.Errorf("unset_env: invalid variable name %q", k)
		}
	}
	for _, r := range in.Replace {
		if r.Pattern == "" {
			return nil, CaseOut{}, errors.New("replace: pattern is required")
		}
		c.Replace = append(c.Replace, spec.Rule{Pattern: r.Pattern, With: r.With})
	}
	if _, err := normalize.New(c.Normalize, c.Replace); err != nil {
		return nil, CaseOut{}, err
	}
	if err := s.SaveCase(c); err != nil {
		return nil, CaseOut{}, err
	}
	if _, err := engine.Record(s, engine.RecordOptions{OnlyMissing: true, Runs: runs}); err != nil {
		return nil, CaseOut{}, err
	}
	return nil, CaseOut{File: filepath.Base(c.File), Name: c.Name, Args: c.Args, Exit: c.Expect.Exit, TimedOut: c.Expect.TimedOut, Flaky: c.Flaky,
		Stdout: clip(c.Expect.Stdout.Bytes()), Stderr: clip(c.Expect.Stderr.Bytes()),
		Files: clipFiles(c.Expect.Files), Removed: c.Expect.Removed, Modes: c.Expect.Modes, Mtimes: c.Expect.Mtimes, Links: c.Expect.Links}, nil
}

type ListIn struct {
	Dir        string `json:"dir" jsonschema:"spec directory"`
	Tag        string `json:"tag,omitempty" jsonschema:"only cases with this tag, e.g. flag:--sort or manual"`
	Flaky      bool   `json:"flaky,omitempty" jsonschema:"only cases marked flaky"`
	Unrecorded bool   `json:"unrecorded,omitempty" jsonschema:"only cases with no recorded expectations"`
}

type ListOut struct {
	Command string    `json:"command"`
	Total   int       `json:"total"`
	Cases   []CaseOut `json:"cases"`
}

func listTool(_ context.Context, _ *mcp.CallToolRequest, in ListIn) (*mcp.CallToolResult, ListOut, error) {
	s, err := spec.Load(in.Dir)
	if err != nil {
		return nil, ListOut{}, err
	}
	out := ListOut{Command: s.Meta.Command, Cases: []CaseOut{}}
	for _, c := range s.Cases {
		if in.Tag != "" && !has(c.Tags, in.Tag) {
			continue
		}
		if (in.Flaky && !c.Flaky) || (in.Unrecorded && c.Expect != nil) {
			continue
		}
		co := CaseOut{File: filepath.Base(c.File), Name: c.Name, Args: c.Args, Flaky: c.Flaky, Unrecorded: c.Expect == nil}
		if c.Expect != nil {
			co.Exit = c.Expect.Exit
		}
		out.Cases = append(out.Cases, co)
	}
	out.Total = len(out.Cases)
	return nil, out, nil
}

type DiffIn struct {
	Dir          string   `json:"dir" jsonschema:"spec directory"`
	Impl         string   `json:"impl,omitempty" jsonschema:"implementation to test, optionally with leading arguments (e.g. busybox sed); empty replays the recorded command"`
	IgnoreStderr bool     `json:"ignore_stderr,omitempty" jsonschema:"do not compare stderr"`
	IgnoreExit   bool     `json:"ignore_exit,omitempty" jsonschema:"do not compare exit codes"`
	Tags         []string `json:"tags,omitempty" jsonschema:"only run cases with any of these tags, e.g. manual"`
	SkipTags     []string `json:"skip_tags,omitempty" jsonschema:"skip cases with these tags, e.g. meta"`
	Case         string   `json:"case,omitempty" jsonschema:"only cases whose name or file name matches this regexp, e.g. ^0051-"`
	MaxFailures  int      `json:"max_failures,omitempty" jsonschema:"failing cases to include in detail (default 10)"`
	TimeoutMS    int      `json:"timeout_ms,omitempty" jsonschema:"per-case timeout in milliseconds for this replay, replacing the spec and case timeouts (0 keeps them)"`
}

type Failure struct {
	File string   `json:"file"`
	Name string   `json:"name"`
	Args []string `json:"args"`
	Diff string   `json:"diff"`
}

type DiffOut struct {
	Pass            int            `json:"pass"`
	Fail            int            `json:"fail"`
	Skip            int            `json:"skip"`
	Errors          int            `json:"errors"`
	ByField         map[string]int `json:"by_field"`
	NormalizerFixes map[string]int `json:"normalizer_fixes,omitempty"`
	Failures        []Failure      `json:"failures"`
	Summary         string         `json:"summary"`
}

func diffTool(_ context.Context, _ *mcp.CallToolRequest, in DiffIn) (*mcp.CallToolResult, DiffOut, error) {
	s, err := spec.Load(in.Dir)
	if err != nil {
		return nil, DiffOut{}, err
	}
	if len(in.Tags) > 0 || len(in.SkipTags) > 0 {
		var keep []*spec.Case
		for _, c := range s.Cases {
			if len(in.Tags) > 0 && !hasAny(c.Tags, in.Tags) {
				continue
			}
			if hasAny(c.Tags, in.SkipTags) {
				continue
			}
			keep = append(keep, c)
		}
		s.Cases = keep
	}
	if in.Case != "" {
		if s.Cases, err = spec.SelectCases(s.Cases, in.Case); err != nil {
			return nil, DiffOut{}, err
		}
	}
	if in.TimeoutMS < 0 {
		return nil, DiffOut{}, fmt.Errorf("timeout_ms %d: must be >= 0", in.TimeoutMS)
	}
	engine.OverrideTimeout(s, in.TimeoutMS)
	rep, err := engine.Replay(s, in.Impl, diff.Options{IgnoreStderr: in.IgnoreStderr, IgnoreExit: in.IgnoreExit})
	if err != nil {
		return nil, DiffOut{}, err
	}
	max := in.MaxFailures
	if max <= 0 {
		max = 10
	}
	out := DiffOut{Pass: rep.Pass, Fail: rep.Fail, Skip: rep.Skip, Errors: rep.Error, ByField: rep.ByField, NormalizerFixes: rep.Fixes, Failures: []Failure{}}
	for _, r := range rep.Results {
		if len(out.Failures) == max {
			break
		}
		if r.Err == nil && len(r.Mismatches) == 0 {
			continue
		}
		var sb strings.Builder
		if r.Err != nil {
			fmt.Fprintf(&sb, "error: %v\n", r.Err)
		}
		for _, m := range r.Mismatches {
			fmt.Fprintf(&sb, "%s:\n%s", m.Field, m.Text)
		}
		out.Failures = append(out.Failures, Failure{File: filepath.Base(r.Case.File), Name: r.Case.Name, Args: r.Case.Args, Diff: sb.String()})
	}
	out.Summary = fmt.Sprintf("%d/%d passed, %d failed, %d skipped in %s", rep.Pass, len(rep.Results), rep.Fail, rep.Skip, rep.Elapsed.Round(time.Millisecond))
	return nil, out, nil
}

type CoverageIn struct {
	Dir      string   `json:"dir" jsonschema:"spec directory"`
	HelpArgs []string `json:"help_args,omitempty" jsonschema:"argument that prints help (default --help, then -h)"`
}

type CoverageOut struct {
	Command       string              `json:"command"`
	Cases         int                 `json:"cases"`
	Flags         int                 `json:"flags"`
	Covered       int                 `json:"covered"`
	Percent       float64             `json:"percent"`
	Missing       []string            `json:"missing"`
	MissingValues map[string][]string `json:"missing_values,omitempty"`
	Undocumented  []string            `json:"undocumented,omitempty"`
}

func coverageTool(_ context.Context, _ *mcp.CallToolRequest, in CoverageIn) (*mcp.CallToolResult, CoverageOut, error) {
	s, err := spec.Load(in.Dir)
	if err != nil {
		return nil, CoverageOut{}, err
	}
	if _, err := engine.Resolve(s.Meta.Command); err != nil {
		return nil, CoverageOut{}, err
	}
	flags := probe.ParseHelp(probe.HelpText(s.Meta.Command, in.HelpArgs))
	if len(flags) == 0 {
		return nil, CoverageOut{}, fmt.Errorf("no flags found in %s help output (try help_args)", s.Meta.Command)
	}
	var lists [][]string
	for _, c := range s.Cases {
		lists = append(lists, c.Args)
	}
	cov := probe.MeasureCoverage(flags, lists)
	out := CoverageOut{Command: s.Meta.Command, Cases: len(s.Cases), Flags: len(flags), Covered: cov.Covered(),
		Percent: 100 * float64(cov.Covered()) / float64(len(flags)), Missing: []string{}, Undocumented: cov.Unknown}
	for _, u := range cov.Flags {
		if u.Cases == 0 {
			out.Missing = append(out.Missing, u.Flag.Name())
			continue
		}
		if m := u.MissingValues(); len(m) > 0 {
			if out.MissingValues == nil {
				out.MissingValues = map[string][]string{}
			}
			out.MissingValues[u.Flag.Name()] = m
		}
	}
	return nil, out, nil
}

// runsArg validates the optional runs argument; nil means the default.
func runsArg(p *int) (int, error) {
	if p == nil {
		return engine.DefaultRuns, nil
	}
	return *p, engine.CheckRuns(*p)
}

func has(xs []string, x string) bool {
	for _, y := range xs {
		if y == x {
			return true
		}
	}
	return false
}

func hasAny(xs, want []string) bool {
	for _, w := range want {
		if has(xs, w) {
			return true
		}
	}
	return false
}

// clipFiles clips each written file the same way as stdout.
func clipFiles(m spec.FileMap) map[string]string {
	if len(m) == 0 {
		return nil
	}
	out := make(map[string]string, len(m))
	for name, text := range m {
		out[name] = clip([]byte(text))
	}
	return out
}

func clip(b []byte) string {
	const max = 8000
	if len(b) > max {
		return string(b[:max]) + fmt.Sprintf("\n… (%d more bytes)", len(b)-max)
	}
	return string(b)
}
