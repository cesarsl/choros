package travel

import (
	"net/url"
	"slices"
	"testing"
	"time"
)

func TestPlugUsageEvidence(t *testing.T) {
	for country, entries := range usageEvidence.Get() {
		info, ok := ByCountry(country)
		if !ok || len(entries) == 0 {
			t.Fatalf("missing profile or evidence for %s", country)
		}
		for plug, entry := range entries {
			if !slices.Contains(info.PlugTypes, plug) {
				t.Errorf("unreachable evidence for %s/%s", country, plug)
			}
			if entry.Status != PlugReported && entry.Status != PlugLegacy && entry.Standard == "" {
				t.Errorf("missing standard for %s/%s", country, plug)
			}
			switch entry.Status {
			case PlugMandatory, PlugStandardized, PlugPermitted, PlugLegacy, PlugReported:
			default:
				t.Errorf("invalid status for %s/%s", country, plug)
			}
			u, err := url.Parse(entry.Source)
			if err != nil || u.Scheme != "https" || u.Host == "" || entry.Scope == "" || entry.Authority == "" {
				t.Errorf("incomplete citation for %s/%s", country, plug)
			}
			if _, err := time.Parse(time.DateOnly, entry.VerifiedOn); err != nil {
				t.Errorf("invalid verification date for %s/%s", country, plug)
			}
		}
	}
	for _, info := range All() {
		got := PlugUsages(info.Country)
		if len(got) != len(info.PlugTypes) {
			t.Fatalf("incomplete list for %s", info.Country)
		}
		for i, plug := range info.PlugTypes {
			want, ok := usageEvidence.Get()[info.Country][plug]
			if !ok {
				want.Status = PlugUnknown
			}
			want.Type = plug
			if got[i] != want {
				t.Errorf("unexpected usage for %s/%s: %+v", info.Country, plug, got[i])
			}
		}
	}
}

func TestPlugUsages(t *testing.T) {
	if PlugUsages("ZZ") != nil {
		t.Fatal("unknown country should return nil")
	}
	br := PlugUsages(" br ")
	if len(br) != 2 || br[0].Type != PlugC || br[0].Status != PlugUnknown || br[1].Type != PlugN || br[1].Status != PlugMandatory || br[1].Standard != "ABNT NBR 14136" {
		t.Fatalf("unexpected Brazil profile: %+v", br)
	}
	clear(br)
	if PlugUsages("BR")[1].Status != PlugMandatory {
		t.Fatal("caller mutated evidence")
	}
	za := PlugUsages("ZA")
	if len(za) != 3 || za[1].Status != PlugPermitted || za[2].Status != PlugMandatory {
		t.Fatalf("unexpected South Africa profile: %+v", za)
	}
	dk := PlugUsages("DK")
	for _, p := range []PlugType{PlugE, PlugF, PlugK} {
		if !slices.ContainsFunc(dk, func(u PlugUsage) bool { return u.Type == p && u.Status == PlugStandardized }) {
			t.Errorf("missing Danish standard for %s", p)
		}
	}
}
