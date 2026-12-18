package main

import (
	"bytes"
	"context"
	"errors"
	"flag"
	"fmt"
	"strings"

	"github.com/google/subcommands"

	"github.com/chriswilding/imp/internal/bytediff"
	"github.com/chriswilding/imp/internal/save"
)

// maxEdits is the most single-byte insertions and deletions diff looks
// for in one section before it gives up on comparing it byte by byte.
const maxEdits = 2000

// maxShown is the most bytes of a change diff prints.
const maxShown = 16

// diffCmd shows what changed between two saved games.
type diffCmd struct {
	streams
	limit int
}

func (*diffCmd) Name() string     { return "diff" }
func (*diffCmd) Synopsis() string { return "show what changed between two saved games" }
func (*diffCmd) Usage() string {
	return `diff [-limit N] OLD NEW

Show what changed between two saved games, such as saves from before and
after something happens in the game: first the money and resources of
every great power, then the owner map and the tiles of the map, then every
other byte that changed, part by part. Offsets are written in hex, in OLD
then NEW. In a nation's record they are counted from the end of its header
(+0x52), or from its warehouse marker (marker+0x20c), which moves as a game
goes on.

`
}

func (c *diffCmd) SetFlags(f *flag.FlagSet) {
	f.IntVar(&c.limit, "limit", 20, "show at most `n` changes in each part of the save; 0 shows them all")
}

func (c *diffCmd) Execute(_ context.Context, f *flag.FlagSet, _ ...any) subcommands.ExitStatus {
	if f.NArg() != 2 {
		f.Usage()
		return subcommands.ExitUsageError
	}
	if err := c.diff(f.Arg(0), f.Arg(1)); err != nil {
		fmt.Fprintf(c.stderr, "imp: %v\n", err)
		return subcommands.ExitFailure
	}
	return subcommands.ExitSuccess
}

func (c *diffCmd) diff(oldFile, newFile string) error {
	if c.limit < 0 {
		return errors.New("-limit must be 0 or more")
	}
	a, err := load(oldFile)
	if err != nil {
		return err
	}
	b, err := load(newFile)
	if err != nil {
		return err
	}

	w := c.stdout
	fmt.Fprintf(w, "--- %s (%s bytes)\n", oldFile, thousands(len(a.Bytes())))
	fmt.Fprintf(w, "+++ %s (%s bytes)\n", newFile, thousands(len(b.Bytes())))
	if bytes.Equal(a.Bytes(), b.Bytes()) {
		fmt.Fprintln(w, "\nThe saves are the same.")
		return nil
	}

	c.diffNations(a, b)
	newSections := map[string]save.Section{}
	for _, s := range b.Sections() {
		newSections[s.Name] = s
	}
	for _, sa := range a.Sections() {
		sb, ok := newSections[sa.Name]
		delete(newSections, sa.Name)
		switch {
		case !ok:
			fmt.Fprintf(w, "\n%s: only in %s\n", upperFirst(sa.Name), oldFile)
		case sa.Kind != sb.Kind:
			fmt.Fprintf(w, "\n%s: not the same kind of data in both saves\n", upperFirst(sa.Name))
		case sa.Kind == save.Owners:
			c.print(sa.Name, "tile", "", diffOwners(a, b, sa, sb))
		case sa.Kind == save.Tiles:
			summary, lines := diffTiles(a, b, sa, sb)
			c.print(sa.Name, "tile byte", summary, lines)
		default:
			c.diffBytes(a, b, sa, sb)
		}
	}
	for _, sb := range b.Sections() {
		if _, ok := newSections[sb.Name]; ok {
			fmt.Fprintf(w, "\n%s: only in %s\n", upperFirst(sb.Name), newFile)
		}
	}
	return nil
}

// diffNations prints the changes to every great power's money and
// resources.
func (c *diffCmd) diffNations(a, b *save.Game) {
	var lines []string
	for _, name := range a.Nations() {
		na, errA := a.Nation(name)
		nb, errB := b.Nation(name)
		if errA != nil || errB != nil {
			continue
		}
		if ma, mb := na.Money(), nb.Money(); ma != mb {
			lines = append(lines, fmt.Sprintf("%s money: $%s -> $%s", name, thousands(ma), thousands(mb)))
		}
		for r := range save.NumResources {
			if sa, sb := na.Stock(r), nb.Stock(r); sa != sb {
				lines = append(lines, fmt.Sprintf("%s %s: %d -> %d", name, strings.ToLower(r.String()), sa, sb))
			}
		}
	}
	if len(lines) == 0 {
		fmt.Fprintln(c.stdout, "\nMoney and resources: no change")
		return
	}
	fmt.Fprintln(c.stdout, "\nMoney and resources:")
	for _, l := range lines {
		fmt.Fprintln(c.stdout, " ", l)
	}
}

// diffOwners returns a line for each tile whose owner changed.
func diffOwners(a, b *save.Game, sa, sb save.Section) []string {
	oa, ob := a.Bytes()[sa.Start:sa.End], b.Bytes()[sb.Start:sb.End]
	var lines []string
	for i := range min(len(oa), len(ob)) {
		if oa[i] != ob[i] {
			lines = append(lines, fmt.Sprintf("%s: %s -> %s", tileName(i), ownerName(a, oa[i]), ownerName(b, ob[i])))
		}
	}
	return lines
}

// ownerName names a value of the owner map, with the value itself unless
// the name holds it, such as "England (1)" or "sea zone 30".
func ownerName(g *save.Game, owner byte) string {
	name := g.OwnerName(owner)
	if !strings.ContainsAny(name, "0123456789") {
		name += fmt.Sprintf(" (%d)", owner)
	}
	return name
}

// diffTiles returns a line for each byte of a tile record that changed,
// and a summary of how many tiles each byte changed on.
func diffTiles(a, b *save.Game, sa, sb save.Section) (summary string, lines []string) {
	ta, tb := a.Bytes()[sa.Start:sa.End], b.Bytes()[sb.Start:sb.End]
	var perField [save.TileSize]int
	for i := range min(len(ta), len(tb)) {
		if ta[i] == tb[i] {
			continue
		}
		tile, field := i/save.TileSize, i%save.TileSize
		perField[field]++
		line := fmt.Sprintf("%s (terrain %d), byte %d", tileName(tile), ta[i-field+save.TileTerrain], field)
		switch field {
		case save.TileProspected:
			line += fmt.Sprintf(" prospected by: %02x -> %02x (%s)", ta[i], tb[i], bitChanges(b, ta[i], tb[i]))
		case save.TileHidden:
			line += fmt.Sprintf(" hidden from: %02x -> %02x (%s)", ta[i], tb[i], bitChanges(b, ta[i], tb[i]))
		case save.TileTerrain:
			line += fmt.Sprintf(" terrain: %d -> %d", ta[i], tb[i])
		default:
			line += fmt.Sprintf(": %02x -> %02x", ta[i], tb[i])
		}
		lines = append(lines, line)
	}
	var counts []string
	for field, n := range perField {
		if n > 0 {
			counts = append(counts, fmt.Sprintf("byte %d on %s", field, plural(n, "tile")))
		}
	}
	if len(counts) > 0 {
		summary = "Changed " + strings.Join(counts, ", ")
	}
	return summary, lines
}

// tileName names the tile with the given index, counted row by row from 0
// at the top left.
func tileName(i int) string {
	return fmt.Sprintf("row %d, column %d", i/save.MapWidth, i%save.MapWidth)
}

// bitChanges names the nations whose bits differ between two per-nation
// bitmasks: "+England" for a bit set, "-France" for a bit cleared.
func bitChanges(g *save.Game, before, after byte) string {
	var changes []string
	for bit := range 8 {
		mask := byte(1) << bit
		switch {
		case before&mask == 0 && after&mask != 0:
			changes = append(changes, "+"+g.NationName(bit))
		case before&mask != 0 && after&mask == 0:
			changes = append(changes, "-"+g.NationName(bit))
		}
	}
	return strings.Join(changes, " ")
}

// diffBytes prints the runs of bytes that differ between two sections
// that are not understood well enough to compare field by field.
func (c *diffCmd) diffBytes(a, b *save.Game, sa, sb save.Section) {
	da, db := a.Bytes()[sa.Start:sa.End], b.Bytes()[sb.Start:sb.End]
	hunks, err := bytediff.Diff(da, db, maxEdits)
	if errors.Is(err, bytediff.ErrTooDifferent) {
		fmt.Fprintf(c.stdout, "\n%s: too different to compare byte by byte (%s bytes -> %s bytes)\n",
			upperFirst(sa.Name), thousands(len(da)), thousands(len(db)))
		return
	}
	lines := make([]string, len(hunks))
	for i, h := range hunks {
		var where string
		if sa.Nation != nil {
			where = sa.Nation.Describe(sa.Start + h.AStart)
		} else {
			where = fmt.Sprintf("+0x%x", h.AStart)
		}
		lines[i] = fmt.Sprintf("0x%x 0x%x %s: %s -> %s", sa.Start+h.AStart, sb.Start+h.BStart, where,
			showBytes(da[h.AStart:h.AEnd]), showBytes(db[h.BStart:h.BEnd]))
	}
	c.print(sa.Name, "change", "", lines)
}

// print prints the changes found in the section called name, each a
// thing such as "tile", up to c.limit of them, after summary if it is not
// empty.
func (c *diffCmd) print(name, thing, summary string, lines []string) {
	if len(lines) == 0 {
		return
	}
	fmt.Fprintf(c.stdout, "\n%s: %s\n", upperFirst(name), plural(len(lines), thing))
	if summary != "" {
		fmt.Fprintln(c.stdout, " ", summary)
	}
	shown := lines
	if c.limit > 0 && len(lines) > c.limit {
		shown = lines[:c.limit]
	}
	for _, l := range shown {
		fmt.Fprintln(c.stdout, " ", l)
	}
	if more := len(lines) - len(shown); more > 0 {
		fmt.Fprintf(c.stdout, "  ... and %d more; -limit 0 shows them all\n", more)
	}
}

// showBytes formats b in hex, eliding all but the first maxShown bytes.
func showBytes(b []byte) string {
	switch {
	case len(b) == 0:
		return "(none)"
	case len(b) > maxShown:
		return fmt.Sprintf("% x ... (%d bytes)", b[:maxShown], len(b))
	}
	return fmt.Sprintf("% x", b)
}

// plural returns n and thing, made plural unless n is 1, such as
// "3 tiles".
func plural(n int, thing string) string {
	if n == 1 {
		return "1 " + thing
	}
	return thousands(n) + " " + thing + "s"
}

// upperFirst returns s with its first letter in upper case.
func upperFirst(s string) string {
	if s == "" {
		return s
	}
	return strings.ToUpper(s[:1]) + s[1:]
}
