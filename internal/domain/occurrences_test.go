package domain_test

import (
	"context"
	"errors"
	"slices"
	"testing"
	"time"

	isnow "github.com/tsvsheet/go-isnow"

	"github.com/tsvsheet/isnow.go/internal/domain"
)

// parse returns a pattern that the test needs to be valid.
func parse(t *testing.T, text isnow.PatternText) isnow.Pattern {
	t.Helper()
	p, err := isnow.Parse(text)
	if err != nil {
		t.Fatalf("Parse(%q) = %v", text, err)
	}
	return p
}

// days returns the day and the hour of each occurrence of a walk.
func days(t *testing.T, w domain.Walk) []string {
	t.Helper()
	got := []string{}
	for at, err := range w.Occurrences(t.Context()) {
		if err != nil {
			t.Fatal(err)
		}
		got = append(got, at.Format("01-02 15"))
	}
	return got
}

func TestWalk_Occurrences(t *testing.T) {
	from := time.Date(2026, 7, 14, 7, 0, 0, 0, time.UTC)
	for name, c := range map[string]struct {
		search  domain.Search
		pattern isnow.PatternText
		want    []string
		count   uint
	}{
		"next":          {domain.Next, "6", []string{"07-15 06", "07-16 06"}, 2},
		"prev":          {domain.Prev, "6", []string{"07-14 06", "07-13 06"}, 2},
		"strictly next": {domain.Next, "7", []string{"07-15 07"}, 1},
		"none":          {domain.Next, "6", []string{}, 0},
		"the last one":  {domain.Next, "2026/7/15-16 6", []string{"07-15 06", "07-16 06"}, 9},
	} {
		t.Run(name, func(t *testing.T) {
			got := days(t, domain.Walk{Search: c.search, Pattern: parse(t, c.pattern), From: from, Count: c.count})
			if !slices.Equal(got, c.want) {
				t.Fatalf("got %v, want %v", got, c.want)
			}
		})
	}
}

// The caller can stop a walk. A large count does not use memory.
func TestWalk_Occurrences_stops(t *testing.T) {
	walk := domain.Walk{Search: domain.Next, Pattern: parse(t, "*"), From: time.Now(), Count: 1 << 62}
	seen := 0
	for _, err := range walk.Occurrences(t.Context()) {
		if err != nil {
			t.Fatal(err)
		}
		if seen++; seen == 3 {
			break
		}
	}
	if seen != 3 {
		t.Fatalf("saw %d occurrences, want 3", seen)
	}
}

func TestWalk_Occurrences_error(t *testing.T) {
	ctx, cancel := context.WithCancel(t.Context())
	cancel()
	walk := domain.Walk{Search: domain.Next, Pattern: parse(t, "6"), From: time.Now(), Count: 5}
	yields := 0
	for _, err := range walk.Occurrences(ctx) {
		yields++
		if !errors.Is(err, context.Canceled) {
			t.Fatalf("err = %v", err)
		}
	}
	if yields != 1 {
		t.Fatalf("%d yields, want 1", yields)
	}
}
