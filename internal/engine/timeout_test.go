package engine

import (
	"testing"

	"github.com/emirmrkaljevic/behave/internal/diff"
	"github.com/emirmrkaljevic/behave/internal/spec"
)

func TestOverrideTimeout(t *testing.T) {
	s := &spec.Spec{Meta: spec.Meta{Command: "sleep", TimeoutMS: 5000}, Cases: []*spec.Case{
		{Name: "default", Args: []string{"0"}},
		{Name: "own", Args: []string{"0"}, TimeoutMS: 200},
	}}
	OverrideTimeout(s, 0)
	if s.Meta.TimeoutMS != 5000 || s.Cases[0].TimeoutMS != 0 || s.Cases[1].TimeoutMS != 200 {
		t.Fatalf("0 changed timeouts: %d %d %d", s.Meta.TimeoutMS, s.Cases[0].TimeoutMS, s.Cases[1].TimeoutMS)
	}
	OverrideTimeout(s, 50)
	if s.Meta.TimeoutMS != 50 || s.Cases[0].TimeoutMS != 0 || s.Cases[1].TimeoutMS != 50 {
		t.Fatalf("got %d %d %d", s.Meta.TimeoutMS, s.Cases[0].TimeoutMS, s.Cases[1].TimeoutMS)
	}
}

func TestOverrideTimeoutReplay(t *testing.T) {
	s := &spec.Spec{Meta: spec.Meta{Command: "sleep", TimeoutMS: 5000}, Cases: []*spec.Case{
		{Name: "slow", Args: []string{"1"}, Expect: &spec.Result{Exit: 0}},
	}}
	OverrideTimeout(s, 100)
	rep, err := Replay(s, "", diff.Options{})
	if err != nil {
		t.Fatal(err)
	}
	if rep.Pass != 0 {
		t.Fatalf("a 1s sleep passed under a 100ms timeout: %+v", rep.Results[0])
	}
}
