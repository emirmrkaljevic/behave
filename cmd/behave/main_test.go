package main

import (
	"flag"
	"os"
	"path/filepath"
	"reflect"
	"testing"

	"github.com/emirmrkaljevic/behave/internal/spec"
)

func TestAddFlagsAfterSpecDir(t *testing.T) {
	dir := filepath.Join(t.TempDir(), "spec")
	s := &spec.Spec{Dir: dir, Meta: spec.Meta{Command: "cat", TimeoutMS: 5000}}
	if err := s.SaveMeta(); err != nil {
		t.Fatal(err)
	}
	if err := os.MkdirAll(filepath.Join(dir, "cases"), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := cmdAdd([]string{dir, "--name", "cat stdin", "--stdin", "hi\n", "--", "-"}); err != nil {
		t.Fatal(err)
	}
	s, err := spec.Load(dir)
	if err != nil {
		t.Fatal(err)
	}
	if len(s.Cases) != 1 {
		t.Fatalf("got %d cases", len(s.Cases))
	}
	c := s.Cases[0]
	if c.Name != "cat stdin" || !reflect.DeepEqual(c.Args, []string{"-"}) {
		t.Fatalf("name %q args %q", c.Name, c.Args)
	}
	if got := string(c.Expect.Stdout.Bytes()); got != "hi\n" {
		t.Fatalf("stdout %q", got)
	}
}

func TestParseDashDash(t *testing.T) {
	fs := flag.NewFlagSet("t", flag.ContinueOnError)
	stdin := fs.String("stdin", "", "")
	v := fs.Bool("v", false, "")
	pos, err := parse(fs, []string{"spec", "--stdin", "--", "-v", "--", "-d,", "-f2"})
	if err != nil {
		t.Fatal(err)
	}
	if *stdin != "--" || !*v {
		t.Fatalf("stdin %q v %v", *stdin, *v)
	}
	if want := []string{"spec", "--", "-d,", "-f2"}; !reflect.DeepEqual(pos, want) {
		t.Fatalf("pos %q, want %q", pos, want)
	}
}

// --runs on add works like on record: a case that changes on its 4th run
// is only marked flaky with more than 3 runs, and a bad count is refused
// before anything is written.
func TestAddRuns(t *testing.T) {
	tmp := t.TempDir()
	counter := filepath.Join(tmp, "n")
	cmd := filepath.Join(tmp, "rare")
	os.WriteFile(cmd, []byte("#!/bin/sh\n[ \"$1\" = --version ] && exit 1\nn=$(cat "+counter+" 2>/dev/null || echo 0); n=$((n+1)); echo $n >"+counter+"; if [ $n -eq 4 ]; then echo other; else echo same; fi\n"), 0o755)
	dir := filepath.Join(tmp, "spec")
	s := &spec.Spec{Dir: dir, Meta: spec.Meta{Command: cmd, TimeoutMS: 5000}}
	if err := s.SaveMeta(); err != nil {
		t.Fatal(err)
	}
	if err := cmdAdd([]string{dir, "--runs", "0", "--", "a"}); err == nil {
		t.Fatal("--runs 0 accepted")
	}
	for i, runs := range []string{"3", "5"} {
		os.Remove(counter)
		if err := cmdAdd([]string{dir, "--runs", runs, "--", runs}); err != nil {
			t.Fatal(err)
		}
		s, err := spec.Load(dir)
		if err != nil {
			t.Fatal(err)
		}
		if len(s.Cases) != i+1 || s.Cases[i].Flaky != (runs == "5") {
			t.Fatalf("runs %s: %d cases, flaky %v", runs, len(s.Cases), s.Cases[i].Flaky)
		}
	}
}
