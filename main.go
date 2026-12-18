/*
Imp is an Imperialism 2 saved game editor.

It shows and changes the money and resources of the nation being played,
reveals the minerals hidden on the map, uncovers the whole map, and
compares two saves:

	imp show slot0.imp
	imp set -money 100000 -coal 50 -iron_ore 80 slot0.imp
	imp set -all_resources 99 -horses 10 slot0.imp
	imp reveal slot0.imp
	imp explore slot0.imp
	imp diff before.imp after.imp

Set, reveal and explore change the file in place, first copying it to
slot0.imp.bak unless that backup already exists. Use -o to write the changed game to another file instead,
or -no_backup to skip the copy.

Diff shows what changed between two saves, to help work out more of the
save format.

Run "imp help COMMAND" for a command's flags.
*/
package main

import (
	"context"
	"errors"
	"flag"
	"fmt"
	"io"
	"os"

	"github.com/google/subcommands"

	"github.com/chriswilding/imp/internal/save"
)

func main() {
	os.Exit(int(run(context.Background(), os.Args[1:], os.Stdout, os.Stderr)))
}

// run runs the command named in args.
func run(ctx context.Context, args []string, stdout, stderr io.Writer) subcommands.ExitStatus {
	top := flag.NewFlagSet("imp", flag.ContinueOnError)
	top.SetOutput(stderr)
	cdr := subcommands.NewCommander(top, "imp")
	cdr.Output = stdout
	cdr.Error = stderr
	top.Usage = func() { cdr.Explain(stderr) }

	s := streams{stdout: stdout, stderr: stderr}
	cdr.Register(cdr.HelpCommand(), "")
	cdr.Register(&showCmd{streams: s}, "")
	cdr.Register(&setCmd{streams: s}, "")
	cdr.Register(&revealCmd{streams: s}, "")
	cdr.Register(&exploreCmd{streams: s}, "")
	cdr.Register(&diffCmd{streams: s}, "")

	if err := top.Parse(args); err != nil {
		return subcommands.ExitUsageError
	}
	return cdr.Execute(ctx)
}

// streams are where a command prints.
type streams struct {
	stdout, stderr io.Writer
}

// execute runs a command that takes one saved game, named after its flags,
// and prints any error.
func (s streams) execute(f *flag.FlagSet, do func(file string) error) subcommands.ExitStatus {
	if f.NArg() != 1 {
		f.Usage()
		return subcommands.ExitUsageError
	}
	if err := do(f.Arg(0)); err != nil {
		fmt.Fprintf(s.stderr, "imp: %v\n", err)
		return subcommands.ExitFailure
	}
	return subcommands.ExitSuccess
}

// load reads and parses the saved game in path.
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

// played returns the nation being played, which is the only one imp
// changes. If imp cannot tell which nation that is, name says; otherwise
// name, if given, must be the nation imp found.
func played(g *save.Game, name string) (*save.Nation, error) {
	if name == "" {
		return nation(g, "")
	}
	n, err := g.Nation(name)
	if err != nil {
		return nil, err
	}
	p, err := g.Player()
	switch {
	case errors.Is(err, save.ErrNoPlayer):
		// Either no nation looks like the player, and name settles it, or
		// more than one does, and name must be one of them.
		if !n.Player && anyPlayer(g) {
			return nil, fmt.Errorf("%s is a computer nation; only the nation being played can be changed", n.Name)
		}
		return n, nil
	case err != nil:
		return nil, err
	case p != n:
		return nil, fmt.Errorf("%s is a computer nation; only the nation being played, %s, can be changed", n.Name, p.Name)
	}
	return n, nil
}

// anyPlayer reports whether any nation in g looks like the player.
func anyPlayer(g *save.Game) bool {
	for _, name := range g.Nations() {
		if n, err := g.Nation(name); err == nil && n.Player {
			return true
		}
	}
	return false
}
