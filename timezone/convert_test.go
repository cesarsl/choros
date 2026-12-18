package timezone_test

import (
	"testing"
	"time"
	_ "time/tzdata"

	"github.com/cesarsl/choros/timezone"
)

func TestTransition(t *testing.T) {
	transition := time.Date(2024, 3, 10, 7, 0, 0, 0, time.UTC)
	for _, tc := range []struct {
		instant time.Time
		offset  time.Duration
		dst     bool
		hour    int
	}{
		{transition.Add(-time.Second), -5 * time.Hour, false, 1},
		{transition, -4 * time.Hour, true, 3},
	} {
		local, err := timezone.Convert(tc.instant, "US/Eastern")
		if err != nil || !local.Equal(tc.instant) || local.Hour() != tc.hour || local.Location().String() != "America/New_York" {
			t.Fatalf("Convert: %v %v", local, err)
		}
		offset, err := timezone.OffsetAt("America/New_York", tc.instant)
		if err != nil || offset != tc.offset {
			t.Errorf("OffsetAt: %v %v", offset, err)
		}
		dst, err := timezone.IsDST("US/Eastern", tc.instant)
		if err != nil || dst != tc.dst {
			t.Errorf("IsDST: %v %v", dst, err)
		}
	}
}

func TestZoneConversion(t *testing.T) {
	start := time.Date(2024, 1, 1, 22, 30, 0, 123, time.UTC)
	local, err := timezone.Convert(start, "Asia/Calcutta")
	if err != nil || local.Day() != 2 || local.Hour() != 4 || !local.Equal(start) {
		t.Fatal(local, err)
	}
	if offset, err := timezone.OffsetAt("Asia/Kolkata", start); err != nil || offset != 330*time.Minute {
		t.Fatal(offset, err)
	}
	for _, id := range []string{"UTC", "Etc/UTC"} {
		if got, err := timezone.Convert(local, id); err != nil || got != start {
			t.Fatal(got, err)
		}
	}
	for _, id := range []string{"", "Local", "Unknown/Zone"} {
		if _, err := timezone.Convert(start, id); err == nil {
			t.Errorf("Convert accepted %q", id)
		}
		if _, err := timezone.OffsetAt(id, start); err == nil {
			t.Errorf("OffsetAt accepted %q", id)
		}
		if _, err := timezone.IsDST(id, start); err == nil {
			t.Errorf("IsDST accepted %q", id)
		}
	}
}
