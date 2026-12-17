/*
Imp is an Imperialism 2 saved game editor.

It shows and changes the money and resources of the nation being played,
reveals the minerals hidden on the map, and uncovers the whole map:

	imp show slot0.imp
	imp set -money 100000 -coal 50 -iron_ore 80 slot0.imp
	imp set -all_resources 99 -horses 10 slot0.imp
	imp reveal slot0.imp
	imp explore slot0.imp

Set, reveal and explore change the file in place, first copying it to
slot0.imp.bak. Use -o to write the changed game to another file instead,
or -no_backup to skip the copy.

Run "imp help COMMAND" for a command's flags.
*/
package main

import (
	"context"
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
