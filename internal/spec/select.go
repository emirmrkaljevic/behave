package spec

import (
	"fmt"
	"path/filepath"
	"regexp"
)

// SelectCases keeps the cases whose name or file base name matches expr.
// Matching no case is an error, so a typo doesn't look like a clean pass.
func SelectCases(cases []*Case, expr string) ([]*Case, error) {
	re, err := regexp.Compile(expr)
	if err != nil {
		return nil, fmt.Errorf("case filter: %w", err)
	}
	var keep []*Case
	for _, c := range cases {
		if re.MatchString(c.Name) || (c.File != "" && re.MatchString(filepath.Base(c.File))) {
			keep = append(keep, c)
		}
	}
	if len(keep) == 0 {
		return nil, fmt.Errorf("case filter %q matches no case", expr)
	}
	return keep, nil
}
