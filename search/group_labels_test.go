package search

import (
	"slices"
	"testing"

	"github.com/tabularium-orbis/choros/group"
	"github.com/tabularium-orbis/choros/names"
)

// The generated labels must match what the group and names catalogs give now.
func TestGroupLabelsMatchCatalogs(t *testing.T) {
	var got []group.Code
	for _, entry := range groupLabels {
		got = append(got, entry.code)
		g, ok := group.ByCode(entry.code)
		if !ok {
			t.Errorf("%s: not in the group catalog", entry.code)
			continue
		}
		var want labelSet
		want.add(string(g.Code))
		want.add(g.Name)
		want.add(string(g.Category))
		for _, loc := range names.SupportedLocales() {
			if name, ok := names.Group(g.Code, loc); ok {
				want.add(name)
			}
		}
		if len(entry.labels) != len(want) {
			t.Errorf("%s: %d labels, want %d", g.Code, len(entry.labels), len(want))
		}
		for _, l := range want {
			if !slices.Contains(entry.labels, l) {
				t.Errorf("%s: missing label %+v", g.Code, l)
			}
		}
	}
	if len(got) != len(group.All()) {
		t.Errorf("labels cover %d groups, want %d", len(got), len(group.All()))
	}
}
