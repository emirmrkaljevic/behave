// Package spec defines the on-disk format of a behave spec: a directory with
// a behave.yaml (metadata) and a cases/ directory holding one YAML file per case.
package spec

import (
	"bytes"
	"encoding/base64"
	"errors"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"sort"
	"strings"
	"unicode/utf8"

	"gopkg.in/yaml.v3"
)

// Meta is stored in <dir>/behave.yaml.
type Meta struct {
	Command    string            `yaml:"command"`              // program recorded from (name or path)
	TimeoutMS  int               `yaml:"timeout_ms,omitempty"` // default per-case timeout
	Env        map[string]string `yaml:"env,omitempty"`        // default env vars for every case
	UnsetEnv   []string          `yaml:"unset_env,omitempty"`  // default env vars removed for every case
	Normalize  []string          `yaml:"normalize,omitempty"`  // built-in normalizers to apply
	Replace    []Rule            `yaml:"replace,omitempty"`    // extra regex replacements
	RecordedBy string            `yaml:"recorded_by,omitempty"`
	// RecordedFrom is the first line of `<command> --version` at record time,
	// e.g. "tail (GNU coreutils) 9.7", so a reader knows which release the
	// expectations describe.
	RecordedFrom string `yaml:"recorded_from,omitempty"`
}

// Rule is a user-defined regex replacement applied to stdout/stderr.
type Rule struct {
	Pattern string `yaml:"pattern"`
	With    string `yaml:"with"`
}

// Case is a single black-box observation of the command.
type Case struct {
	Name      string            `yaml:"name"`
	Args      []string          `yaml:"args"`
	Stdin     *Blob             `yaml:"stdin,omitempty"`
	Env       map[string]string `yaml:"env,omitempty"`
	UnsetEnv  []string          `yaml:"unset_env,omitempty"` // default variables to remove from the environment
	Files     FileMap           `yaml:"files,omitempty"`     // input files created in the work dir
	Modes     map[string]string `yaml:"modes,omitempty"`     // initial octal modes for input files/dirs
	Mtimes    map[string]string `yaml:"mtimes,omitempty"`    // initial modification times (RFC3339) for input files/dirs
	Cwd       string            `yaml:"cwd,omitempty"`       // relative subdirectory inside the work dir to run in
	Normalize []string          `yaml:"normalize,omitempty"` // extra built-in normalizers for this case
	Replace   []Rule            `yaml:"replace,omitempty"`   // extra regex replacements for this case
	TimeoutMS int               `yaml:"timeout_ms,omitempty"`
	// StdoutLimit stops reading stdout after this many bytes and closes the
	// pipe, as "| head -c N" would, so a command that never stops writing
	// (yes, seq with no end) ends on SIGPIPE instead of the timeout.
	StdoutLimit int      `yaml:"stdout_limit,omitempty"`
	Tags        []string `yaml:"tags,omitempty"`
	Flaky       bool     `yaml:"flaky,omitempty"` // non-deterministic; skipped by diff
	Expect      *Result  `yaml:"expect,omitempty"`

	File string `yaml:"-"` // path on disk
}

// Result is the observed behavior of one run.
type Result struct {
	Exit     int   `yaml:"exit"`
	TimedOut bool  `yaml:"timed_out,omitempty"`
	Stdout   *Blob `yaml:"stdout"`
	Stderr   *Blob `yaml:"stderr"`
	// Files the command created or changed in the work dir, and the input
	// files it removed. They are compared only when the expectation lists
	// any, so specs recorded before file tracking replay unchanged.
	Files   FileMap  `yaml:"files,omitempty"`
	Removed []string `yaml:"removed,omitempty"`
	// Modes records non-default permission bits (4-digit octal, e.g. "0755")
	// for regular files and FIFOs (default 0644) and directories (default 0755).
	// Compared only when the expectation lists any.
	Modes map[string]string `yaml:"modes,omitempty"`
	// Mtimes records explicit non-current modification times (UTC RFC3339Nano)
	// set on files, symlinks, FIFOs, or directories that differ from their
	// initial seeded time. Compared only when the expectation lists any.
	Mtimes map[string]string `yaml:"mtimes,omitempty"`
	// Links records hard-link groups: each group lists two or more work-dir
	// paths sharing the same inode, sorted by path. Compared only when the
	// expectation lists any.
	Links [][]string `yaml:"links,omitempty"`
}

// Blob is text stored readably in YAML, or base64 when it is not valid UTF-8.
type Blob struct{ Data []byte }

func NewBlob(b []byte) *Blob { return &Blob{Data: b} }

func (b *Blob) Bytes() []byte {
	if b == nil {
		return nil
	}
	return b.Data
}

func (b *Blob) MarshalYAML() (any, error) {
	if b == nil {
		return "", nil
	}
	if utf8.Valid(b.Data) && !strings.ContainsRune(string(b.Data), 0) {
		n := &yaml.Node{Kind: yaml.ScalarNode, Value: string(b.Data)}
		if literalSafe(n.Value) {
			n.Style = yaml.LiteralStyle
		} else {
			n.Style = yaml.DoubleQuotedStyle
		}
		return n, nil
	}
	return map[string]string{"base64": base64.StdEncoding.EncodeToString(b.Data)}, nil
}

// FileMap holds input files by name. It is written with the same quoting rules as
// Blob, so contents with tabs, leading spaces or CR stay valid YAML.
type FileMap map[string]string

func (m FileMap) MarshalYAML() (any, error) {
	n := &yaml.Node{Kind: yaml.MappingNode}
	names := make([]string, 0, len(m))
	for k := range m {
		names = append(names, k)
	}
	sort.Strings(names)
	for _, k := range names {
		v := &yaml.Node{Kind: yaml.ScalarNode, Tag: "!!str", Value: m[k]}
		switch {
		case literalSafe(m[k]):
			v.Style = yaml.LiteralStyle
		case strings.ContainsAny(m[k], "\n\r\t"):
			v.Style = yaml.DoubleQuotedStyle
		}
		n.Content = append(n.Content, &yaml.Node{Kind: yaml.ScalarNode, Value: k}, v)
	}
	return n, nil
}

func (b *Blob) UnmarshalYAML(n *yaml.Node) error {
	if n.Kind == yaml.MappingNode {
		var m map[string]string
		if err := n.Decode(&m); err != nil {
			return err
		}
		encoded, ok := m["base64"]
		if !ok || len(m) != 1 {
			return fmt.Errorf("line %d: binary data must be a mapping with only the key base64", n.Line)
		}
		d, err := base64.StdEncoding.DecodeString(encoded)
		b.Data = d
		return err
	}
	b.Data = []byte(n.Value)
	return nil
}

// Spec is a loaded spec directory.
type Spec struct {
	Dir   string
	Meta  Meta
	Cases []*Case
}

func Load(dir string) (*Spec, error) {
	s := &Spec{Dir: dir}
	raw, err := os.ReadFile(filepath.Join(dir, "behave.yaml"))
	if err != nil {
		return nil, fmt.Errorf("not a behave spec (%w)", err)
	}
	if err := readYAML(raw, &s.Meta); err != nil {
		return nil, fmt.Errorf("behave.yaml: %w", err)
	}
	// Read the directory directly: the spec path is literal, and may contain
	// glob characters such as [ or *.
	caseDir := filepath.Join(dir, "cases")
	entries, err := os.ReadDir(caseDir)
	if err != nil && !errors.Is(err, os.ErrNotExist) {
		return nil, err
	}
	var files []string
	for _, e := range entries {
		if strings.HasSuffix(e.Name(), ".yaml") {
			files = append(files, filepath.Join(caseDir, e.Name()))
		}
	}
	for _, f := range files {
		raw, err := os.ReadFile(f)
		if err != nil {
			return nil, err
		}
		c := &Case{}
		if err := readYAML(raw, c); err != nil {
			return nil, fmt.Errorf("%s: %w", f, err)
		}
		c.File = f
		s.Cases = append(s.Cases, c)
	}
	return s, nil
}

// readYAML rejects unknown fields so a misspelled option does not get ignored,
// and then dropped when the spec is recorded and written back.
func readYAML(raw []byte, v any) error {
	d := yaml.NewDecoder(bytes.NewReader(raw))
	d.KnownFields(true)
	if err := d.Decode(v); err != nil && !errors.Is(err, io.EOF) {
		return err
	}
	return nil
}

func (s *Spec) SaveMeta() error {
	if err := os.MkdirAll(filepath.Join(s.Dir, "cases"), 0o755); err != nil {
		return err
	}
	return writeYAML(filepath.Join(s.Dir, "behave.yaml"), &s.Meta)
}

// SaveCase writes c to its file, assigning a file name if it has none.
func (s *Spec) SaveCase(c *Case) error {
	if err := os.MkdirAll(filepath.Join(s.Dir, "cases"), 0o755); err != nil {
		return err
	}
	if c.File == "" {
		c.File = filepath.Join(s.Dir, "cases", fmt.Sprintf("%04d-%s.yaml", s.nextNumber(), Slug(c.Name)))
		s.Cases = append(s.Cases, c)
	}
	return writeYAML(c.File, c)
}

// nextNumber returns one past the highest case number in use. Counting the
// cases instead would reuse a number once a case in the middle is removed.
func (s *Spec) nextNumber() int {
	n := 0
	for _, c := range s.Cases {
		base := filepath.Base(c.File)
		v, i := 0, 0
		for ; i < len(base) && base[i] >= '0' && base[i] <= '9'; i++ {
			v = v*10 + int(base[i]-'0')
		}
		if i > 0 && v > n {
			n = v
		}
	}
	return max(n, len(s.Cases)) + 1
}

func writeYAML(path string, v any) error {
	f, err := os.Create(path)
	if err != nil {
		return err
	}
	enc := yaml.NewEncoder(f)
	enc.SetIndent(2)
	if err := enc.Encode(v); err != nil {
		f.Close()
		return err
	}
	return f.Close()
}

// Slug makes a short file-name-safe string.
func Slug(s string) string {
	var b strings.Builder
	dash := false
	for _, r := range strings.ToLower(s) {
		if (r >= 'a' && r <= 'z') || (r >= '0' && r <= '9') {
			b.WriteRune(r)
			dash = false
		} else if !dash && b.Len() > 0 {
			b.WriteByte('-')
			dash = true
		}
		if b.Len() >= 40 {
			break
		}
	}
	return strings.Trim(b.String(), "-")
}

// literalSafe reports whether s survives a YAML literal block (|) round trip.
// Leading newlines/spaces and trailing spaces/blank lines are not preserved
// reliably, so such values are written double-quoted instead.
func literalSafe(s string) bool {
	if !strings.Contains(s, "\n") || strings.TrimSpace(s) == "" {
		return false
	}
	if strings.HasPrefix(s, "\n") || strings.HasPrefix(s, " ") || strings.HasPrefix(s, "\t") ||
		strings.ContainsAny(s, "\r\t") || strings.Contains(s, " \n") || strings.HasSuffix(s, " ") {
		return false
	}
	return true
}
