package app_test

import (
	"testing"
	"time"

	"github.com/tsvsheet/isnow.go/internal/app"
)

func TestClock_In(t *testing.T) {
	noon := time.Date(2026, 7, 14, 12, 0, 0, 0, time.UTC)
	zone := time.FixedZone("east", 3600)
	got := app.Clock(func() time.Time { return noon }).In(zone)()
	if !got.Equal(noon) || got.Location() != zone {
		t.Fatalf("In = %v, want %v in %v", got, noon, zone)
	}
}
