package engine

import (
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"sync"
	"testing"

	"github.com/emirmrkaljevic/behave/internal/diff"
	"github.com/emirmrkaljevic/behave/internal/normalize"
	"github.com/emirmrkaljevic/behave/internal/spec"
)

// script writes an executable shell script and returns its path.
func script(t *testing.T, dir, name, body string) string {
	p := filepath.Join(dir, name)
	if err := os.WriteFile(p, []byte("#!/bin/sh\n"+body), 0o755); err != nil {
		t.Fatal(err)
	}
	return p
}

func TestRecordAndDiff(t *testing.T) {
	dir := t.TempDir()
	orig := script(t, dir, "upper", `if [ "$1" = "--bad" ]; then echo "$0: bad flag" >&2; exit 2; fi; tr a-z A-Z; date +%s%N`+"\n")
	clone := script(t, dir, "upper2", `if [ "$1" = "--bad" ]; then echo "$0: bad flag" >&2; exit 1; fi; tr a-z A-Z; date +%s%N`+"\n")
	_ = clone
	stable := script(t, dir, "stable", `if [ "$1" = "--bad" ]; then echo "$0: bad flag" >&2; exit 2; fi; tr a-z A-Z`+"\n")
	clone2 := script(t, dir, "stable2", `if [ "$1" = "--bad" ]; then echo "$0: bad flag" >&2; exit 1; fi; tr a-z A-Z`+"\n")

	s := &spec.Spec{Dir: filepath.Join(dir, "spec"), Meta: spec.Meta{Command: stable, Normalize: normalize.Default}}
	if err := s.SaveMeta(); err != nil {
		t.Fatal(err)
	}
	for _, c := range []*spec.Case{
		{Name: "upper", Args: []string{}, Stdin: spec.NewBlob([]byte("abc\n"))},
		{Name: "bad", Args: []string{"--bad"}},
	} {
		s.SaveCase(c)
	}
	if st, err := Record(s, RecordOptions{}); err != nil || st.Recorded != 2 || st.Flaky != 0 {
		t.Fatalf("%+v %v", st, err)
	}
	s, _ = spec.Load(s.Dir)
	if got := string(s.Cases[1].Expect.Stderr.Bytes()); got != "$CMD: bad flag\n" {
		t.Fatalf("stderr not normalized: %q", got)
	}
	rep, err := Replay(s, "", diff.Options{})
	if err != nil || rep.Pass != 2 {
		t.Fatalf("self replay: %+v %v", rep, err)
	}
	rep, _ = Replay(s, clone2, diff.Options{})
	if rep.Pass != 1 || rep.Fail != 1 || rep.ByField["exit"] != 1 || rep.ByField["stderr"] != 0 {
		t.Fatalf("clone replay: %+v", rep)
	}

	// a non-deterministic command is marked flaky and skipped
	s2 := &spec.Spec{Dir: filepath.Join(dir, "spec2"), Meta: spec.Meta{Command: orig, Normalize: normalize.Default}}
	s2.SaveMeta()
	s2.SaveCase(&spec.Case{Name: "time", Args: []string{}})
	if st, _ := Record(s2, RecordOptions{}); st.Flaky != 1 {
		t.Fatalf("flaky not detected: %+v", st)
	}
	if rep, _ := Replay(s2, "", diff.Options{}); rep.Skip != 1 {
		t.Fatalf("%+v", rep)
	}
}

func TestRecordStoresVersionLine(t *testing.T) {
	dir := t.TempDir()
	v1 := script(t, dir, "tool", `if [ "$1" = "--version" ]; then printf '\ntool (demo) 1.2\nmore text\n'; exit 0; fi; cat`+"\n")
	v2 := script(t, dir, "tool2", `if [ "$1" = "--version" ]; then echo "tool (rewrite) 0.1"; exit 0; fi; cat`+"\n")
	none := script(t, dir, "plain", `[ "$1" = "--version" ] && exit 1; cat`+"\n")

	if got := VersionLine(v1); got != "tool (demo) 1.2" {
		t.Fatalf("VersionLine = %q", got)
	}
	argv0 := script(t, dir, "argv0", `if [ "$1" = "--version" ]; then echo "$0 (demo) 2.0"; exit 0; fi; cat`+"\n")
	if got := VersionLine(argv0); got != "argv0 (demo) 2.0" {
		t.Fatalf("argv[0] path should be cut to the name, got %q", got)
	}
	if got := VersionLine(none); got != "" {
		t.Fatalf("no --version should give empty, got %q", got)
	}

	s := &spec.Spec{Dir: filepath.Join(dir, "spec"), Meta: spec.Meta{Command: v1}}
	if err := s.SaveMeta(); err != nil {
		t.Fatal(err)
	}
	s.SaveCase(&spec.Case{Name: "echo", Args: []string{}, Stdin: spec.NewBlob([]byte("x\n"))})
	if _, err := Record(s, RecordOptions{}); err != nil {
		t.Fatal(err)
	}
	s, _ = spec.Load(s.Dir)
	if s.Meta.RecordedFrom != "tool (demo) 1.2" {
		t.Fatalf("recorded_from = %q", s.Meta.RecordedFrom)
	}
	rep, err := Replay(s, v2, diff.Options{})
	if err != nil || rep.RecordedFrom != "tool (demo) 1.2" || rep.Version != "tool (rewrite) 0.1" || rep.Pass != 1 {
		t.Fatalf("%+v %v", rep, err)
	}
}

// A command that changes its output only on the 4th run looks stable with
// the default 3 runs and is caught with more.
func TestRecordRunsCatchesRareFlakes(t *testing.T) {
	dir := t.TempDir()
	counter := filepath.Join(dir, "n")
	cmd := script(t, dir, "rare", "n=$(cat "+counter+" 2>/dev/null || echo 0); n=$((n+1)); echo $n >"+counter+"; if [ $n -eq 4 ]; then echo other; else echo same; fi\n")
	for _, tc := range []struct{ runs, flaky int }{{0, 0}, {3, 0}, {5, 1}, {1, 0}} {
		os.Remove(counter)
		s := &spec.Spec{Dir: filepath.Join(dir, fmt.Sprint("spec", tc.runs)), Meta: spec.Meta{Command: cmd, Normalize: normalize.Default}}
		s.SaveMeta()
		s.SaveCase(&spec.Case{Name: "rare", Args: []string{}})
		st, err := Record(s, RecordOptions{Runs: tc.runs})
		if err != nil || st.Flaky != tc.flaky {
			t.Fatalf("runs %d: %+v %v", tc.runs, st, err)
		}
	}
}

func TestRecordRejectsBadRuns(t *testing.T) {
	dir := t.TempDir()
	s := &spec.Spec{Dir: filepath.Join(dir, "spec"), Meta: spec.Meta{Command: "cat", Normalize: normalize.Default}}
	s.SaveMeta()
	s.SaveCase(&spec.Case{Name: "c", Args: []string{}})
	for _, n := range []int{-1, MaxRuns + 1} {
		if _, err := Record(s, RecordOptions{Runs: n}); err == nil {
			t.Fatalf("runs %d accepted", n)
		}
	}
	if _, _, err := Create(filepath.Join(dir, "new"), "cat", nil, CreateOptions{TimeoutMS: 1000, RecordedBy: "test", Runs: -2}); err == nil {
		t.Fatal("Create accepted runs -2")
	}
}

// Two records with different run counts in parallel each keep their own
// count, which a shared setting could not guarantee.
func TestRecordRunsPerCall(t *testing.T) {
	dir := t.TempDir()
	var wg sync.WaitGroup
	for _, tc := range []struct{ runs, flaky int }{{1, 0}, {6, 1}, {2, 0}, {8, 1}} {
		wg.Add(1)
		go func() {
			defer wg.Done()
			sub := filepath.Join(dir, fmt.Sprint("r", tc.runs))
			os.MkdirAll(sub, 0o755)
			counter := filepath.Join(sub, "n")
			cmd := script(t, sub, "rare", "n=$(cat "+counter+" 2>/dev/null || echo 0); n=$((n+1)); echo $n >"+counter+"; if [ $n -eq 4 ]; then echo other; else echo same; fi\n")
			s := &spec.Spec{Dir: filepath.Join(sub, "spec"), Meta: spec.Meta{Command: cmd, Normalize: normalize.Default}}
			s.SaveMeta()
			s.SaveCase(&spec.Case{Name: "rare", Args: []string{}})
			st, err := Record(s, RecordOptions{Runs: tc.runs})
			if err != nil || st.Flaky != tc.flaky {
				t.Errorf("runs %d: %+v %v", tc.runs, st, err)
			}
		}()
	}
	wg.Wait()
}

// When runs differ only in something a built-in normalizer handles, Record
// says which one would make the case stable.
func TestRecordSuggestsNormalizerForFlaky(t *testing.T) {
	dir := t.TempDir()
	counter := filepath.Join(dir, "n")
	for _, tc := range []struct {
		name, body string
		fixes      map[string]int
	}{
		{"pwd", "pwd\n", map[string]int{"workdir": 1}},
		{"took", "n=$(cat " + counter + " 2>/dev/null || echo 0); n=$((n+1)); echo $n >" + counter + "; echo took $((n))ms\n", map[string]int{"duration": 1}},
		{"nanos", "date +%s%N\n", nil},
	} {
		cmd := script(t, dir, tc.name, tc.body)
		s := &spec.Spec{Dir: filepath.Join(dir, "spec-"+tc.name), Meta: spec.Meta{Command: cmd, Normalize: []string{"ansi"}}}
		s.SaveMeta()
		s.SaveCase(&spec.Case{Name: tc.name, Args: []string{}})
		st, err := Record(s, RecordOptions{})
		if err != nil || st.Flaky != 1 || fmt.Sprint(st.Fixes) != fmt.Sprint(tc.fixes) {
			t.Fatalf("%s: %+v %v", tc.name, st, err)
		}
	}
}

// A rewrite that only pads lines with trailing spaces fails, and the report
// names trailspace as the normalizer that would hide the difference.
func TestReplayNamesNormalizerFixes(t *testing.T) {
	dir := t.TempDir()
	orig := script(t, dir, "orig", "echo a; echo b\n")
	padded := script(t, dir, "padded", "echo 'a  '; echo b\n")
	s := &spec.Spec{Dir: filepath.Join(dir, "spec"), Meta: spec.Meta{Command: orig, Normalize: normalize.Default}}
	if err := s.SaveMeta(); err != nil {
		t.Fatal(err)
	}
	s.SaveCase(&spec.Case{Name: "run", Args: []string{}})
	if _, err := Record(s, RecordOptions{}); err != nil {
		t.Fatal(err)
	}
	s, _ = spec.Load(s.Dir)
	rep, err := Replay(s, padded, diff.Options{})
	if err != nil || rep.Fail != 1 || rep.Fixes["trailspace"] != 1 || rep.Fixes["sortlines"] != 0 {
		t.Fatalf("%+v %v", rep, err)
	}
	if rep, _ := Replay(s, "", diff.Options{}); rep.Fixes != nil {
		t.Fatalf("passing replay has fixes: %v", rep.Fixes)
	}
}

func TestPerCaseNormalizeAndReplace(t *testing.T) {
	dir := t.TempDir()
	counter := filepath.Join(dir, "seq")
	orig := script(t, dir, "orig", "case \"$1\" in\nordered|unordered) printf \"b\\na\\n\" ;;\ndynamic) n=$(cat "+counter+" 2>/dev/null || echo 0); n=$((n+1)); echo $n >"+counter+"; echo \"id=$n ok\" ;;\nesac\n")
	alt := script(t, dir, "alt", "case \"$1\" in\nordered|unordered) printf \"a\\nb\\n\" ;;\ndynamic) echo \"id=999 ok\" ;;\nesac\n")
	s := &spec.Spec{Dir: filepath.Join(dir, "spec"), Meta: spec.Meta{Command: orig, Normalize: normalize.Default}}
	if err := s.SaveMeta(); err != nil {
		t.Fatal(err)
	}
	s.SaveCase(&spec.Case{Name: "ordered", Args: []string{"ordered"}})
	s.SaveCase(&spec.Case{Name: "unordered", Args: []string{"unordered"}, Normalize: []string{"sortlines"}})
	s.SaveCase(&spec.Case{Name: "dynamic", Args: []string{"dynamic"}, Replace: []spec.Rule{{Pattern: "id=[0-9]+", With: "id=$$ID"}}})

	s, err := spec.Load(s.Dir)
	if err != nil {
		t.Fatal(err)
	}
	st, err := Record(s, RecordOptions{})
	if err != nil {
		t.Fatal(err)
	}
	if st.Recorded != 3 || st.Flaky != 0 {
		t.Fatalf("record stats: %+v", st)
	}
	s, err = spec.Load(s.Dir)
	if err != nil {
		t.Fatal(err)
	}
	rep, err := Replay(s, alt, diff.Options{})
	if err != nil {
		t.Fatal(err)
	}
	if rep.Pass != 2 || rep.Fail != 1 {
		t.Fatalf("replay pass=%d fail=%d (want 2, 1)", rep.Pass, rep.Fail)
	}
	for _, r := range rep.Results {
		if r.Case.Name == "ordered" && len(r.Mismatches) == 0 {
			t.Fatalf("ordered case should have failed when lines were reversed")
		}
		if (r.Case.Name == "unordered" || r.Case.Name == "dynamic") && len(r.Mismatches) != 0 {
			t.Fatalf("%s unexpectedly failed: %+v", r.Case.Name, r.Mismatches)
		}
	}
}

func TestPerCaseNormalizeRejectsInvalid(t *testing.T) {
	dir := t.TempDir()
	cmd := script(t, dir, "echoer", "echo ok\n")
	for _, tc := range []struct {
		name string
		c    *spec.Case
	}{
		{"bad-norm", &spec.Case{Name: "bad-norm", Normalize: []string{"nope"}}},
		{"bad-regex", &spec.Case{Name: "bad-regex", Replace: []spec.Rule{{Pattern: "[unclosed", With: "x"}}}},
	} {
		s := &spec.Spec{
			Dir:   filepath.Join(dir, tc.name),
			Meta:  spec.Meta{Command: cmd, Normalize: normalize.Default},
			Cases: []*spec.Case{tc.c},
		}
		if _, err := Record(s, RecordOptions{}); err == nil || !strings.Contains(err.Error(), tc.name) {
			t.Fatalf("%s Record err = %v", tc.name, err)
		}
		if _, err := Replay(s, cmd, diff.Options{}); err == nil || !strings.Contains(err.Error(), tc.name) {
			t.Fatalf("%s Replay err = %v", tc.name, err)
		}
	}
}

func TestSpecWideEnvAndUnsetEnv(t *testing.T) {
	dir := t.TempDir()
	cmd := script(t, dir, "showenv", "printf 'A=%s B=%s NO_COLOR=%s TZ=%s\\n' \"${A-<unset>}\" \"${B-<unset>}\" \"${NO_COLOR-<unset>}\" \"${TZ-<unset>}\"\n")
	s := &spec.Spec{
		Dir: filepath.Join(dir, "spec"),
		Meta: spec.Meta{
			Command:   cmd,
			Env:       map[string]string{"A": "specA", "B": "specB"},
			UnsetEnv:  []string{"NO_COLOR"},
			Normalize: normalize.Default,
		},
	}
	if err := s.SaveMeta(); err != nil {
		t.Fatal(err)
	}
	cDefault := &spec.Case{Name: "default", Args: []string{}}
	cOverride := &spec.Case{Name: "override", Args: []string{}, Env: map[string]string{"A": "caseA", "NO_COLOR": "0"}}
	cUnset := &spec.Case{Name: "unset", Args: []string{}, UnsetEnv: []string{"B", "TZ"}}
	for _, c := range []*spec.Case{cDefault, cOverride, cUnset} {
		if err := s.SaveCase(c); err != nil {
			t.Fatal(err)
		}
	}
	s, err := spec.Load(s.Dir)
	if err != nil {
		t.Fatal(err)
	}
	st, err := Record(s, RecordOptions{Runs: 1})
	if err != nil {
		t.Fatal(err)
	}
	if st.Recorded != 3 || st.Flaky != 0 {
		t.Fatalf("record stats: %+v", st)
	}
	want := map[string]string{
		"default":  "A=specA B=specB NO_COLOR=<unset> TZ=UTC\n",
		"override": "A=caseA B=specB NO_COLOR=0 TZ=UTC\n",
		"unset":    "A=specA B=<unset> NO_COLOR=<unset> TZ=<unset>\n",
	}
	for _, c := range s.Cases {
		got := string(c.Expect.Stdout.Bytes())
		if got != want[c.Name] {
			t.Errorf("%s: got %q, want %q", c.Name, got, want[c.Name])
		}
	}
	if len(s.Cases[0].Env) != 0 || len(s.Cases[0].UnsetEnv) != 0 {
		t.Fatalf("default case mutated: env=%v unset=%v", s.Cases[0].Env, s.Cases[0].UnsetEnv)
	}
	s, err = spec.Load(s.Dir)
	if err != nil {
		t.Fatal(err)
	}
	rep, err := Replay(s, cmd, diff.Options{})
	if err != nil || rep.Pass != 3 || rep.Fail != 0 {
		t.Fatalf("replay: %+v %v", rep, err)
	}
	bad := &spec.Spec{
		Dir:   filepath.Join(dir, "bad"),
		Meta:  spec.Meta{Command: cmd, UnsetEnv: []string{"BAD=1"}},
		Cases: []*spec.Case{{Name: "one"}},
	}
	if _, err := Record(bad, RecordOptions{Runs: 1}); err == nil {
		t.Fatalf("expected error for invalid Meta.UnsetEnv")
	}
}

func TestCreateWithEnvAndUnsetEnv(t *testing.T) {
	dir := t.TempDir()
	cmd := script(t, dir, "showenv", "printf 'X=%s TZ=%s\\n' \"${X-<unset>}\" \"${TZ-<unset>}\"\n")
	badDir := filepath.Join(dir, "bad")
	if _, _, err := Create(badDir, cmd, nil, CreateOptions{UnsetEnv: []string{"BAD=1"}, Runs: 1}); err == nil {
		t.Fatal("expected error for invalid UnsetEnv")
	}
	if _, err := os.Stat(badDir); !os.IsNotExist(err) {
		t.Fatalf("invalid Create left directory behind: err=%v", err)
	}
	specDir := filepath.Join(dir, "spec")
	cases := []*spec.Case{{Name: "default", Args: []string{}}}
	sp, st, err := Create(specDir, cmd, cases, CreateOptions{
		TimeoutMS:  2000,
		RecordedBy: "test",
		Env:        map[string]string{"X": "hi"},
		UnsetEnv:   []string{"TZ"},
		Runs:       1,
	})
	if err != nil {
		t.Fatal(err)
	}
	if st.Recorded != 1 || sp.Meta.Env["X"] != "hi" || len(sp.Meta.UnsetEnv) != 1 || sp.Meta.UnsetEnv[0] != "TZ" {
		t.Fatalf("unexpected spec/stats: meta=%+v st=%+v", sp.Meta, st)
	}
	loaded, err := spec.Load(specDir)
	if err != nil {
		t.Fatal(err)
	}
	if got := string(loaded.Cases[0].Expect.Stdout.Bytes()); got != "X=hi TZ=<unset>\n" {
		t.Fatalf("stdout = %q, want %q", got, "X=hi TZ=<unset>\n")
	}
}

func TestCreateWithNormalizeAndReplace(t *testing.T) {
	dir := t.TempDir()
	cmd := script(t, dir, "ids", "printf 'id=42   \\n'\n")
	badDir := filepath.Join(dir, "bad")
	if _, _, err := Create(badDir, cmd, nil, CreateOptions{Normalize: []string{"nosuch"}, Runs: 1}); err == nil {
		t.Fatal("expected error for unknown normalizer")
	}
	if _, _, err := Create(badDir, cmd, nil, CreateOptions{Replace: []spec.Rule{{Pattern: "[unclosed", With: "x"}}, Runs: 1}); err == nil {
		t.Fatal("expected error for invalid replace pattern")
	}
	if _, err := os.Stat(badDir); !os.IsNotExist(err) {
		t.Fatalf("invalid Create left directory behind: err=%v", err)
	}
	specDir := filepath.Join(dir, "spec")
	cases := []*spec.Case{{Name: "default", Args: []string{}}}
	sp, _, err := Create(specDir, cmd, cases, CreateOptions{
		TimeoutMS:  2000,
		RecordedBy: "test",
		Normalize:  []string{"trailspace", "cmd"},
		Replace:    []spec.Rule{{Pattern: "id=[0-9]+", With: "id=N"}},
		Runs:       1,
	})
	if err != nil {
		t.Fatal(err)
	}
	want := append(append([]string(nil), normalize.Default...), "trailspace")
	if strings.Join(sp.Meta.Normalize, ",") != strings.Join(want, ",") {
		t.Fatalf("normalize = %v, want %v", sp.Meta.Normalize, want)
	}
	loaded, err := spec.Load(specDir)
	if err != nil {
		t.Fatal(err)
	}
	if len(loaded.Meta.Replace) != 1 || loaded.Meta.Replace[0].With != "id=N" {
		t.Fatalf("replace = %+v", loaded.Meta.Replace)
	}
	if got := string(loaded.Cases[0].Expect.Stdout.Bytes()); got != "id=N\n" {
		t.Fatalf("stdout = %q, want %q", got, "id=N\n")
	}
}
