package command

import (
	"strings"
	"time"

	isnow "github.com/tsvsheet/go-isnow"
	"github.com/urfave/cli/v3"

	"github.com/tsvsheet/isnow.go/internal/app"
	"github.com/tsvsheet/isnow.go/internal/constants"
)

// argIsnow names the pattern argument in the help.
const argIsnow = "<isnow>"

// flagTZ is the name of the zone flag. Each subcommand has the zone flag of the root.
const flagTZ = "tz"

// flagName is the name of a flag.
type flagName = string

// tzFlag returns the zone flag.
func tzFlag() cli.Flag {
	return &cli.StringFlag{
		Name: flagTZ, Value: "", Sources: cli.EnvVars("ISNOW_TZ"),
		Usage: "evaluation time zone (IANA name); default local",
	}
}

// pattern returns the pattern of a command that has one argument.
func pattern(c *cli.Command) (isnow.Pattern, error) {
	if c.Args().Len() != 1 {
		return isnow.Pattern{}, constants.ErrArguments.With(nil,
			"one isnow argument is required; put quotes around an isnow with spaces")
	}
	return isnow.Parse(isnow.PatternText(c.Args().First()))
}

// inZone returns the runtime with its clock in the zone of the zone flag.
func inZone(env app.Env, c *cli.Command) (app.Env, error) {
	zone, err := app.Zone(c.String(flagTZ)).Location()
	if err != nil {
		return app.Env{}, err
	}
	env.Now = env.Now.In(zone)
	return env, nil
}

// instant returns the instant of a flag in the zone of the zone flag. If the flag is
// not set, it is the current instant.
func instant(env app.Env, c *cli.Command, name flagName) (time.Time, error) {
	env, err := inZone(env, c)
	if err != nil {
		return time.Time{}, err
	}
	now := env.Now()
	if c.String(name) == "" {
		return now, nil
	}
	return app.Instant(c.String(name)).In(now.Location())
}

// unexpected returns the error of a command that takes no arguments.
func unexpected(args cli.Args) error {
	return constants.ErrArguments.With(nil, "unexpected", args.First())
}

// fieldFlag returns the flag of one field of the builder.
func fieldFlag(name flagName) cli.Flag {
	return &cli.StringFlag{
		Name: name, Value: "", Sources: cli.EnvVars("ISNOW_" + strings.ToUpper(name)),
		Usage: "field-algebra text for " + name,
	}
}
