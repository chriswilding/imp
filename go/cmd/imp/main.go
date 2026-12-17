// Imp is an Imperialism 2 saved game editor.
//
// Usage:
//
//	imp show [-country NATION] FILE
//	imp set [flags] FILE
//	imp reveal [-o PATH] [-no-backup] FILE
//	imp explore [-o PATH] [-no-backup] FILE
//
// Show prints the money and resources of the nation being played. Set
// changes them. Reveal shows the minerals on every hill, mountain, swamp and
// desert, as if they had been prospected. Explore uncovers the whole map.
//
// Set, reveal and explore change FILE in place, first copying it to
// FILE.bak, unless -o names another file to write.
//
// Run "imp COMMAND -h" for a command's flags.
package main

import (
	"errors"
	"flag"
	"fmt"
	"io"
	"os"
)

const usage = `usage: imp COMMAND [flags] FILE

Commands:
  show     show the money and resources in a saved game
  set      change the money and resources in a saved game
  reveal   reveal the minerals hidden on the map
  explore  uncover the whole map

Run "imp COMMAND -h" for a command's flags.
`

func main() {
	err := run(os.Args[1:], os.Stdout, os.Stderr)
	switch {
	case errors.Is(err, flag.ErrHelp):
	case err != nil:
		fmt.Fprintln(os.Stderr, "imp:", err)
		os.Exit(1)
	}
}

func run(args []string, stdout, stderr io.Writer) error {
	if len(args) == 0 {
		fmt.Fprint(stderr, usage)
		return errors.New("no command given")
	}
	commands := map[string]func([]string, io.Writer, io.Writer) error{
		"show":    show,
		"set":     set,
		"reveal":  reveal,
		"explore": explore,
	}
	cmd, ok := commands[args[0]]
	if !ok {
		fmt.Fprint(stderr, usage)
		if args[0] == "help" || args[0] == "-h" || args[0] == "-help" || args[0] == "--help" {
			return flag.ErrHelp
		}
		return fmt.Errorf("unknown command %q", args[0])
	}
	return cmd(args[1:], stdout, stderr)
}

// newFlagSet returns a flag set for a command that takes one file.
func newFlagSet(name, summary string, stderr io.Writer) *flag.FlagSet {
	fs := flag.NewFlagSet(name, flag.ContinueOnError)
	fs.SetOutput(stderr)
	fs.Usage = func() {
		fmt.Fprintf(stderr, "usage: imp %s [flags] FILE\n\n%s\n\nFlags:\n", name, summary)
		fs.PrintDefaults()
	}
	return fs
}

// parseFile parses args and returns the one file named after the flags.
func parseFile(fs *flag.FlagSet, args []string) (string, error) {
	if err := fs.Parse(args); err != nil {
		return "", err
	}
	switch fs.NArg() {
	case 0:
		fs.Usage()
		return "", errors.New("no saved game given")
	case 1:
		return fs.Arg(0), nil
	default:
		fs.Usage()
		return "", fmt.Errorf("want one saved game, got %q (flags go before the file)", fs.Args())
	}
}
