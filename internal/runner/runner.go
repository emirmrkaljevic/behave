// Package runner executes one case in an isolated temporary work directory.
package runner

import (
	"bytes"
	"context"
	"crypto/sha256"
	"encoding/base64"
	"errors"
	"fmt"
	"io/fs"
	"os"
	"os/exec"
	"path/filepath"
	"sort"
	"strconv"
	"strings"
	"syscall"
	"time"
	"unicode/utf8"

	"golang.org/x/sys/unix"

	"github.com/emirmrkaljevic/behave/internal/spec"
)

// DefaultTimeout is used when neither the case nor the spec sets one.
const DefaultTimeout = 5 * time.Second

// MaxOutput caps captured stdout/stderr per stream.
const MaxOutput = 1 << 20

// Output is a raw run result plus the work dir used (for normalization).
type Output struct {
	Result  spec.Result
	WorkDir string
	Elapsed time.Duration
}

// Run executes command with the case's args/stdin/env/files.
func Run(command string, c *spec.Case, defTimeout time.Duration) (*Output, error) {
	command, pre := SplitCommand(command)
	// The case runs in its own work dir, so a relative path like ./mytool
	// has to be pinned to the caller's directory first.
	if strings.ContainsRune(command, filepath.Separator) && !filepath.IsAbs(command) {
		if abs, err := filepath.Abs(command); err == nil {
			command = abs
		}
	}
	// Same for a script handed to an interpreter ("python3 ./tool.py").
	for i, a := range pre {
		if strings.ContainsRune(a, filepath.Separator) && !filepath.IsAbs(a) {
			if _, err := os.Stat(a); err == nil {
				if abs, err := filepath.Abs(a); err == nil {
					pre[i] = abs
				}
			}
		}
	}
	// The work dir sits inside a private parent so "ls -a" sees a ".." that
	// does not change with whatever else lives in the system temp dir.
	root, err := os.MkdirTemp("", "behave-")
	if err != nil {
		return nil, err
	}
	defer func() {
		if err := os.RemoveAll(root); err != nil {
			_ = filepath.WalkDir(root, func(p string, d fs.DirEntry, _ error) error {
				if d != nil && d.IsDir() {
					_ = os.Chmod(p, 0o700)
				}
				return nil
			})
			_ = os.RemoveAll(root)
		}
	}()
	wd := filepath.Join(root, "work")
	if err := os.Mkdir(wd, 0o755); err != nil {
		return nil, err
	}
	inputMtimes, err := writeFiles(wd, c.Files)
	if err != nil {
		return nil, err
	}
	if err := applyModes(wd, c.Modes); err != nil {
		return nil, err
	}
	for _, d := range []string{wd, root} {
		if err := os.Chtimes(d, FileTime, FileTime); err != nil {
			return nil, err
		}
	}
	if err := applyMtimes(wd, c.Mtimes, inputMtimes); err != nil {
		return nil, err
	}
	for name, v := range c.Files {
		if _, isHard := hardlinkTarget(v); isHard {
			if target, err := resolveHardlinkTarget(c.Files, name); err == nil {
				if t, ok := inputMtimes[target]; ok {
					inputMtimes[name] = t
				}
			}
		}
	}
	timeout := defTimeout
	if c.TimeoutMS > 0 {
		timeout = time.Duration(c.TimeoutMS) * time.Millisecond
	}
	if timeout <= 0 {
		timeout = DefaultTimeout
	}
	ctx, cancel := context.WithTimeout(context.Background(), timeout)
	defer cancel()

	runDir := wd
	base := baseEnv(wd)
	if c.Cwd != "" {
		clean := filepath.Clean(filepath.FromSlash(c.Cwd))
		if filepath.IsAbs(clean) || clean == ".." || strings.HasPrefix(clean, ".."+string(filepath.Separator)) {
			return nil, fmt.Errorf("cwd %q must stay inside work dir", c.Cwd)
		}
		runDir = filepath.Join(wd, clean)
		base = append(base, "PWD="+runDir)
	}
	cmd := exec.CommandContext(ctx, command, append(pre, c.Args...)...)
	cmd.Dir = runDir
	base, err = unsetEnv(base, c.UnsetEnv)
	if err != nil {
		return nil, err
	}
	cmd.Env = mergeEnv(base, c.Env)
	cmd.Stdin = bytes.NewReader(c.Stdin.Bytes())
	var so, se capBuf
	cmd.Stdout, cmd.Stderr = &so, &se
	if c.StdoutLimit > 0 {
		cmd.Stdout = &limitBuf{buf: &so, left: c.StdoutLimit}
	}
	cmd.SysProcAttr = &syscall.SysProcAttr{Setpgid: true}
	cmd.Cancel = func() error { return syscall.Kill(-cmd.Process.Pid, syscall.SIGKILL) }
	cmd.WaitDelay = time.Second

	start := time.Now()
	err = cmd.Run()
	out := &Output{WorkDir: wd, Elapsed: time.Since(start)}
	out.Result.Stdout = spec.NewBlob(so.Bytes())
	out.Result.Stderr = spec.NewBlob(se.Bytes())
	var ee *exec.ExitError
	switch {
	case ctx.Err() == context.DeadlineExceeded:
		out.Result.TimedOut = true
		out.Result.Exit = -1
	case err == nil, errors.Is(err, errStdoutLimit):
		// The command exited 0 after its output was cut, which happens when
		// it finished writing just as the limit was reached.
	case errors.As(err, &ee):
		out.Result.Exit = ee.ExitCode()
		if ws, ok := ee.Sys().(syscall.WaitStatus); ok && ws.Signaled() {
			out.Result.Exit = 128 + int(ws.Signal())
		}
	default:
		return nil, err // could not start: missing binary etc.
	}
	out.Result.Files, out.Result.Removed, out.Result.Modes, out.Result.Mtimes, out.Result.Links = changedFiles(wd, c.Files, inputMtimes, start)
	return out, nil
}

// MaxFileBytes caps how much of one written file is kept in a result.
const MaxFileBytes = 64 << 10

// changedFiles lists the regular files, symlinks, and newly created empty
// directories in wd that are new or differ from the case's input files, and
// the input files or directories that are gone. Binary content is kept as its
// size and SHA-256, symlinks as their link target, and empty directories as
// [dir], so a spec stays readable.
func changedFiles(wd string, inputs map[string]string, inputMtimes map[string]time.Time, runStart time.Time) (spec.FileMap, []string, map[string]string, map[string]string, [][]string) {
	inputDirs := map[string]bool{}
	for name := range inputs {
		cur := strings.TrimSuffix(name, "/")
		if strings.HasSuffix(name, "/") && cur != "" {
			inputDirs[cur] = true
		}
		for {
			i := strings.LastIndexByte(cur, '/')
			if i <= 0 {
				break
			}
			cur = cur[:i]
			inputDirs[cur] = true
		}
	}

	type fileID struct {
		dev uint64
		ino uint64
	}
	var files spec.FileMap
	var modes map[string]string
	var mtimes map[string]string
	byInode := map[fileID][]string{}
	recordInode := func(key string, fi fs.FileInfo) {
		if st, ok := fi.Sys().(*syscall.Stat_t); ok {
			id := fileID{uint64(st.Dev), uint64(st.Ino)}
			byInode[id] = append(byInode[id], key)
		}
	}
	recordMode := func(key string, m fs.FileMode, def string) {
		ms := formatMode(m)
		if ms != def {
			if modes == nil {
				modes = map[string]string{}
			}
			modes[key] = ms
		}
	}
	recordMtime := func(key string, mt time.Time) {
		d := mt.Sub(runStart)
		if d < 0 {
			d = -d
		}
		if d <= time.Minute {
			return
		}
		if in, ok := inputMtimes[key]; ok && mt.Equal(in) {
			return
		}
		if mtimes == nil {
			mtimes = map[string]string{}
		}
		mtimes[key] = mt.UTC().Format(time.RFC3339Nano)
	}
	seen := map[string]bool{}
	var dirs []string
	nonEmpty := map[string]bool{}
	filepath.WalkDir(wd, func(p string, d fs.DirEntry, err error) error {
		if err != nil || p == wd {
			return nil
		}
		rel, err := filepath.Rel(wd, p)
		if err != nil {
			return nil
		}
		rel = filepath.ToSlash(rel)
		if i := strings.LastIndexByte(rel, '/'); i > 0 {
			nonEmpty[rel[:i]] = true
		}
		typ := d.Type()
		if typ.IsDir() {
			if fi, err := d.Info(); err == nil {
				recordMode(rel+"/", fi.Mode(), "0755")
				recordMtime(rel+"/", fi.ModTime())
			}
			dirs = append(dirs, rel)
			return nil
		}
		if !typ.IsRegular() && typ&fs.ModeSymlink == 0 && typ&fs.ModeNamedPipe == 0 {
			return nil
		}
		seen[rel] = true
		if typ&fs.ModeSymlink != 0 {
			if fi, err := d.Info(); err == nil {
				recordMtime(rel, fi.ModTime())
				recordInode(rel, fi)
			}
			target, err := os.Readlink(p)
			if err != nil {
				return nil
			}
			if in, ok := resolveInput(inputs, rel); ok {
				if wantTarget, isLink := symlinkTarget(in); isLink && wantTarget == target {
					return nil
				}
			}
			if files == nil {
				files = spec.FileMap{}
			}
			files[rel] = fmt.Sprintf("[symlink -> %s]\n", target)
			return nil
		}
		if typ&fs.ModeNamedPipe != 0 {
			if fi, err := d.Info(); err == nil {
				recordMode(rel, fi.Mode(), "0644")
				recordMtime(rel, fi.ModTime())
				recordInode(rel, fi)
			}
			if in, ok := resolveInput(inputs, rel); ok && isFIFOInput(in) {
				return nil
			}
			if files == nil {
				files = spec.FileMap{}
			}
			files[rel] = "[fifo]\n"
			return nil
		}
		if fi, err := d.Info(); err == nil {
			recordMode(rel, fi.Mode(), "0644")
			recordMtime(rel, fi.ModTime())
			recordInode(rel, fi)
		}
		b, err := os.ReadFile(p)
		if err != nil {
			return nil
		}
		if in, ok := resolveInput(inputs, rel); ok {
			if inBytes, isB64, err := base64Input(in); isB64 {
				if err == nil && bytes.Equal(inBytes, b) {
					return nil
				}
			} else if _, isLink := symlinkTarget(in); !isLink && !isFIFOInput(in) && in == string(b) {
				return nil
			}
		}
		if files == nil {
			files = spec.FileMap{}
		}
		files[rel] = fileText(b)
		return nil
	})
	for _, d := range dirs {
		if !nonEmpty[d] && !inputDirs[d] {
			if files == nil {
				files = spec.FileMap{}
			}
			files[d+"/"] = "[dir]\n"
		}
	}
	var removed []string
	for name := range inputs {
		if strings.HasSuffix(name, "/") {
			trimmed := strings.TrimSuffix(name, "/")
			if fi, err := os.Lstat(filepath.Join(wd, filepath.FromSlash(trimmed))); err == nil && fi.IsDir() {
				continue
			}
			removed = append(removed, name)
			continue
		}
		if !seen[name] {
			if fi, err := os.Lstat(filepath.Join(wd, filepath.FromSlash(name))); err == nil && (fi.Mode().IsRegular() || fi.Mode()&os.ModeSymlink != 0 || fi.Mode()&os.ModeNamedPipe != 0) {
				continue
			}
			removed = append(removed, name)
		}
	}
	sort.Strings(removed)
	var links [][]string
	for _, group := range byInode {
		if len(group) >= 2 {
			sort.Strings(group)
			links = append(links, group)
		}
	}
	sort.Slice(links, func(i, j int) bool {
		return strings.Join(links[i], "\x00") < strings.Join(links[j], "\x00")
	})
	return files, removed, modes, mtimes, links
}

// formatMode formats permission bits plus setuid/setgid/sticky as 4-digit octal.
func formatMode(m fs.FileMode) string {
	bits := uint32(m.Perm())
	if m&fs.ModeSetuid != 0 {
		bits |= 0o4000
	}
	if m&fs.ModeSetgid != 0 {
		bits |= 0o2000
	}
	if m&fs.ModeSticky != 0 {
		bits |= 0o1000
	}
	return fmt.Sprintf("%04o", bits)
}

// base64Input reports whether an input file value uses the "[base64: ...]"
// notation (with an optional trailing newline) for binary file contents and
// decodes its standard base64 payload.
func base64Input(v string) ([]byte, bool, error) {
	s := strings.TrimSuffix(v, "\n")
	if strings.HasPrefix(s, "[base64: ") && strings.HasSuffix(s, "]") {
		payload := s[len("[base64: ") : len(s)-1]
		if strings.ContainsRune(payload, '\n') {
			return nil, true, errors.New("base64 payload must be a single line")
		}
		b, err := base64.StdEncoding.DecodeString(payload)
		if err != nil {
			return nil, true, err
		}
		return b, true, nil
	}
	return nil, false, nil
}

// isFIFOInput reports whether an input file value uses the "[fifo]" notation
// (with an optional trailing newline).
func isFIFOInput(v string) bool {
	return strings.TrimSuffix(v, "\n") == "[fifo]"
}

// symlinkTarget reports whether an input file value uses the "[symlink -> target]"
// notation (with an optional trailing newline) and returns its link target.
func symlinkTarget(v string) (string, bool) {
	s := strings.TrimSuffix(v, "\n")
	if strings.HasPrefix(s, "[symlink -> ") && strings.HasSuffix(s, "]") {
		target := s[len("[symlink -> ") : len(s)-1]
		if target != "" && !strings.ContainsRune(target, '\n') {
			return target, true
		}
	}
	return "", false
}

// hardlinkTarget reports whether an input file value uses the "[hardlink -> target]"
// notation (with an optional trailing newline) and returns its link target.
func hardlinkTarget(v string) (string, bool) {
	s := strings.TrimSuffix(v, "\n")
	if strings.HasPrefix(s, "[hardlink -> ") && strings.HasSuffix(s, "]") {
		target := s[len("[hardlink -> ") : len(s)-1]
		if target != "" && !strings.ContainsRune(target, '\n') {
			return target, true
		}
	}
	return "", false
}

// resolveInput returns the initial content spec for name, following any
// "[hardlink -> target]" entries to their underlying input definition.
func resolveInput(inputs map[string]string, name string) (string, bool) {
	cur := name
	for step := 0; step <= len(inputs); step++ {
		v, ok := inputs[cur]
		if !ok {
			return "", false
		}
		target, isHard := hardlinkTarget(v)
		if !isHard {
			return v, true
		}
		cur = filepath.ToSlash(filepath.Clean(filepath.FromSlash(target)))
	}
	return "", false
}

// resolveHardlinkTarget validates and follows "[hardlink -> target]" chains
// to the final work-dir-relative path of the target file.
func resolveHardlinkTarget(files map[string]string, name string) (string, error) {
	seen := map[string]bool{name: true}
	cur := name
	for {
		target, ok := hardlinkTarget(files[cur])
		if !ok {
			return cur, nil
		}
		clean := filepath.Clean(filepath.FromSlash(target))
		if strings.HasSuffix(target, "/") || clean == "." || filepath.IsAbs(clean) || clean == ".." || strings.HasPrefix(clean, ".."+string(filepath.Separator)) {
			return "", fmt.Errorf("hardlink target %q for %q must stay inside work dir", target, name)
		}
		next := filepath.ToSlash(clean)
		if seen[next] {
			return "", fmt.Errorf("hardlink cycle involving %q", name)
		}
		seen[next] = true
		cur = next
	}
}

func fileText(b []byte) string {
	if utf8.Valid(b) && !bytes.ContainsRune(b, 0) {
		if len(b) > MaxFileBytes {
			return string(b[:MaxFileBytes]) + fmt.Sprintf("\n[truncated, %d bytes in total]\n", len(b))
		}
		return string(b)
	}
	return fmt.Sprintf("[binary, %d bytes, sha256 %x]\n", len(b), sha256.Sum256(b))
}

// SplitCommand splits a command like "busybox sed" or "python3 tool.py" into
// the program and the arguments that go before each case's own arguments.
// A command that names an existing program, even one with spaces in its
// path, is returned unchanged. There is no shell quoting: words are split
// on white space.
func SplitCommand(command string) (string, []string) {
	f := strings.Fields(command)
	if len(f) < 2 {
		return command, nil
	}
	if _, err := exec.LookPath(command); err == nil {
		return command, nil
	}
	return f[0], f[1:]
}

// baseEnv is a small, deterministic environment.
// FileTime is the mtime of the first input file (in name order); each next
// file is one hour newer and directories get FileTime. Fixed times keep
// ls -l, ls -t, du --time and find -newer output identical between runs
// (including the work dir itself and its parent).
var FileTime = time.Date(2024, 3, 1, 12, 0, 0, 0, time.UTC)

// writeFiles creates files in reverse name order and touches each directory
// as soon as its last entry is written. ctime and birth time cannot be set,
// so this makes "newest first" equal name order: ls -c and ls --time=birth
// then print the same listing whether or not the files share a clock tick.
func writeFiles(wd string, files map[string]string) (map[string]time.Time, error) {
	names := make([]string, 0, len(files))
	for name := range files {
		names = append(names, name)
	}
	sort.Strings(names)
	parents := func(name string) []string {
		var ds []string
		trimmed := strings.TrimSuffix(name, "/")
		p := filepath.Join(wd, filepath.FromSlash(trimmed))
		start := filepath.Dir(p)
		if strings.HasSuffix(name, "/") {
			start = p
		}
		for d := start; d != wd && strings.HasPrefix(d, wd+string(filepath.Separator)); d = filepath.Dir(d) {
			ds = append(ds, d)
		}
		return ds
	}
	mtimes := map[string]time.Time{}
	pending := map[string]bool{}
	var hardlinks []string
	for i := len(names) - 1; i >= 0; i-- {
		name := names[i]
		if _, isHard := hardlinkTarget(files[name]); isHard && !strings.HasSuffix(name, "/") {
			hardlinks = append(hardlinks, name)
			continue
		}
		if strings.HasSuffix(name, "/") {
			p := filepath.Join(wd, filepath.FromSlash(strings.TrimSuffix(name, "/")))
			if err := os.MkdirAll(p, 0o755); err != nil {
				return nil, err
			}
		} else if target, ok := symlinkTarget(files[name]); ok {
			p := filepath.Join(wd, filepath.FromSlash(name))
			if err := os.MkdirAll(filepath.Dir(p), 0o755); err != nil {
				return nil, err
			}
			if err := os.Symlink(target, p); err != nil {
				return nil, err
			}
		} else if data, isB64, err := base64Input(files[name]); isB64 {
			if err != nil {
				return nil, fmt.Errorf("base64 input %q: %w", name, err)
			}
			p := filepath.Join(wd, filepath.FromSlash(name))
			if err := os.MkdirAll(filepath.Dir(p), 0o755); err != nil {
				return nil, err
			}
			if err := os.WriteFile(p, data, 0o644); err != nil {
				return nil, err
			}
			t := FileTime.Add(time.Duration(i) * time.Hour)
			if err := os.Chtimes(p, t, t); err != nil {
				return nil, err
			}
			mtimes[name] = t
		} else if isFIFOInput(files[name]) {
			p := filepath.Join(wd, filepath.FromSlash(name))
			if err := os.MkdirAll(filepath.Dir(p), 0o755); err != nil {
				return nil, err
			}
			if err := syscall.Mkfifo(p, 0o644); err != nil {
				return nil, err
			}
			t := FileTime.Add(time.Duration(i) * time.Hour)
			if err := os.Chtimes(p, t, t); err != nil {
				return nil, err
			}
			mtimes[name] = t
		} else {
			p := filepath.Join(wd, filepath.FromSlash(name))
			if err := os.MkdirAll(filepath.Dir(p), 0o755); err != nil {
				return nil, err
			}
			if err := os.WriteFile(p, []byte(files[name]), 0o644); err != nil {
				return nil, err
			}
			t := FileTime.Add(time.Duration(i) * time.Hour)
			if err := os.Chtimes(p, t, t); err != nil {
				return nil, err
			}
			mtimes[name] = t
		}
		for _, d := range parents(name) {
			pending[d] = true
		}
		next := map[string]bool{}
		if i > 0 {
			for _, d := range parents(names[i-1]) {
				next[d] = true
			}
		}
		for d := range pending {
			if !next[d] {
				if err := os.Chtimes(d, FileTime, FileTime); err != nil {
					return nil, err
				}
				if rel, err := filepath.Rel(wd, d); err == nil {
					mtimes[filepath.ToSlash(rel)+"/"] = FileTime
				}
				delete(pending, d)
			}
		}
	}
	for i := len(hardlinks) - 1; i >= 0; i-- {
		name := hardlinks[i]
		target, err := resolveHardlinkTarget(files, name)
		if err != nil {
			return nil, err
		}
		p := filepath.Join(wd, filepath.FromSlash(name))
		if err := os.MkdirAll(filepath.Dir(p), 0o755); err != nil {
			return nil, err
		}
		if err := os.Link(filepath.Join(wd, filepath.FromSlash(target)), p); err != nil {
			return nil, fmt.Errorf("hardlink %q -> %q: %w", name, target, err)
		}
		if t, ok := mtimes[target]; ok {
			mtimes[name] = t
		}
		for _, d := range parents(name) {
			if err := os.Chtimes(d, FileTime, FileTime); err != nil {
				return nil, err
			}
			if rel, err := filepath.Rel(wd, d); err == nil {
				mtimes[filepath.ToSlash(rel)+"/"] = FileTime
			}
		}
	}
	return mtimes, nil
}

// applyModes sets initial octal permission bits on input files or directories.
// Deepest paths are updated first so making a parent directory read-only does
// not block chmod on entries inside it.
func applyModes(wd string, modes map[string]string) error {
	if len(modes) == 0 {
		return nil
	}
	names := make([]string, 0, len(modes))
	for name := range modes {
		names = append(names, name)
	}
	sort.Slice(names, func(i, j int) bool {
		di := strings.Count(strings.TrimSuffix(names[i], "/"), "/")
		dj := strings.Count(strings.TrimSuffix(names[j], "/"), "/")
		if di != dj {
			return di > dj
		}
		return names[i] < names[j]
	})
	for _, name := range names {
		trimmed := strings.TrimSuffix(name, "/")
		clean := filepath.Clean(filepath.FromSlash(trimmed))
		if trimmed == "" || clean == "." || filepath.IsAbs(clean) || clean == ".." || strings.HasPrefix(clean, ".."+string(filepath.Separator)) {
			return fmt.Errorf("mode path %q must stay inside work dir", name)
		}
		m, err := parseMode(modes[name])
		if err != nil {
			return fmt.Errorf("mode %q for %q: %w", modes[name], name, err)
		}
		if err := os.Chmod(filepath.Join(wd, clean), m); err != nil {
			return err
		}
	}
	return nil
}

func parseMode(s string) (fs.FileMode, error) {
	if s == "" {
		return 0, errors.New("empty mode")
	}
	v, err := strconv.ParseUint(s, 8, 32)
	if err != nil || v > 0o7777 {
		return 0, errors.New("want octal mode 0000..7777")
	}
	m := fs.FileMode(v & 0o777)
	if v&0o4000 != 0 {
		m |= fs.ModeSetuid
	}
	if v&0o2000 != 0 {
		m |= fs.ModeSetgid
	}
	if v&0o1000 != 0 {
		m |= fs.ModeSticky
	}
	return m, nil
}

// applyMtimes sets initial modification times (RFC3339) on input files or
// directories and records them as the seeded times, so an unchanged input is
// not reported under expect.mtimes. Symlinks get their own time, not the
// target's.
func applyMtimes(wd string, mtimes map[string]string, seeded map[string]time.Time) error {
	if len(mtimes) == 0 {
		return nil
	}
	names := make([]string, 0, len(mtimes))
	for name := range mtimes {
		names = append(names, name)
	}
	sort.Strings(names)
	for _, name := range names {
		trimmed := strings.TrimSuffix(name, "/")
		clean := filepath.Clean(filepath.FromSlash(trimmed))
		if trimmed == "" || clean == "." || filepath.IsAbs(clean) || clean == ".." || strings.HasPrefix(clean, ".."+string(filepath.Separator)) {
			return fmt.Errorf("mtime path %q must stay inside work dir", name)
		}
		t, err := time.Parse(time.RFC3339Nano, mtimes[name])
		if err != nil {
			return fmt.Errorf("mtime %q for %q: want an RFC3339 time", mtimes[name], name)
		}
		p := filepath.Join(wd, clean)
		fi, err := os.Lstat(p)
		if err != nil {
			return fmt.Errorf("mtime for %q: %w", name, err)
		}
		if err := lutimes(p, t); err != nil {
			return err
		}
		key := filepath.ToSlash(clean)
		if fi.IsDir() {
			key += "/"
		}
		seeded[key] = t
	}
	return nil
}

// lutimes sets the access and modification times of p itself, without
// following a symlink.
func lutimes(p string, t time.Time) error {
	ts := []unix.Timespec{unix.NsecToTimespec(t.UnixNano()), unix.NsecToTimespec(t.UnixNano())}
	return unix.UtimesNanoAt(unix.AT_FDCWD, p, ts, unix.AT_SYMLINK_NOFOLLOW)
}

func baseEnv(wd string) []string {
	env := []string{"HOME=" + wd, "TMPDIR=" + wd, "LANG=C.UTF-8", "LC_ALL=C.UTF-8", "TZ=UTC",
		"NO_COLOR=1", "TERM=dumb", "COLUMNS=80"}
	if p := os.Getenv("PATH"); p != "" {
		env = append(env, "PATH="+p)
	}
	return env
}

// unsetEnv drops the named variables from the base environment. It runs before
// mergeEnv, so a name that is also listed in the case env keeps that value.
func unsetEnv(base, names []string) ([]string, error) {
	drop := make(map[string]bool, len(names))
	for _, n := range names {
		if n == "" || strings.Contains(n, "=") {
			return nil, fmt.Errorf("unset_env: invalid variable name %q", n)
		}
		drop[n] = true
	}
	env := make([]string, 0, len(base))
	for _, kv := range base {
		if k, _, _ := strings.Cut(kv, "="); !drop[k] {
			env = append(env, kv)
		}
	}
	return env, nil
}

// mergeEnv applies case env overrides on top of base in sorted key order so
// tools that iterate environ (such as printenv and env) see deterministic order.
func mergeEnv(base []string, extra map[string]string) []string {
	env := append([]string(nil), base...)
	if len(extra) == 0 {
		return env
	}
	index := make(map[string]int, len(env))
	for i, kv := range env {
		if k, _, ok := strings.Cut(kv, "="); ok {
			index[k] = i
		}
	}
	keys := make([]string, 0, len(extra))
	for k := range extra {
		keys = append(keys, k)
	}
	sort.Strings(keys)
	for _, k := range keys {
		kv := k + "=" + extra[k]
		if i, ok := index[k]; ok {
			env[i] = kv
		} else {
			env = append(env, kv)
		}
	}
	return env
}

type capBuf struct{ bytes.Buffer }

func (c *capBuf) Write(p []byte) (int, error) {
	if room := MaxOutput - c.Len(); room > 0 {
		if len(p) > room {
			c.Buffer.Write(p[:room])
		} else {
			c.Buffer.Write(p)
		}
	}
	return len(p), nil
}

var errStdoutLimit = errors.New("stdout limit reached")

// limitBuf keeps the first left bytes of stdout and then fails the write, so
// exec closes the read end of the pipe and the command's next write gets
// EPIPE or SIGPIPE.
type limitBuf struct {
	buf  *capBuf
	left int
}

func (l *limitBuf) Write(p []byte) (int, error) {
	if len(p) < l.left {
		l.left -= len(p)
		return l.buf.Write(p)
	}
	n := l.left
	l.left = 0
	_, _ = l.buf.Write(p[:n])
	return n, errStdoutLimit
}
