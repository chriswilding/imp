package main

import (
	"errors"
	"flag"
	"fmt"
	"io"
	"os"
	"strconv"
	"strings"

	"github.com/chriswilding/imp/go/save"
)

func show(args []string, stdout, stderr io.Writer) error {
	fs := newFlagSet("show", "Show the money and resources in a saved game.", stderr)
	country := fs.String("country", "", "show `NATION` instead of the nation being played")
	file, err := parseFile(fs, args)
	if err != nil {
		return err
	}

	g, err := load(file)
	if err != nil {
		return err
	}
	n, err := nation(g, *country)
	if err != nil {
		return err
	}

	if n.Player {
		fmt.Fprintln(stdout, "Playing as", n.Name)
	} else {
		fmt.Fprintln(stdout, "Nation:", n.Name)
	}
	fmt.Fprintf(stdout, "Money: $%s\n", thousands(n.Money()))
	fmt.Fprintln(stdout, "Resources:")
	for r := range save.NumResources {
		fmt.Fprintf(stdout, "  %-15s %5d   (-%s)\n", r, n.Stock(r), r.Key())
	}
	return nil
}

func set(args []string, stdout, stderr io.Writer) error {
	fs := newFlagSet("set", "Change the money and resources of the nation being played.\nOnly the values named are changed.", stderr)
	country := fs.String("country", "", "the `NATION` being played, if imp cannot tell")
	money := fs.Int("money", 0, fmt.Sprintf("set the money to `amount`, at most %d", save.MaxMoney))
	all := fs.Int("all-resources", 0, fmt.Sprintf("set every resource to `amount`, at most %d; resource flags override it", save.MaxStock))
	var stock [save.NumResources]*int
	for r := range save.NumResources {
		stock[r] = fs.Int(r.Key(), 0, "set the `amount` of "+strings.ToLower(r.String()))
	}
	var out output
	out.register(fs)
	file, err := parseFile(fs, args)
	if err != nil {
		return err
	}

	given := map[string]bool{}
	fs.Visit(func(f *flag.Flag) { given[f.Name] = true })
	changes := map[save.Resource]int{}
	for r := range save.NumResources {
		switch {
		case given[r.Key()]:
			changes[r] = *stock[r]
		case given["all-resources"]:
			changes[r] = *all
		}
	}
	if !given["money"] && len(changes) == 0 {
		return errors.New("nothing to change; give -money, -all-resources or a resource such as -wool")
	}

	g, err := load(file)
	if err != nil {
		return err
	}
	n, err := nation(g, *country)
	if err != nil {
		return err
	}
	if !n.Player {
		return fmt.Errorf("%s is a computer nation; only the nation being played can be changed", n.Name)
	}

	oldMoney := n.Money()
	var old [save.NumResources]int
	for r := range save.NumResources {
		old[r] = n.Stock(r)
	}
	if given["money"] {
		if err := n.SetMoney(*money); err != nil {
			return err
		}
	}
	for r, amount := range changes {
		if err := n.SetStock(r, amount); err != nil {
			return err
		}
	}

	path, err := out.write(file, g.Bytes(), stdout)
	if err != nil {
		return err
	}
	fmt.Fprintf(stdout, "Changed %s in %s:\n", n.Name, path)
	if m := n.Money(); m != oldMoney {
		fmt.Fprintf(stdout, "  Money: $%s -> $%s\n", thousands(oldMoney), thousands(m))
	}
	for r := range save.NumResources {
		if s := n.Stock(r); s != old[r] {
			fmt.Fprintf(stdout, "  %s: %d -> %d\n", r, old[r], s)
		}
	}
	return nil
}

func reveal(args []string, stdout, stderr io.Writer) error {
	fs := newFlagSet("reveal", "Reveal the minerals hidden on the map, as if your explorers had\nprospected every hill, mountain, swamp and desert.", stderr)
	var out output
	out.register(fs)
	file, err := parseFile(fs, args)
	if err != nil {
		return err
	}
	g, n, m, err := loadMap(file)
	if err != nil {
		return err
	}

	changed := m.Reveal(n)
	if changed == 0 {
		fmt.Fprintln(stdout, n.Name, "has already prospected every hill, mountain, swamp and desert; nothing to change")
		return nil
	}
	path, err := out.write(file, g.Bytes(), stdout)
	if err != nil {
		return err
	}
	fmt.Fprintf(stdout, "Marked %d hill, mountain, swamp and desert tiles as prospected by %s in %s\n", changed, n.Name, path)
	return nil
}

func explore(args []string, stdout, stderr io.Writer) error {
	fs := newFlagSet("explore", "Uncover the whole map, land and sea, as if your explorers and ships\nhad been everywhere.", stderr)
	var out output
	out.register(fs)
	file, err := parseFile(fs, args)
	if err != nil {
		return err
	}
	g, n, m, err := loadMap(file)
	if err != nil {
		return err
	}

	changed := m.Explore(n)
	if changed == 0 {
		fmt.Fprintln(stdout, n.Name, "can already see the whole map; nothing to change")
		return nil
	}
	path, err := out.write(file, g.Bytes(), stdout)
	if err != nil {
		return err
	}
	fmt.Fprintf(stdout, "Uncovered %d tiles for %s in %s\n", changed, n.Name, path)
	return nil
}

// loadMap loads the game in path, with the nation being played and the map.
func loadMap(path string) (*save.Game, *save.Nation, *save.Map, error) {
	g, err := load(path)
	if err != nil {
		return nil, nil, nil, err
	}
	n, err := nation(g, "")
	if err != nil {
		return nil, nil, nil, err
	}
	m, err := g.Map()
	if err != nil {
		return nil, nil, nil, err
	}
	return g, n, m, nil
}

func load(path string) (*save.Game, error) {
	data, err := os.ReadFile(path)
	if err != nil {
		return nil, err
	}
	g, err := save.Parse(data)
	if err != nil {
		return nil, fmt.Errorf("%s: %w", path, err)
	}
	return g, nil
}

// nation returns the nation called name, or the nation being played if name
// is empty.
func nation(g *save.Game, name string) (*save.Nation, error) {
	if name == "" {
		n, err := g.Player()
		if errors.Is(err, save.ErrNoPlayer) {
			return nil, fmt.Errorf("%w; name it with -country", err)
		}
		return n, err
	}
	return g.Nation(name)
}

// thousands formats n with commas between groups of three digits.
func thousands(n int) string {
	s := strconv.Itoa(n)
	for i := len(s) - 3; i > 0; i -= 3 {
		s = s[:i] + "," + s[i:]
	}
	return s
}
