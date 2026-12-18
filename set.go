package main

import (
	"context"
	"errors"
	"flag"
	"fmt"
	"strings"

	"github.com/google/subcommands"

	"github.com/chriswilding/imp/internal/save"
)

// setCmd changes the money and resources of the nation being played.
type setCmd struct {
	streams
	writeFlags
	country      string
	money        int
	allResources int
	stock        [save.NumResources]int

	given map[string]bool // the flags given on the command line
}

func (*setCmd) Name() string     { return "set" }
func (*setCmd) Synopsis() string { return "change the money and resources in a saved game" }
func (*setCmd) Usage() string {
	return `set [flags] FILE

Change the money and resources of the nation being played. Only the values
named are changed.

`
}

func (c *setCmd) SetFlags(f *flag.FlagSet) {
	f.StringVar(&c.country, "country", "", "the `nation` being played, if imp cannot tell")
	f.IntVar(&c.money, "money", 0, fmt.Sprintf("set the money to `amount`, at most %d", save.MaxMoney))
	f.IntVar(&c.allResources, "all_resources", 0, fmt.Sprintf("set every resource to `amount`, at most %d; resource flags override it", save.MaxStock))
	for r := range save.NumResources {
		f.IntVar(&c.stock[r], flagName(r), 0, "set the `amount` of "+strings.ToLower(r.String()))
	}
	c.setFlags(f)
}

func (c *setCmd) Execute(_ context.Context, f *flag.FlagSet, _ ...any) subcommands.ExitStatus {
	c.given = map[string]bool{}
	f.Visit(func(fl *flag.Flag) { c.given[fl.Name] = true })
	return c.execute(f, c.set)
}

func (c *setCmd) set(file string) error {
	// Work out and check every change before reading the save, so that a
	// bad value is reported the same way every time and nothing is read
	// for nothing.
	var (
		stock    [save.NumResources]int
		changes  [save.NumResources]bool
		changing = c.given["money"]
	)
	if c.given["money"] {
		if err := save.CheckMoney(c.money); err != nil {
			return err
		}
	}
	for r := range save.NumResources {
		switch {
		case c.given[flagName(r)]:
			stock[r], changes[r] = c.stock[r], true
		case c.given["all_resources"]:
			stock[r], changes[r] = c.allResources, true
		default:
			continue
		}
		if err := save.CheckStock(r, stock[r]); err != nil {
			return err
		}
		changing = true
	}
	if !changing {
		return errors.New("nothing to change; give -money, -all_resources or a resource such as -wool")
	}

	g, err := load(file)
	if err != nil {
		return err
	}
	n, err := played(g, c.country)
	if err != nil {
		return err
	}

	oldMoney := n.Money()
	var oldStock [save.NumResources]int
	for r := range save.NumResources {
		oldStock[r] = n.Stock(r)
	}
	if c.given["money"] {
		if err := n.SetMoney(c.money); err != nil {
			return err
		}
	}
	for r := range save.NumResources {
		if !changes[r] {
			continue
		}
		if err := n.SetStock(r, stock[r]); err != nil {
			return err
		}
	}

	path, err := c.write(c.stdout, file, g.Bytes())
	if err != nil {
		return err
	}
	fmt.Fprintf(c.stdout, "Changed %s in %s:\n", n.Name, path)
	if money := n.Money(); money != oldMoney {
		fmt.Fprintf(c.stdout, "  Money: $%s -> $%s\n", thousands(oldMoney), thousands(money))
	}
	for r := range save.NumResources {
		if s := n.Stock(r); s != oldStock[r] {
			fmt.Fprintf(c.stdout, "  %s: %d -> %d\n", r, oldStock[r], s)
		}
	}
	return nil
}
