package mcp

import (
	"context"
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/modelcontextprotocol/go-sdk/mcp"

	"github.com/emirmrkaljevic/behave/internal/spec"
)

func call(t *testing.T, cs *mcp.ClientSession, name string, args map[string]any, out any) {
	t.Helper()
	res, err := cs.CallTool(context.Background(), &mcp.CallToolParams{Name: name, Arguments: args})
	if err != nil {
		t.Fatalf("%s: %v", name, err)
	}
	if res.IsError {
		t.Fatalf("%s returned error: %+v", name, res.Content[0])
	}
	b, _ := json.Marshal(res.StructuredContent)
	if err := json.Unmarshal(b, out); err != nil {
		t.Fatal(err)
	}
}

func TestServer(t *testing.T) {
	ctx := context.Background()
	st, ct := mcp.NewInMemoryTransports()
	if _, err := NewServer("test").Connect(ctx, st, nil); err != nil {
		t.Fatal(err)
	}
	cs, err := mcp.NewClient(&mcp.Implementation{Name: "t", Version: "0"}, nil).Connect(ctx, ct, nil)
	if err != nil {
		t.Fatal(err)
	}
	defer cs.Close()

	tools, err := cs.ListTools(ctx, nil)
	if err != nil || len(tools.Tools) != 6 {
		t.Fatalf("tools: %v %v", tools, err)
	}

	var ex ExecOut
	call(t, cs, "behave_exec", map[string]any{"command": "wc", "args": []string{"-l"}, "stdin": "a\nb\n"}, &ex)
	if ex.Exit != 0 || ex.Stdout != "2\n" {
		t.Fatalf("exec: %+v", ex)
	}

	var wr ExecOut
	call(t, cs, "behave_exec", map[string]any{"command": "sh", "args": []string{"-c", "printf hi > out.txt; rm in.txt"},
		"files": map[string]string{"in.txt": "x\n", "keep.txt": "k\n"}}, &wr)
	if len(wr.Files) != 1 || wr.Files["out.txt"] != "hi" || len(wr.Removed) != 1 || wr.Removed[0] != "in.txt" {
		t.Fatalf("exec files: %+v", wr)
	}

	dir := filepath.Join(t.TempDir(), "spec")
	var pr ProbeOut
	call(t, cs, "behave_probe", map[string]any{"command": "wc", "dir": dir, "max": 40}, &pr)
	if pr.Cases != 40 || len(pr.Flags) == 0 {
		t.Fatalf("probe: %+v", pr)
	}

	var add CaseOut
	call(t, cs, "behave_add_case", map[string]any{"dir": dir, "args": []string{"-w"}, "stdin": "one two three\n"}, &add)
	if add.Exit != 0 || add.Stdout != "3\n" {
		t.Fatalf("add: %+v", add)
	}

	var ls ListOut
	call(t, cs, "behave_list_cases", map[string]any{"dir": dir, "tag": "manual"}, &ls)
	if ls.Total != 1 {
		t.Fatalf("list: %+v", ls)
	}

	var cov CoverageOut
	call(t, cs, "behave_coverage", map[string]any{"dir": dir}, &cov)
	if cov.Command != "wc" || cov.Cases != 41 || cov.Flags == 0 || cov.Covered == 0 || cov.Covered+len(cov.Missing) != cov.Flags {
		t.Fatalf("coverage: %+v", cov)
	}

	var d DiffOut
	call(t, cs, "behave_diff", map[string]any{"dir": dir}, &d)
	if d.Fail != 0 || d.Pass != 41 {
		t.Fatalf("diff self: %+v", d)
	}
	call(t, cs, "behave_diff", map[string]any{"dir": dir, "case": "^0041-"}, &d)
	if d.Fail != 0 || d.Pass != 1 {
		t.Fatalf("diff one case: %+v", d)
	}
	call(t, cs, "behave_diff", map[string]any{"dir": dir, "impl": "cat"}, &d)
	if d.Fail == 0 || len(d.Failures) == 0 || d.Failures[0].Diff == "" {
		t.Fatalf("diff cat: %+v", d)
	}
}

func TestRunsArg(t *testing.T) {
	ctx := context.Background()
	st, ct := mcp.NewInMemoryTransports()
	if _, err := NewServer("test").Connect(ctx, st, nil); err != nil {
		t.Fatal(err)
	}
	cs, err := mcp.NewClient(&mcp.Implementation{Name: "t", Version: "0"}, nil).Connect(ctx, ct, nil)
	if err != nil {
		t.Fatal(err)
	}
	defer cs.Close()

	tools, err := cs.ListTools(ctx, nil)
	if err != nil {
		t.Fatal(err)
	}
	for _, tl := range tools.Tools {
		if tl.Name != "behave_probe" && tl.Name != "behave_add_case" {
			continue
		}
		b, _ := json.Marshal(tl.InputSchema)
		var sch struct {
			Properties map[string]struct {
				Type  any `json:"type"`
				Types any `json:"types"`
			} `json:"properties"`
			Required []string `json:"required"`
		}
		json.Unmarshal(b, &sch)
		p, ok := sch.Properties["runs"]
		if !ok || !strings.Contains(fmt.Sprint(p.Type, p.Types), "integer") {
			t.Fatalf("%s: runs not an integer argument: %s", tl.Name, b)
		}
		for _, r := range sch.Required {
			if r == "runs" {
				t.Fatalf("%s: runs should be optional", tl.Name)
			}
		}
	}

	// A command whose output changes only on its 5th call. Probe reads
	// --help once before recording, so the default 3 runs (calls 2-4) miss
	// it and runs 5 (calls 2-6) catches it.
	tmp := t.TempDir()
	counter := filepath.Join(tmp, "n")
	cmd := filepath.Join(tmp, "rare")
	os.WriteFile(cmd, []byte("#!/bin/sh\ncase \"$1\" in -h|--version) exit 1;; esac\nn=$(cat "+counter+" 2>/dev/null || echo 0); n=$((n+1)); echo $n >"+counter+"; if [ $n -eq 5 ]; then echo other; else echo same; fi\n"), 0o755)
	for i, tc := range []struct {
		runs  any
		flaky int
	}{{nil, 0}, {5, 1}, {1, 0}} {
		os.Remove(counter)
		args := map[string]any{"command": cmd, "dir": filepath.Join(tmp, fmt.Sprint("spec", i)), "max": 1, "inputs": "text"}
		if tc.runs != nil {
			args["runs"] = tc.runs
		}
		var pr ProbeOut
		call(t, cs, "behave_probe", args, &pr)
		if pr.Cases != 1 || pr.Flaky != tc.flaky {
			t.Fatalf("probe runs %v: %+v", tc.runs, pr)
		}
	}

	os.Remove(counter)
	var add CaseOut
	call(t, cs, "behave_add_case", map[string]any{"dir": filepath.Join(tmp, "spec0"), "args": []string{"x"}, "runs": 5}, &add)
	if !add.Flaky {
		t.Fatalf("add with runs 5 should be flaky: %+v", add)
	}

	for _, bad := range []any{0, -1, 51} {
		for _, name := range []string{"behave_probe", "behave_add_case"} {
			args := map[string]any{"command": cmd, "dir": filepath.Join(tmp, "bad"), "args": []string{}, "runs": bad}
			res, err := cs.CallTool(ctx, &mcp.CallToolParams{Name: name, Arguments: args})
			if err == nil && !res.IsError {
				t.Fatalf("%s accepted runs %v", name, bad)
			}
		}
	}
	if _, err := os.Stat(filepath.Join(tmp, "bad")); err == nil {
		t.Fatal("a rejected probe still wrote a spec")
	}
}

func TestExecAndAddEnvTags(t *testing.T) {
	ctx := context.Background()
	st, ct := mcp.NewInMemoryTransports()
	if _, err := NewServer("test").Connect(ctx, st, nil); err != nil {
		t.Fatal(err)
	}
	cs, err := mcp.NewClient(&mcp.Implementation{Name: "t", Version: "0"}, nil).Connect(ctx, ct, nil)
	if err != nil {
		t.Fatal(err)
	}
	defer cs.Close()

	var ex ExecOut
	call(t, cs, "behave_exec", map[string]any{
		"command": "sh",
		"args":    []string{"-c", "printf '%s' \"$FOO\""},
		"env":     map[string]string{"FOO": "bar"},
	}, &ex)
	if ex.Exit != 0 || ex.Stdout != "bar" {
		t.Fatalf("exec with env: %+v", ex)
	}

	dir := t.TempDir()
	sp := &spec.Spec{Dir: dir, Meta: spec.Meta{Command: "sh"}}
	if err := sp.SaveMeta(); err != nil {
		t.Fatal(err)
	}
	var added CaseOut
	call(t, cs, "behave_add_case", map[string]any{
		"dir":  dir,
		"name": "env case",
		"args": []string{"-c", "printf '%s' \"$FOO\""},
		"env":  map[string]string{"FOO": "baz"},
		"tags": []string{"custom", "manual", "custom"},
	}, &added)
	if added.Exit != 0 || added.Stdout != "baz" {
		t.Fatalf("add with env: %+v", added)
	}

	var listed ListOut
	call(t, cs, "behave_list_cases", map[string]any{"dir": dir, "tag": "custom"}, &listed)
	if listed.Total != 1 || listed.Cases[0].Name != "env case" {
		t.Fatalf("list by custom tag: %+v", listed)
	}
}

func TestDiffTagsNormalizerFixesAndListFilters(t *testing.T) {
	ctx := context.Background()
	st, ct := mcp.NewInMemoryTransports()
	if _, err := NewServer("test").Connect(ctx, st, nil); err != nil {
		t.Fatal(err)
	}
	cs, err := mcp.NewClient(&mcp.Implementation{Name: "t", Version: "0"}, nil).Connect(ctx, ct, nil)
	if err != nil {
		t.Fatal(err)
	}
	defer cs.Close()

	dir := t.TempDir()
	sp := &spec.Spec{Dir: dir, Meta: spec.Meta{Command: "sh"}}
	if err := sp.SaveMeta(); err != nil {
		t.Fatal(err)
	}

	// One recorded case tagged "fast", one recorded case tagged "slow" that
	// prints a UUID (so replaying a different UUID triggers normalizer_fixes),
	// one flaky case, and one unrecorded case.
	if err := sp.SaveCase(&spec.Case{
		Name:   "fast ok",
		Args:   []string{"-c", "echo ok"},
		Tags:   []string{"fast"},
		Expect: &spec.Result{Exit: 0, Stdout: spec.NewBlob([]byte("ok\n"))},
	}); err != nil {
		t.Fatal(err)
	}
	if err := sp.SaveCase(&spec.Case{
		Name:   "uuid diff",
		Args:   []string{"-c", "echo 11111111-2222-3333-4444-555555555555"},
		Tags:   []string{"slow"},
		Expect: &spec.Result{Exit: 0, Stdout: spec.NewBlob([]byte("aaaaaaaa-bbbb-cccc-dddd-eeeeeeeeeeee\n"))},
	}); err != nil {
		t.Fatal(err)
	}
	if err := sp.SaveCase(&spec.Case{
		Name:   "flaky case",
		Args:   []string{"-c", "echo x"},
		Flaky:  true,
		Expect: &spec.Result{Exit: 0, Stdout: spec.NewBlob([]byte("x\n"))},
	}); err != nil {
		t.Fatal(err)
	}
	if err := sp.SaveCase(&spec.Case{
		Name: "unrecorded case",
		Args: []string{"-c", "echo pending"},
	}); err != nil {
		t.Fatal(err)
	}

	var flakyList ListOut
	call(t, cs, "behave_list_cases", map[string]any{"dir": dir, "flaky": true}, &flakyList)
	if flakyList.Total != 1 || flakyList.Cases[0].Name != "flaky case" || !flakyList.Cases[0].Flaky {
		t.Fatalf("list flaky: %+v", flakyList)
	}

	var unrecList ListOut
	call(t, cs, "behave_list_cases", map[string]any{"dir": dir, "unrecorded": true}, &unrecList)
	if unrecList.Total != 1 || unrecList.Cases[0].Name != "unrecorded case" || !unrecList.Cases[0].Unrecorded {
		t.Fatalf("list unrecorded: %+v", unrecList)
	}

	var fastDiff DiffOut
	call(t, cs, "behave_diff", map[string]any{"dir": dir, "tags": []string{"fast"}}, &fastDiff)
	if fastDiff.Pass != 1 || fastDiff.Fail != 0 || fastDiff.Skip != 0 {
		t.Fatalf("diff tags=[fast]: %+v", fastDiff)
	}

	var uuidDiff DiffOut
	call(t, cs, "behave_diff", map[string]any{"dir": dir, "tags": []string{"slow"}}, &uuidDiff)
	if uuidDiff.Fail != 1 || uuidDiff.NormalizerFixes["uuid"] != 1 {
		t.Fatalf("diff normalizer_fixes: %+v", uuidDiff)
	}
}

func TestAddCaseNormalizeAndReplace(t *testing.T) {
	ctx := context.Background()
	st, ct := mcp.NewInMemoryTransports()
	if _, err := NewServer("test").Connect(ctx, st, nil); err != nil {
		t.Fatal(err)
	}
	cs, err := mcp.NewClient(&mcp.Implementation{Name: "t", Version: "0"}, nil).Connect(ctx, ct, nil)
	if err != nil {
		t.Fatal(err)
	}
	defer cs.Close()

	dir := t.TempDir()
	sp := &spec.Spec{Dir: dir, Meta: spec.Meta{Command: "printf", TimeoutMS: 5000}}
	if err := sp.SaveMeta(); err != nil {
		t.Fatal(err)
	}

	for _, bad := range []map[string]any{
		{"dir": dir, "args": []string{"hi"}, "normalize": []string{"nosuch"}},
		{"dir": dir, "args": []string{"hi"}, "replace": []map[string]string{{"pattern": "", "with": "x"}}},
		{"dir": dir, "args": []string{"hi"}, "replace": []map[string]string{{"pattern": "[bad", "with": "x"}}},
	} {
		res, err := cs.CallTool(ctx, &mcp.CallToolParams{Name: "behave_add_case", Arguments: bad})
		if err == nil && !res.IsError {
			t.Fatalf("expected error for %v", bad)
		}
	}
	if loaded, err := spec.Load(dir); err != nil || len(loaded.Cases) != 0 {
		t.Fatalf("invalid add wrote cases: %d, err=%v", len(loaded.Cases), err)
	}

	var added CaseOut
	call(t, cs, "behave_add_case", map[string]any{
		"dir":       dir,
		"name":      "norm replace",
		"args":      []string{"v=123   \n"},
		"normalize": []string{"trailspace"},
		"replace":   []map[string]string{{"pattern": "v=[0-9]+", "with": "v=N"}},
	}, &added)
	if added.Exit != 0 || added.Stdout != "v=N\n" {
		t.Fatalf("add with normalize/replace: %+v", added)
	}
}

func TestAddCaseTimeout(t *testing.T) {
	ctx := context.Background()
	st, ct := mcp.NewInMemoryTransports()
	if _, err := NewServer("test").Connect(ctx, st, nil); err != nil {
		t.Fatal(err)
	}
	cs, err := mcp.NewClient(&mcp.Implementation{Name: "t", Version: "0"}, nil).Connect(ctx, ct, nil)
	if err != nil {
		t.Fatal(err)
	}
	defer cs.Close()

	dir := t.TempDir()
	sp := &spec.Spec{Dir: dir, Meta: spec.Meta{Command: "sleep", TimeoutMS: 5000}}
	if err := sp.SaveMeta(); err != nil {
		t.Fatal(err)
	}

	res, err := cs.CallTool(ctx, &mcp.CallToolParams{
		Name:      "behave_add_case",
		Arguments: map[string]any{"dir": dir, "args": []string{"0"}, "timeout_ms": -5},
	})
	if err == nil && !res.IsError {
		t.Fatal("expected error for negative timeout_ms")
	}
	if loaded, err := spec.Load(dir); err != nil || len(loaded.Cases) != 0 {
		t.Fatalf("invalid add wrote cases: %d, err=%v", len(loaded.Cases), err)
	}

	var added CaseOut
	call(t, cs, "behave_add_case", map[string]any{
		"dir":        dir,
		"name":       "short timeout",
		"args":       []string{"5"},
		"timeout_ms": 100,
		"runs":       1,
	}, &added)
	if !added.TimedOut {
		t.Fatalf("expected timed_out=true, got %+v", added)
	}
	loaded, err := spec.Load(dir)
	if err != nil || len(loaded.Cases) != 1 || loaded.Cases[0].TimeoutMS != 100 {
		t.Fatalf("loaded cases: %+v, err=%v", loaded, err)
	}
}

func TestProbeEnvAndUnsetEnv(t *testing.T) {
	ctx := context.Background()
	st, ct := mcp.NewInMemoryTransports()
	if _, err := NewServer("test").Connect(ctx, st, nil); err != nil {
		t.Fatal(err)
	}
	cs, err := mcp.NewClient(&mcp.Implementation{Name: "t", Version: "0"}, nil).Connect(ctx, ct, nil)
	if err != nil {
		t.Fatal(err)
	}
	defer cs.Close()

	dir := t.TempDir()
	bin := filepath.Join(dir, "showenv")
	body := "#!/bin/sh\nif [ \"$1\" = \"--help\" ]; then echo 'usage: showenv'; exit 0; fi\nprintf 'FOO=%s TZ=%s\\n' \"${FOO-<unset>}\" \"${TZ-<unset>}\"\n"
	if err := os.WriteFile(bin, []byte(body), 0o755); err != nil {
		t.Fatal(err)
	}
	specDir := filepath.Join(dir, "spec")
	res, err := cs.CallTool(ctx, &mcp.CallToolParams{
		Name:      "behave_probe",
		Arguments: map[string]any{"command": bin, "dir": specDir, "unset_env": []string{"TZ=UTC"}, "max": 2, "runs": 1},
	})
	if err == nil && !res.IsError {
		t.Fatal("expected error for invalid unset_env")
	}

	var out ProbeOut
	call(t, cs, "behave_probe", map[string]any{
		"command":   bin,
		"dir":       specDir,
		"env":       map[string]string{"FOO": "bar"},
		"unset_env": []string{"TZ"},
		"max":       2,
		"runs":      1,
	}, &out)
	loaded, err := spec.Load(specDir)
	if err != nil {
		t.Fatal(err)
	}
	if loaded.Meta.Env["FOO"] != "bar" || len(loaded.Meta.UnsetEnv) != 1 || loaded.Meta.UnsetEnv[0] != "TZ" {
		t.Fatalf("meta env=%v unset_env=%v", loaded.Meta.Env, loaded.Meta.UnsetEnv)
	}
	found := false
	for _, c := range loaded.Cases {
		if c.Expect != nil && string(c.Expect.Stdout.Bytes()) == "FOO=bar TZ=<unset>\n" {
			found = true
			break
		}
	}
	if !found {
		t.Fatalf("expected at least one case observing FOO=bar TZ=<unset>")
	}
}

func TestProbeNormalizeAndReplace(t *testing.T) {
	ctx := context.Background()
	st, ct := mcp.NewInMemoryTransports()
	if _, err := NewServer("test").Connect(ctx, st, nil); err != nil {
		t.Fatal(err)
	}
	cs, err := mcp.NewClient(&mcp.Implementation{Name: "t", Version: "0"}, nil).Connect(ctx, ct, nil)
	if err != nil {
		t.Fatal(err)
	}
	defer cs.Close()

	dir := t.TempDir()
	bin := filepath.Join(dir, "ids")
	body := "#!/bin/sh\nif [ \"$1\" = \"--help\" ]; then echo 'usage: ids'; exit 0; fi\nprintf 'id=42   \\n'\n"
	if err := os.WriteFile(bin, []byte(body), 0o755); err != nil {
		t.Fatal(err)
	}
	specDir := filepath.Join(dir, "spec")
	for _, bad := range []map[string]any{
		{"command": bin, "dir": specDir, "normalize": []string{"nosuch"}, "max": 2, "runs": 1},
		{"command": bin, "dir": specDir, "replace": []map[string]string{{"pattern": "", "with": "x"}}, "max": 2, "runs": 1},
		{"command": bin, "dir": specDir, "replace": []map[string]string{{"pattern": "[bad", "with": "x"}}, "max": 2, "runs": 1},
	} {
		res, err := cs.CallTool(ctx, &mcp.CallToolParams{Name: "behave_probe", Arguments: bad})
		if err == nil && !res.IsError {
			t.Fatalf("expected error for %v", bad)
		}
	}
	if _, err := os.Stat(specDir); !os.IsNotExist(err) {
		t.Fatalf("invalid probe wrote a spec: err=%v", err)
	}

	var out ProbeOut
	call(t, cs, "behave_probe", map[string]any{
		"command":   bin,
		"dir":       specDir,
		"normalize": []string{"trailspace"},
		"replace":   []map[string]string{{"pattern": "id=[0-9]+", "with": "id=N"}},
		"max":       2,
		"runs":      1,
	}, &out)
	loaded, err := spec.Load(specDir)
	if err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(strings.Join(loaded.Meta.Normalize, ","), "trailspace") {
		t.Fatalf("normalize = %v", loaded.Meta.Normalize)
	}
	if len(loaded.Meta.Replace) != 1 || loaded.Meta.Replace[0].Pattern != "id=[0-9]+" {
		t.Fatalf("replace = %+v", loaded.Meta.Replace)
	}
	if len(loaded.Cases) == 0 {
		t.Fatal("no cases recorded")
	}
	found := false
	for _, c := range loaded.Cases {
		if c.Expect == nil {
			continue
		}
		got := string(c.Expect.Stdout.Bytes())
		if strings.Contains(got, "id=42") {
			t.Fatalf("case %s stdout = %q, replace rule was not applied", c.Name, got)
		}
		if got == "id=N\n" {
			found = true
		}
	}
	if !found {
		t.Fatal("expected a case recorded as id=N")
	}
}

func TestDiffTimeout(t *testing.T) {
	ctx := context.Background()
	st, ct := mcp.NewInMemoryTransports()
	if _, err := NewServer("test").Connect(ctx, st, nil); err != nil {
		t.Fatal(err)
	}
	cs, err := mcp.NewClient(&mcp.Implementation{Name: "t", Version: "0"}, nil).Connect(ctx, ct, nil)
	if err != nil {
		t.Fatal(err)
	}
	defer cs.Close()

	dir := t.TempDir()
	sp := &spec.Spec{Dir: dir, Meta: spec.Meta{Command: "sleep", TimeoutMS: 5000}}
	if err := sp.SaveMeta(); err != nil {
		t.Fatal(err)
	}
	var added CaseOut
	call(t, cs, "behave_add_case", map[string]any{"dir": dir, "args": []string{"0.5"}, "runs": 1}, &added)

	res, err := cs.CallTool(ctx, &mcp.CallToolParams{
		Name:      "behave_diff",
		Arguments: map[string]any{"dir": dir, "timeout_ms": -5},
	})
	if err == nil && !res.IsError {
		t.Fatal("expected error for negative timeout_ms")
	}
	var out DiffOut
	call(t, cs, "behave_diff", map[string]any{"dir": dir}, &out)
	if out.Pass != 1 {
		t.Fatalf("default timeout: %+v", out)
	}
	call(t, cs, "behave_diff", map[string]any{"dir": dir, "timeout_ms": 50}, &out)
	if out.Pass != 0 || out.Fail+out.Errors != 1 {
		t.Fatalf("timeout_ms 50: %+v", out)
	}
}
