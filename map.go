package main

import (
	"context"
	"flag"
	"fmt"

	"github.com/google/subcommands"

	"github.com/chriswilding/imp/internal/save"
)

// revealCmd marks every tile an explorer can prospect as prospected by the
// nation being played.
type revealCmd struct {
	streams
	writeFlags
	country string
}

func (*revealCmd) Name() string     { return "reveal" }
func (*revealCmd) Synopsis() string { return "reveal the minerals hidden on the map" }
func (*revealCmd) Usage() string {
	return `reveal [flags] FILE

Reveal the minerals hidden on the map, as if your explorers had prospected
every hill, mountain, swamp and desert.

`
}

func (c *revealCmd) SetFlags(f *flag.FlagSet) {
	f.StringVar(&c.country, "country", "", "the `nation` being played, if imp cannot tell")
	c.setFlags(f)
}

func (c *revealCmd) Execute(_ context.Context, f *flag.FlagSet, _ ...any) subcommands.ExitStatus {
	return c.execute(f, c.reveal)
}

func (c *revealCmd) reveal(file string) error {
	g, n, m, err := loadMap(file, c.country)
	if err != nil {
		return err
	}
	changed := m.Reveal(n)
	if changed == 0 {
		fmt.Fprintln(c.stdout, n.Name, "has already prospected every hill, mountain, swamp and desert; nothing to change")
		return nil
	}
	path, err := c.write(c.stdout, file, g.Bytes())
	if err != nil {
		return err
	}
	fmt.Fprintf(c.stdout, "Marked %d hill, mountain, swamp and desert tiles as prospected by %s in %s\n", changed, n.Name, path)
	return nil
}

// exploreCmd uncovers the whole map for the nation being played.
type exploreCmd struct {
	streams
	writeFlags
	country string
}

func (*exploreCmd) Name() string     { return "explore" }
func (*exploreCmd) Synopsis() string { return "uncover the whole map" }
func (*exploreCmd) Usage() string {
	return `explore [flags] FILE

Uncover the whole map, land and sea, as if your explorers and ships had been
everywhere.

`
}

func (c *exploreCmd) SetFlags(f *flag.FlagSet) {
	f.StringVar(&c.country, "country", "", "the `nation` being played, if imp cannot tell")
	c.setFlags(f)
}

func (c *exploreCmd) Execute(_ context.Context, f *flag.FlagSet, _ ...any) subcommands.ExitStatus {
	return c.execute(f, c.explore)
}

func (c *exploreCmd) explore(file string) error {
	g, n, m, err := loadMap(file, c.country)
	if err != nil {
		return err
	}
	changed := m.Explore(n)
	if changed == 0 {
		fmt.Fprintln(c.stdout, n.Name, "can already see the whole map; nothing to change")
		return nil
	}
	path, err := c.write(c.stdout, file, g.Bytes())
	if err != nil {
		return err
	}
	fmt.Fprintf(c.stdout, "Uncovered %d tiles for %s in %s\n", changed, n.Name, path)
	return nil
}

// loadMap loads the saved game in path, and returns it with the nation being
// played and the map. country names the nation being played if imp cannot
// tell.
func loadMap(path, country string) (*save.Game, *save.Nation, *save.Map, error) {
	g, err := load(path)
	if err != nil {
		return nil, nil, nil, err
	}
	n, err := played(g, country)
	if err != nil {
		return nil, nil, nil, err
	}
	m, err := g.Map()
	if err != nil {
		return nil, nil, nil, err
	}
	return g, n, m, nil
}
