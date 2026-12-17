package main

import (
	"context"
	"errors"
	"flag"
	"fmt"
	"strconv"
	"strings"

	"github.com/google/subcommands"

	"github.com/chriswilding/imp/internal/save"
)

// showCmd prints the money and resources of a nation.
type showCmd struct {
	streams
	country string
}

func (*showCmd) Name() string     { return "show" }
func (*showCmd) Synopsis() string { return "show the money and resources in a saved game" }
func (*showCmd) Usage() string {
	return `show [-country NATION] FILE

Show the money and resources of the nation being played, or of another
great power.

`
}

func (c *showCmd) SetFlags(f *flag.FlagSet) {
	f.StringVar(&c.country, "country", "", "show `nation` instead of the nation being played")
}

func (c *showCmd) Execute(_ context.Context, f *flag.FlagSet, _ ...any) subcommands.ExitStatus {
	return c.execute(f, c.show)
}

func (c *showCmd) show(file string) error {
	g, err := load(file)
	if err != nil {
		return err
	}
	n, err := nation(g, c.country)
	if err != nil {
		return err
	}

	if n.Player {
		fmt.Fprintln(c.stdout, "Playing as", n.Name)
	} else {
		fmt.Fprintln(c.stdout, "Nation:", n.Name)
	}
	fmt.Fprintf(c.stdout, "Money: $%s\n", thousands(n.Money()))
	fmt.Fprintln(c.stdout, "Resources:")
	for r := range save.NumResources {
		fmt.Fprintf(c.stdout, "  %-15s %5d   (-%s)\n", r, n.Stock(r), flagName(r))
	}
	return nil
}

// nation returns the nation called name, or the nation being played if name
// is empty.
func nation(g *save.Game, name string) (*save.Nation, error) {
	if name != "" {
		return g.Nation(name)
	}
	n, err := g.Player()
	if errors.Is(err, save.ErrNoPlayer) {
		return nil, fmt.Errorf("%w; name it with -country", err)
	}
	return n, err
}

// flagName returns the name of the flag that sets r, such as "iron_ore".
func flagName(r save.Resource) string {
	return strings.ReplaceAll(strings.ToLower(r.String()), " ", "_")
}

// thousands formats n with commas between groups of three digits.
func thousands(n int) string {
	s := strconv.Itoa(n)
	for i := len(s) - 3; i > 0; i -= 3 {
		s = s[:i] + "," + s[i:]
	}
	return s
}
