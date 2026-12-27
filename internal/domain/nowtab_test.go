package domain_test

import (
	"errors"
	"strings"
	"testing"

	isnow "github.com/tsvsheet/go-isnow"

	"github.com/tsvsheet/isnow.go/internal/constants"
	"github.com/tsvsheet/isnow.go/internal/domain"
)

func TestNowtab_Entries(t *testing.T) {
	entries, err := domain.Nowtab(strings.Join([]string{
		"# nowtab",
		"",
		"/1 0            ./monthly-invoice",
		"*/*/* F 17:00   ./weekly-backup --to  disk",
		"\t::+[9] >=6 <=18 \t./poll\tnow\r",
		"  # indented comment",
		"6\ttrue",
	}, "\n")).Entries()
	if err != nil {
		t.Fatal(err)
	}
	got := make([]string, len(entries))
	for i, e := range entries {
		got[i] = strings.Join(append([]string{e.Pattern.Canonical(), string(e.Program)}, e.Args...), "|")
	}
	want := []string{
		"*/*/01 * 00:00:00|./monthly-invoice",
		"*/*/* Friday 17:00:00|./weekly-backup|--to|disk",
		parse(t, "::+[9] >=6 <=18").Canonical() + "|./poll|now",
		"*/*/* * 06:00:00|true",
	}
	if strings.Join(got, "\n") != strings.Join(want, "\n") {
		t.Fatalf("got\n%s\nwant\n%s", strings.Join(got, "\n"), strings.Join(want, "\n"))
	}
}

func TestNowtab_Entries_errors(t *testing.T) {
	for text, want := range map[domain.Nowtab][]error{
		"":                     {constants.ErrMissingCommand},
		"# only a comment\n":   {constants.ErrMissingCommand},
		"6\n":                  {constants.ErrTab, constants.ErrMissingCommand},
		"/1 0 ./one-space\n":   {constants.ErrTab, constants.ErrMissingCommand},
		"25  backup\n":         {constants.ErrTab, isnow.ErrRange},
		"6  true\nbogus  true": {constants.ErrTab, isnow.ErrSymbol},
	} {
		_, err := text.Entries()
		for _, sentinel := range want {
			if !errors.Is(err, sentinel) {
				t.Errorf("%q = %v, want %v", text, err, sentinel)
			}
		}
	}
}

// Each line gives one entry or the tab gives an error, and no text ends the program.
func FuzzNowtab_Entries(f *testing.F) {
	f.Add("6  true\n# c\n\n/1 0\tx y")
	f.Add("  ")
	f.Add("\t\t6")
	f.Fuzz(func(t *testing.T, text string) {
		entries, err := domain.Nowtab(text).Entries()
		if (err == nil) == (len(entries) == 0) {
			t.Fatalf("%d entries, err = %v", len(entries), err)
		}
		for _, e := range entries {
			if e.Program == "" {
				t.Fatalf("an entry of %q has no program", text)
			}
		}
	})
}
