package app_test

import (
	"errors"
	"testing"
	"time"

	"github.com/tsvsheet/isnow.go/internal/app"
	"github.com/tsvsheet/isnow.go/internal/constants"
)

func TestZone_Location(t *testing.T) {
	if loc, err := app.Zone("").Location(); err != nil || loc != time.Local {
		t.Fatalf("the empty zone = %v, %v", loc, err)
	}
	if loc, err := app.Zone("America/New_York").Location(); err != nil || loc.String() != "America/New_York" {
		t.Fatalf("New York = %v, %v", loc, err)
	}
	if _, err := app.Zone("Bogus/Zone").Location(); !errors.Is(err, constants.ErrBadZone) {
		t.Fatalf("an unknown zone = %v", err)
	}
}

func TestInstant_In(t *testing.T) {
	zone := time.FixedZone("east", 3600)
	noon := time.Date(2026, 7, 14, 12, 0, 0, 0, zone)
	for text, want := range map[app.Instant]time.Time{
		"2026-07-14T12:00:00Z":      noon.Add(time.Hour),
		"2026-07-14T12:00:00+01:00": noon,
		"2026-07-14T12:00:00":       noon,
		"2026-07-14 12:00:00":       noon,
		"2026-07-14":                noon.Add(-12 * time.Hour),
	} {
		if got, err := text.In(zone); err != nil || !got.Equal(want) {
			t.Errorf("%q = %v, %v; want %v", text, got, err, want)
		}
	}
	for _, text := range []app.Instant{"", "noon", "2026-13-01", "2026-07-14T25:00:00Z"} {
		if _, err := text.In(zone); !errors.Is(err, constants.ErrBadTime) {
			t.Errorf("%q = %v, want ErrBadTime", text, err)
		}
	}
}
