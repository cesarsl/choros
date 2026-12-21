package timezone_test

import (
	"errors"
	"testing"
	"time"
	_ "time/tzdata"

	"github.com/tabularium-orbis/choros/timezone"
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
		local, err := timezone.Convert("US/Eastern", tc.instant)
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
	local, err := timezone.Convert("Asia/Calcutta", start)
	if err != nil || local.Day() != 2 || local.Hour() != 4 || !local.Equal(start) {
		t.Fatal(local, err)
	}
	if offset, err := timezone.OffsetAt("Asia/Kolkata", start); err != nil || offset != 330*time.Minute {
		t.Fatal(offset, err)
	}
	for _, id := range []string{"UTC", "utc", "Etc/UTC", "etc/utc"} {
		if got, err := timezone.Convert(id, local); err != nil || got != start {
			t.Fatal(got, err)
		}
	}
	if got, err := timezone.Convert("us/eastern", start); err != nil || got.Location().String() != "America/New_York" {
		t.Fatalf("Convert(us/eastern) = (%v, %v)", got, err)
	}
	for _, id := range []string{"", "Local", "Unknown/Zone"} {
		if _, err := timezone.Convert(id, start); !errors.Is(err, timezone.ErrUnknownZone) {
			t.Errorf("Convert(%q) err = %v, want ErrUnknownZone", id, err)
		}
		if _, err := timezone.OffsetAt(id, start); !errors.Is(err, timezone.ErrUnknownZone) {
			t.Errorf("OffsetAt(%q) err = %v, want ErrUnknownZone", id, err)
		}
		if _, err := timezone.IsDST(id, start); !errors.Is(err, timezone.ErrUnknownZone) {
			t.Errorf("IsDST(%q) err = %v, want ErrUnknownZone", id, err)
		}
	}
}
