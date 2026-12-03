package probe

import "testing"

func TestMeasureCoverage(t *testing.T) {
	flags := ParseHelp(`
  -b, --bytes=LIST        select only these bytes
  -d, --delimiter=DELIM   use DELIM instead of TAB
  -f, --fields=LIST       select only these fields
  -s, --only-delimited    do not print lines not containing delimiters
  -z, --zero-terminated   line delimiter is NUL
      --complement        complement the set
      --help              display this help and exit
`)
	cov := MeasureCoverage(flags, [][]string{
		{"-d", ",", "-f", "2"},
		{"-sf1", "file.txt"},
		{"--compl", "-b1-3"},
		{"--fields=1", "-d:", "--", "-z"},
		{"-q"},
		{"-", "-5"},
	})
	got := map[string]int{}
	for _, u := range cov.Flags {
		got[u.Flag.Name()] = u.Cases
	}
	want := map[string]int{"--bytes": 1, "--delimiter": 2, "--fields": 3, "--only-delimited": 1,
		"--zero-terminated": 0, "--complement": 1, "--help": 0}
	for k, v := range want {
		if got[k] != v {
			t.Errorf("%s: got %d cases, want %d", k, got[k], v)
		}
	}
	if cov.Covered() != 5 {
		t.Errorf("covered = %d, want 5", cov.Covered())
	}
	if len(cov.Unknown) != 1 || cov.Unknown[0] != "-q" {
		t.Errorf("unknown = %v, want [-q]", cov.Unknown)
	}
}

func TestMeasureValueCoverage(t *testing.T) {
	flags := []Flag{
		{Long: "--color", Value: "WHEN", Optional: true, Values: []string{"always", "auto", "never"}},
		{Short: "-T", Long: "--sort", Value: "WORD", Values: []string{"none", "size", "time", "version"}},
		{Short: "-w", Long: "--width", Value: "COLS"},
		{Short: "-l"},
	}
	cov := MeasureCoverage(flags, [][]string{
		{"--color=always"},
		{"--color"},          // optional value omitted: no value hit
		{"--color=al", "-l"}, // unique prefix of always
		{"--sort", "size"},
		{"-lTtime"},
		{"-T", "v"},           // prefix of version
		{"--sort=bogus"},      // documented flag, undocumented value
		{"--sort", "--", "x"}, // value is "--", not a listed value
		{"-w", "80"},
	})
	get := func(name string) FlagUse {
		for _, u := range cov.Flags {
			if u.Flag.Name() == name {
				return u
			}
		}
		t.Fatalf("no flag %s", name)
		return FlagUse{}
	}
	color := get("--color")
	if color.ValueCases["always"] != 2 || color.ValueCases["auto"] != 0 {
		t.Errorf("--color values = %v", color.ValueCases)
	}
	if m := color.MissingValues(); len(m) != 2 || m[0] != "auto" || m[1] != "never" {
		t.Errorf("--color missing = %v, want [auto never]", m)
	}
	sort := get("--sort")
	if sort.Cases != 5 {
		t.Errorf("--sort cases = %d, want 5", sort.Cases)
	}
	if m := sort.MissingValues(); len(m) != 1 || m[0] != "none" {
		t.Errorf("--sort missing = %v, want [none]", m)
	}
	if get("--width").ValueCases != nil {
		t.Errorf("--width has no listed values, got %v", get("--width").ValueCases)
	}
	if c, n := cov.ValuesCovered(); c != 4 || n != 7 {
		t.Errorf("values covered = %d of %d, want 4 of 7", c, n)
	}
}

func TestMatchValue(t *testing.T) {
	vals := []string{"size", "time", "version", "verbose"}
	for in, want := range map[string]string{"size": "size", "s": "size", "ver": "", "vers": "version", "": "", "x": ""} {
		if got := matchValue(vals, in); got != want {
			t.Errorf("matchValue(%q) = %q, want %q", in, got, want)
		}
	}
}
