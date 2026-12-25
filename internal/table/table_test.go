package table

import "testing"

func TestGet(t *testing.T) {
	tbl := Table[string, int]{{Key: "b", Value: 2}, {Key: "d", Value: 4}, {Key: "y", Value: 25}}
	for key, want := range map[string]int{"b": 2, "d": 4, "y": 25} {
		got, ok := tbl.Get(key)
		if !ok || got != want {
			t.Errorf("Get(%q) = (%d, %t), want (%d, true)", key, got, ok, want)
		}
	}
	for _, missing := range []string{"", "a", "c", "z"} {
		if got, ok := tbl.Get(missing); ok || got != 0 {
			t.Errorf("Get(%q) = (%d, %t), want (0, false)", missing, got, ok)
		}
	}
	var empty Table[string, int]
	if got, ok := empty.Get("b"); ok || got != 0 {
		t.Errorf("empty.Get(\"b\") = (%d, %t), want (0, false)", got, ok)
	}
	if allocs := testing.AllocsPerRun(100, func() { _, _ = tbl.Get("d") }); allocs != 0 {
		t.Errorf("Get allocs = %v, want 0", allocs)
	}
}
