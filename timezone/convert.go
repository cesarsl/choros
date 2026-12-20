package timezone

import (
	"errors"
	"fmt"
	"strings"
	"time"
)

// ErrUnknownZone indicates that a timezone identifier is not a recognized
// canonical IANA zone, legacy alias, or UTC.
var ErrUnknownZone = errors.New("timezone: unknown zone")

// Convert returns the same instant in a canonical zone, legacy alias or UTC
// (case-insensitive). It uses the timezone rules available to time.LoadLocation.
// Unrecognized zone identifiers wrap ErrUnknownZone.
func Convert(id string, t time.Time) (time.Time, error) {
	trimmed := strings.TrimSpace(id)
	if strings.EqualFold(trimmed, "UTC") || strings.EqualFold(trimmed, "Etc/UTC") {
		return t.UTC(), nil
	}
	canonical, ok := Canonical(trimmed)
	if !ok {
		return time.Time{}, fmt.Errorf("%w %q", ErrUnknownZone, id)
	}
	loc, err := canonical.LoadLocation()
	if err != nil {
		return time.Time{}, err
	}
	return t.In(loc), nil
}

// OffsetAt returns the zone's signed offset east of UTC at instant t.
func OffsetAt(id string, t time.Time) (time.Duration, error) {
	local, err := Convert(id, t)
	if err != nil {
		return 0, err
	}
	_, seconds := local.Zone()
	return time.Duration(seconds) * time.Second, nil
}

// IsDST reports whether daylight saving time is in effect in id at instant t.
func IsDST(id string, t time.Time) (bool, error) {
	local, err := Convert(id, t)
	if err != nil {
		return false, err
	}
	return local.IsDST(), nil
}
