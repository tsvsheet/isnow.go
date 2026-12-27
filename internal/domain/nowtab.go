package domain

import (
	"regexp"
	"strings"

	isnow "github.com/tsvsheet/go-isnow"

	"github.com/tsvsheet/isnow.go/internal/app"
	"github.com/tsvsheet/isnow.go/internal/constants"
)

// Nowtab is the text of a nowtab. A nowtab is a list of schedules, as a crontab is.
type Nowtab string

// tabLine is one line of a nowtab.
type tabLine string

// Entries returns the entries of a nowtab.
//
// Contract:
//   - N1: each line is a pattern and a command. A tab or two spaces separate them, so
//     a pattern can contain single spaces.
//   - N2: spaces and tabs separate the arguments of the command. There are no quotes.
//   - N3: an empty line, and a line that starts with "#", is not an entry.
//   - N4: the error of any other line is [constants.ErrTab], with its number.
//   - N5: a nowtab without entries is [constants.ErrMissingCommand].
func (n Nowtab) Entries() ([]Entry, error) {
	var entries []Entry
	number := 0
	for line := range strings.Lines(string(n)) {
		number++
		line = strings.TrimSpace(line)
		if line == "" || strings.HasPrefix(line, "#") {
			continue
		}
		entry, err := tabLine(line).entry()
		if err != nil {
			return nil, constants.ErrTab.With(err, "line", number)
		}
		entries = append(entries, entry)
	}
	if len(entries) == 0 {
		return nil, constants.ErrMissingCommand
	}
	return entries, nil
}

// entry returns the entry of a line.
func (l tabLine) entry() (Entry, error) {
	gap := regexp.MustCompile(`\t|  `).FindStringIndex(string(l))
	if gap == nil {
		return Entry{}, constants.ErrMissingCommand.With(nil, "put a tab or two spaces before the command")
	}
	pattern, err := isnow.Parse(isnow.PatternText(l[:gap[0]]))
	if err != nil {
		return Entry{}, err
	}
	command := strings.Fields(string(l[gap[1]:]))
	return Entry{Pattern: pattern, Program: app.Program(command[0]), Args: command[1:]}, nil
}
