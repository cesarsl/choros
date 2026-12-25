package main

import "testing"

func TestFeedCalendarRegistry(t *testing.T) {
	seen := map[string]bool{}
	for _, spec := range feedCalendars {
		if seen[spec.country] {
			t.Errorf("duplicate feed calendar country %q", spec.country)
		}
		seen[spec.country] = true
		source, ok := calendarSources[spec.manifestSource]
		if !ok || source.country != spec.country {
			t.Errorf("feed calendar %q has invalid manifest source %q", spec.country, spec.manifestSource)
		}
		if spec.parse == nil {
			t.Errorf("feed calendar %q has no parser", spec.country)
		}
	}
}

func TestReviewedCountryRegistry(t *testing.T) {
	seen := map[string]bool{}
	covered := map[string]bool{}
	for _, source := range reviewedSources {
		covered[source.country] = true
	}
	for _, spec := range reviewedCountries {
		if seen[spec.country] {
			t.Errorf("duplicate reviewed country %q", spec.country)
		}
		seen[spec.country] = true
		if spec.build == nil {
			t.Errorf("reviewed country %q has no builder", spec.country)
		}
		if !covered[spec.country] {
			t.Errorf("reviewed country %q has no reviewed source", spec.country)
		}
	}
}

func TestUpstreamSourceRegistry(t *testing.T) {
	seen := map[string]bool{}
	for _, spec := range upstreamSourceSpecs {
		if seen[spec.name] {
			t.Errorf("duplicate upstream source %q", spec.name)
		}
		seen[spec.name] = true
		if spec.namesOnly && !spec.separate {
			t.Errorf("names-only source %q is not fetched separately", spec.name)
		}
		if spec.url == nil || spec.url(defaultISOCodesRef, defaultCLDRRef, defaultLibphonenumberRef, defaultTZRef) == "" {
			t.Errorf("upstream source %q has no URL", spec.name)
		}
	}
}
