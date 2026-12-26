package engine

import (
	"fmt"
	"os"
	"path/filepath"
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
	Runs       int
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
		Normalize:  normalize.Default,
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
