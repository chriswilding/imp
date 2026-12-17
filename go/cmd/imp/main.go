// Command imp is an Imperialism 2 saved game editor.
//
// It can show and change the money and resources of the nation you are
// playing in a saved game, reveal the minerals on the map, and uncover the
// whole map.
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

const usage = `Imp is an Imperialism 2 saved game editor.

Usage:
  imp show FILE [--country NATION]
  imp set FILE [options]
  imp reveal FILE [--output PATH] [--no-backup]
  imp explore FILE [--output PATH] [--no-backup]

Commands:
  show     Show the money and resources in a saved game.
  set      Change the money and resources in a saved game.
  reveal   Reveal the minerals hidden on the map, as if your explorers had
           prospected every hill, mountain, swamp and desert.
  explore  Uncover the whole map, land and sea, as if your explorers and
           ships had been everywhere.

Run "imp COMMAND --help" for the options of a command.
`

func main() {
	if err := run(os.Args[1:], os.Stdout, os.Stderr); err != nil {
		if errors.Is(err, flag.ErrHelp) {
			return
		}
		fmt.Fprintf(os.Stderr, "imp: %v\n", err)
		os.Exit(1)
	}
}

// run carries out one command. It returns flag.ErrHelp once help has been
// printed.
func run(args []string, stdout, stderr io.Writer) error {
	if len(args) == 0 {
		fmt.Fprint(stderr, usage)
		return errors.New("no command given")
	}
	cmd, rest := args[0], args[1:]
	switch cmd {
	case "show":
		return show(rest, stdout, stderr)
	case "set":
		return set(rest, stdout, stderr)
	case "reveal":
		return reveal(rest, stdout, stderr)
	case "explore":
		return explore(rest, stdout, stderr)
	case "help", "-h", "-help", "--help":
		fmt.Fprint(stdout, usage)
		return flag.ErrHelp
	default:
		fmt.Fprint(stderr, usage)
		return fmt.Errorf("unknown command %q", cmd)
	}
}

// outputFlags are the flags of the commands that change a save.
type outputFlags struct {
	output   string
	noBackup bool
}

func (o *outputFlags) register(fs *flag.FlagSet) {
	fs.StringVar(&o.output, "output", "", "write the changed game to `PATH` instead of changing FILE")
	fs.StringVar(&o.output, "o", "", "short for --output `PATH`")
	fs.BoolVar(&o.noBackup, "no-backup", false, "do not copy the original to FILE.bak before changing it in place")
}

func newFlagSet(name, summary string, stderr io.Writer) *flag.FlagSet {
	fs := flag.NewFlagSet(name, flag.ContinueOnError)
	fs.SetOutput(stderr)
	fs.Usage = func() {
		w := fs.Output()
		fmt.Fprintf(w, "%s\n\nUsage: imp %s FILE [options]\n\nOptions:\n", summary, name)
		fs.VisitAll(func(f *flag.Flag) {
			value, help := flag.UnquoteUsage(f)
			if value == "value" {
				value = "AMOUNT"
			}
			dashes := "--"
			if len(f.Name) == 1 {
				dashes = "-"
			}
			fmt.Fprintf(w, "  %s\n      %s\n", strings.TrimSpace(dashes+f.Name+" "+value), help)
		})
	}
	return fs
}

// parse parses args, which may mix flags and positional arguments in any
// order, and returns the one positional argument: the saved game.
func parse(fs *flag.FlagSet, args []string) (string, error) {
	var positional []string
	for {
		if err := fs.Parse(args); err != nil {
			return "", err
		}
		args = fs.Args()
		if len(args) == 0 {
			break
		}
		positional = append(positional, args[0])
		args = args[1:]
	}
	switch len(positional) {
	case 0:
		fs.Usage()
		return "", errors.New("no saved game given; name one such as slot0.imp")
	case 1:
		return positional[0], nil
	default:
		return "", fmt.Errorf("only one saved game can be named, not %d", len(positional))
	}
}

func show(args []string, stdout, stderr io.Writer) error {
	fs := newFlagSet("show", "Show the money and resources in a saved game.", stderr)
	country := fs.String("country", "", "the `NATION` to show; defaults to the nation you are playing")
	file, err := parse(fs, args)
	if err != nil {
		return err
	}
	s, err := load(file)
	if err != nil {
		return err
	}
	nation, err := pick(s, *country)
	if err != nil {
		return err
	}
	layout, err := s.Layout(nation)
	if err != nil {
		return err
	}
	who := "Nation:"
	if nation.IsPlayer {
		who = "Playing as"
	}
	fmt.Fprintf(stdout, "%s %s\n", who, nation.Name)
	fmt.Fprintf(stdout, "Money: $%s\n", thousands(s.Money(layout)))
	fmt.Fprintln(stdout, "Resources:")
	amounts := s.Resources(layout)
	for i, r := range save.Resources {
		fmt.Fprintf(stdout, "  %-15s %5d   (--%s)\n", r.Label, amounts[i], r.Key)
	}
	return nil
}

// optionalAmount is a flag that remembers whether it was given.
type optionalAmount[T uint16 | uint32] struct {
	set   bool
	value T
	max   T
}

func (a *optionalAmount[T]) String() string {
	if a == nil || !a.set {
		return ""
	}
	return strconv.FormatUint(uint64(a.value), 10)
}

func (a *optionalAmount[T]) Set(s string) error {
	n, err := strconv.ParseUint(strings.ReplaceAll(s, ",", ""), 10, 64)
	if err != nil || n > uint64(a.max) {
		return fmt.Errorf("%q is not a whole number from 0 to %d", s, a.max)
	}
	a.value, a.set = T(n), true
	return nil
}

func set(args []string, stdout, stderr io.Writer) error {
	fs := newFlagSet("set", `Change the money and resources in a saved game.

Only the values you name are changed. Unless --output is given, the file is
changed in place and the original is first copied to FILE.bak.`, stderr)
	country := fs.String("country", "", "the `NATION` to change; defaults to the nation you are playing, the only one that can be changed")
	var out outputFlags
	out.register(fs)
	money := &optionalAmount[uint32]{max: save.MaxMoney}
	fs.Var(money, "money", fmt.Sprintf("the amount of money, up to %d", save.MaxMoney))
	all := &optionalAmount[uint16]{max: save.MaxResource}
	fs.Var(all, "all-resources", fmt.Sprintf("set every resource to this amount, up to %d; named resources override it", save.MaxResource))
	var resources [save.ResourceCount]*optionalAmount[uint16]
	for i, r := range save.Resources {
		resources[i] = &optionalAmount[uint16]{max: save.MaxResource}
		fs.Var(resources[i], r.Key, "the amount of "+strings.ToLower(r.Label))
	}
	file, err := parse(fs, args)
	if err != nil {
		return err
	}

	changes := [save.ResourceCount]*uint16{}
	changing := money.set
	for i, r := range resources {
		switch {
		case r.set:
			changes[i] = &r.value
		case all.set:
			changes[i] = &all.value
		}
		changing = changing || changes[i] != nil
	}
	if !changing {
		return errors.New("nothing to change; give --money, --all-resources or a resource such as --wool")
	}

	s, err := load(file)
	if err != nil {
		return err
	}
	nation, err := pick(s, *country)
	if err != nil {
		return err
	}
	if !nation.IsPlayer {
		return fmt.Errorf("%s is a computer nation; only the nation you are playing can be changed", nation.Name)
	}
	layout, err := s.Layout(nation)
	if err != nil {
		return err
	}
	beforeMoney := s.Money(layout)
	before := s.Resources(layout)

	if money.set {
		if err := s.SetMoney(layout, money.value); err != nil {
			return err
		}
	}
	for i, amount := range changes {
		if amount != nil {
			if err := s.SetResource(layout, i, *amount); err != nil {
				return err
			}
		}
	}

	written, err := writeSave(file, out, s.Bytes(), stdout)
	if err != nil {
		return err
	}

	fmt.Fprintf(stdout, "Changed %s in %s:\n", nation.Name, written)
	if afterMoney := s.Money(layout); afterMoney != beforeMoney {
		fmt.Fprintf(stdout, "  Money: $%s -> $%s\n", thousands(beforeMoney), thousands(afterMoney))
	}
	after := s.Resources(layout)
	for i, r := range save.Resources {
		if before[i] != after[i] {
			fmt.Fprintf(stdout, "  %s: %d -> %d\n", r.Label, before[i], after[i])
		}
	}
	return nil
}

func reveal(args []string, stdout, stderr io.Writer) error {
	fs := newFlagSet("reveal", `Reveal the minerals hidden on the map, as if your explorers had prospected
every hill, mountain, swamp and desert.

Unless --output is given, the file is changed in place and the original is
first copied to FILE.bak.`, stderr)
	var out outputFlags
	out.register(fs)
	file, err := parse(fs, args)
	if err != nil {
		return err
	}
	s, err := load(file)
	if err != nil {
		return err
	}
	nation, err := s.Player()
	if err != nil {
		return err
	}
	changed, err := s.RevealResources(nation)
	if err != nil {
		return err
	}
	if changed == 0 {
		fmt.Fprintf(stdout, "%s has already prospected every hill, mountain, swamp and desert; nothing to change\n", nation.Name)
		return nil
	}
	written, err := writeSave(file, out, s.Bytes(), stdout)
	if err != nil {
		return err
	}
	fmt.Fprintf(stdout, "Marked %d hill, mountain, swamp and desert tiles as prospected by %s in %s\n", changed, nation.Name, written)
	return nil
}

func explore(args []string, stdout, stderr io.Writer) error {
	fs := newFlagSet("explore", `Uncover the whole map, land and sea, as if your explorers and ships had
been everywhere.

Unless --output is given, the file is changed in place and the original is
first copied to FILE.bak.`, stderr)
	var out outputFlags
	out.register(fs)
	file, err := parse(fs, args)
	if err != nil {
		return err
	}
	s, err := load(file)
	if err != nil {
		return err
	}
	nation, err := s.Player()
	if err != nil {
		return err
	}
	changed, err := s.ExploreMap(nation)
	if err != nil {
		return err
	}
	if changed == 0 {
		fmt.Fprintf(stdout, "%s can already see the whole map; nothing to change\n", nation.Name)
		return nil
	}
	written, err := writeSave(file, out, s.Bytes(), stdout)
	if err != nil {
		return err
	}
	fmt.Fprintf(stdout, "Uncovered %d tiles for %s in %s\n", changed, nation.Name, written)
	return nil
}

func load(path string) (*save.Save, error) {
	data, err := os.ReadFile(path)
	if err != nil {
		return nil, fmt.Errorf("could not read %s: %w", path, err)
	}
	s, err := save.FromBytes(data)
	if err != nil {
		return nil, fmt.Errorf("could not open %s: %w", path, err)
	}
	return s, nil
}

func pick(s *save.Save, country string) (save.Nation, error) {
	if country != "" {
		return s.Nation(country)
	}
	return s.Player()
}

// writeSave writes the changed game where out says, backing up file first
// when it is changed in place. It returns where the game was written.
func writeSave(file string, out outputFlags, data []byte, stdout io.Writer) (string, error) {
	dest := out.output
	if dest == "" {
		dest = file
		if !out.noBackup {
			backup := file + ".bak"
			if err := copyFile(file, backup); err != nil {
				return "", fmt.Errorf("could not back up to %s: %w", backup, err)
			}
			fmt.Fprintf(stdout, "Backed up the original to %s\n", backup)
		}
	}
	if err := writeAtomically(dest, data); err != nil {
		return "", fmt.Errorf("could not write %s: %w", dest, err)
	}
	return dest, nil
}

func copyFile(from, to string) error {
	data, err := os.ReadFile(from)
	if err != nil {
		return err
	}
	return os.WriteFile(to, data, 0o644)
}

// writeAtomically writes to a temporary file next to path, then renames it
// into place, so that a failed write never leaves a half-written save.
func writeAtomically(path string, data []byte) (err error) {
	tmp := path + ".imp-tmp"
	defer func() {
		if err != nil {
			os.Remove(tmp)
		}
	}()
	f, err := os.Create(tmp)
	if err != nil {
		return err
	}
	if _, err = f.Write(data); err != nil {
		f.Close()
		return err
	}
	if err = f.Sync(); err != nil {
		f.Close()
		return err
	}
	if err = f.Close(); err != nil {
		return err
	}
	return os.Rename(tmp, path)
}

// thousands formats n with commas, such as 50,800.
func thousands(n uint32) string {
	digits := strconv.FormatUint(uint64(n), 10)
	var b strings.Builder
	for i, c := range digits {
		if i > 0 && (len(digits)-i)%3 == 0 {
			b.WriteByte(',')
		}
		b.WriteRune(c)
	}
	return b.String()
}
