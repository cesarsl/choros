package main

import "testing"

func TestAddEnglishGroupNames(t *testing.T) {
	byLocale := map[string]map[string]string{
		"en": {"EU": "CLDR name"},
		"pt": {"EU": "União Europeia"},
	}
	addEnglishGroupNames(byLocale)
	if got := byLocale["en"]["EU"]; got != "CLDR name" {
		t.Errorf("EU = %q, want the CLDR name to take precedence", got)
	}
	for _, g := range curatedGroups {
		if byLocale["en"][g.Code] == "" {
			t.Errorf("%s: missing English name", g.Code)
		}
	}
	if len(byLocale["pt"]) != 1 {
		t.Errorf("pt gained English names: %v", byLocale["pt"])
	}
}
