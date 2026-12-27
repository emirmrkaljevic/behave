package engine

import (
	"fmt"
	"os"
	"path/filepath"
	"slices"
	"strings"

	"github.com/emirmrkaljevic/behave/internal/normalize"
	"github.com/emirmrkaljevic/behave/internal/spec"
)

// CreateOptions configures metadata and recording options for Create.
type CreateOptions struct {
	TimeoutMS  int
	RecordedBy string
	Env        map[string]string
	UnsetEnv   []string
	// Normalize lists extra built-in normalizers added to the default set.
	Normalize []string
	// Replace lists spec-wide regex replacements.
	Replace []spec.Rule
	Runs    int
}

// Create writes a new spec directory with the given cases and records each
// one opts.Runs times (0 means DefaultRuns).
func Create(dir, command string, cases []*spec.Case, opts CreateOptions) (*spec.Spec, RecordStats, error) {
	if opts.Runs != 0 {
		if err := CheckRuns(opts.Runs); err != nil {
			return nil, RecordStats{}, err
		}
	}
	if opts.TimeoutMS < 0 {
		return nil, RecordStats{}, fmt.Errorf("timeout_ms %d: must be >= 0", opts.TimeoutMS)
	}
	for k := range opts.Env {
		if k == "" || strings.Contains(k, "=") {
			return nil, RecordStats{}, fmt.Errorf("env: invalid variable name %q", k)
		}
	}
	for _, k := range opts.UnsetEnv {
		if k == "" || strings.Contains(k, "=") {
			return nil, RecordStats{}, fmt.Errorf("unset_env: invalid variable name %q", k)
		}
	}
	norms := append([]string(nil), normalize.Default...)
	for _, n := range opts.Normalize {
		if !slices.Contains(norms, n) {
			norms = append(norms, n)
		}
	}
	for _, r := range opts.Replace {
		if r.Pattern == "" {
			return nil, RecordStats{}, fmt.Errorf("replace: pattern is required")
		}
	}
	if _, err := normalize.New(norms, opts.Replace); err != nil {
		return nil, RecordStats{}, err
	}
	if _, err := os.Stat(filepath.Join(dir, "behave.yaml")); err == nil {
		return nil, RecordStats{}, fmt.Errorf("%s already contains a spec; use record or another directory", dir)
	}
	var envCopy map[string]string
	if len(opts.Env) > 0 {
		envCopy = make(map[string]string, len(opts.Env))
		for k, v := range opts.Env {
			envCopy[k] = v
		}
	}
	var unsetCopy []string
	if len(opts.UnsetEnv) > 0 {
		unsetCopy = append([]string(nil), opts.UnsetEnv...)
	}
	s := &spec.Spec{Dir: dir, Meta: spec.Meta{
		Command:    command,
		TimeoutMS:  opts.TimeoutMS,
		Env:        envCopy,
		UnsetEnv:   unsetCopy,
		Normalize:  norms,
		Replace:    append([]spec.Rule(nil), opts.Replace...),
		RecordedBy: opts.RecordedBy,
	}}
	if err := s.SaveMeta(); err != nil {
		return nil, RecordStats{}, err
	}
	for _, c := range cases {
		if err := s.SaveCase(c); err != nil {
			return nil, RecordStats{}, err
		}
	}
	st, err := Record(s, RecordOptions{Runs: opts.Runs})
	return s, st, err
}
