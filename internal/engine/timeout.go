package engine

import "github.com/emirmrkaljevic/behave/internal/spec"

// OverrideTimeout sets one timeout for every case in s, replacing the spec
// default and any per-case timeout_ms. It only changes the loaded spec, not
// the files on disk. A slower build of a rewrite (debug, sanitizers,
// valgrind) can then be replayed without editing the recorded cases.
func OverrideTimeout(s *spec.Spec, ms int) {
	if ms <= 0 {
		return
	}
	s.Meta.TimeoutMS = ms
	for _, c := range s.Cases {
		if c.TimeoutMS > 0 {
			c.TimeoutMS = ms
		}
	}
}
