package spec

import "testing"

func TestSelectCases(t *testing.T) {
	cases := []*Case{
		{Name: "fields second field comma", File: "/x/cases/0001-fields-second-field-comma.yaml"},
		{Name: "bytes list", File: "/x/cases/0002-bytes-list.yaml"},
		{Name: "added by hand"},
	}
	got, err := SelectCases(cases, "^0002-")
	if err != nil || len(got) != 1 || got[0].Name != "bytes list" {
		t.Fatalf("file match: %v %v", got, err)
	}
	got, err = SelectCases(cases, "field|hand")
	if err != nil || len(got) != 2 {
		t.Fatalf("name match: %d %v", len(got), err)
	}
	if _, err := SelectCases(cases, "nothing"); err == nil {
		t.Fatal("no match should be an error")
	}
	if _, err := SelectCases(cases, "("); err == nil {
		t.Fatal("bad regexp should be an error")
	}
}
