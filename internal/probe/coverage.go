package probe

import (
	"sort"
	"strings"
)

// FlagUse counts how many cases exercise one documented flag. For flags
// whose help text enumerates values (Flag.Values), ValueCases counts the
// cases that pass each listed value, keyed by the value as documented.
type FlagUse struct {
	Flag       Flag
	Cases      int
	ValueCases map[string]int
}

// MissingValues returns the enumerated values no case passes, in help order.
func (u FlagUse) MissingValues() []string {
	var out []string
	for _, v := range u.Flag.Values {
		if u.ValueCases[v] == 0 {
			out = append(out, v)
		}
	}
	return out
}

// Coverage maps documented flags to the cases that use them. Unknown lists
// option-looking arguments that matched no documented flag (often error-path
// cases, or flags the help text does not mention).
type Coverage struct {
	Flags   []FlagUse
	Unknown []string
}

// Covered returns how many documented flags appear in at least one case.
func (c Coverage) Covered() int {
	n := 0
	for _, f := range c.Flags {
		if f.Cases > 0 {
			n++
		}
	}
	return n
}

// ValuesCovered returns how many enumerated values (over all flags that list
// them) appear in at least one case, and how many there are in total.
func (c Coverage) ValuesCovered() (covered, total int) {
	for _, f := range c.Flags {
		total += len(f.Flag.Values)
		covered += len(f.Flag.Values) - len(f.MissingValues())
	}
	return covered, total
}

// MeasureCoverage reports which flags are used by the argument lists.
// It understands --long, --long=value, unambiguous --long prefixes,
// -s, -svalue, clustered short flags (-abc) and stops at "--". Values of
// enumerating flags are matched exactly or by unique prefix, as GNU argmatch
// accepts them (--color=al means always).
func MeasureCoverage(flags []Flag, argLists [][]string) Coverage {
	cov := Coverage{Flags: make([]FlagUse, len(flags))}
	short := map[string]int{}
	for i, f := range flags {
		cov.Flags[i].Flag = f
		if len(f.Values) > 0 {
			cov.Flags[i].ValueCases = map[string]int{}
		}
		if f.Short != "" {
			short[f.Short] = i
		}
	}
	unknown := map[string]bool{}
	for _, args := range argLists {
		hit := map[int]bool{}
		valHit := map[int]map[string]bool{}
		useValue := func(i int, v string) {
			if m := matchValue(flags[i].Values, v); m != "" {
				if valHit[i] == nil {
					valHit[i] = map[string]bool{}
				}
				valHit[i][m] = true
			}
		}
		for j := 0; j < len(args); j++ {
			a := args[j]
			if a == "--" {
				break
			}
			if strings.HasPrefix(a, "--") {
				name, val, hasVal := strings.Cut(a, "=")
				i := matchLong(flags, name)
				if i < 0 {
					unknown[name] = true
					continue
				}
				hit[i] = true
				f := flags[i]
				switch {
				case hasVal:
					useValue(i, val)
				case f.Value != "" && !f.Optional:
					j++ // value is the next argument
					if j < len(args) {
						useValue(i, args[j])
					}
				}
				continue
			}
			if len(a) < 2 || a[0] != '-' || (a[1] >= '0' && a[1] <= '9') {
				continue // operand, "-" (stdin) or a negative number
			}
			for k := 1; k < len(a); k++ {
				i, ok := short["-"+a[k:k+1]]
				if !ok {
					unknown["-"+a[k:k+1]] = true
					break
				}
				hit[i] = true
				if f := flags[i]; f.Value != "" {
					if k < len(a)-1 {
						useValue(i, a[k+1:])
					} else if !f.Optional {
						j++
						if j < len(args) {
							useValue(i, args[j])
						}
					}
					break // rest of the cluster is the value
				}
			}
		}
		for i := range hit {
			cov.Flags[i].Cases++
		}
		for i, vals := range valHit {
			for v := range vals {
				cov.Flags[i].ValueCases[v]++
			}
		}
	}
	for u := range unknown {
		cov.Unknown = append(cov.Unknown, u)
	}
	sort.Strings(cov.Unknown)
	return cov
}

// matchLong finds a long flag by exact name or unique prefix (GNU getopt style).
func matchLong(flags []Flag, name string) int {
	found := -1
	for i, f := range flags {
		if f.Long == "" {
			continue
		}
		if f.Long == name {
			return i
		}
		if strings.HasPrefix(f.Long, name) && len(name) > 3 {
			if found >= 0 {
				return -1 // ambiguous
			}
			found = i
		}
	}
	return found
}

// matchValue finds a documented value by exact name or unique prefix.
func matchValue(values []string, v string) string {
	if v == "" {
		return ""
	}
	found := ""
	for _, d := range values {
		if d == v {
			return d
		}
		if strings.HasPrefix(d, v) {
			if found != "" {
				return "" // ambiguous
			}
			found = d
		}
	}
	return found
}
