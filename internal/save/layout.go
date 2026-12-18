package save

import (
	"fmt"
	"slices"
)

// The owner map is one byte per tile, row by row, near the start of the
// save: the index of the nation that owns the tile, ownerUnowned for
// unowned land, or firstSeaZone and up for sea zones.
const (
	ownersOffset = 0x2C
	ownerUnowned = 255
	firstSeaZone = 22
)

// A SectionKind says what a [Section] of a saved game holds.
type SectionKind int

// The kinds of section.
const (
	// Unknown is a section that is not understood.
	Unknown SectionKind = iota

	// Owners is the owner map: one byte per tile, row by row, naming the
	// nation that owns the tile. [Game.OwnerName] names the values.
	Owners

	// Tiles is the map's tile records: [TileSize] bytes per tile, row by
	// row.
	Tiles

	// Record is a great power's record, which runs on to the next one.
	// The last runs on to the end of the save.
	Record
)

// A Section is a part of a saved game.
type Section struct {
	Name       string // such as "header", "map" or "England"
	Kind       SectionKind
	Start, End int     // the section is Bytes()[Start:End]
	Nation     *Nation // the nation whose record it is, for a Record
}

// Sections splits the save into the parts imp understands, and the parts
// between them, in order. Every byte of the save is in one section.
func (g *Game) Sections() []Section {
	var known []Section
	if len(g.data) >= ownersOffset+tileCount {
		known = append(known, Section{Name: "owner map", Kind: Owners, Start: ownersOffset, End: ownersOffset + tileCount})
	}
	if g.tiles >= 0 {
		known = append(known, Section{Name: "map", Kind: Tiles, Start: g.tiles, End: g.tiles + tileCount*TileSize})
	}
	for i, n := range g.nations {
		end := len(g.data)
		if i+1 < len(g.nations) {
			end = g.nations[i+1].start
		}
		known = append(known, Section{Name: n.Name, Kind: Record, Start: n.start, End: end, Nation: n})
	}
	slices.SortFunc(known, func(a, b Section) int { return a.Start - b.Start })

	var sections []Section
	at := 0
	for _, s := range known {
		if s.Start < at {
			continue // overlaps the section before; never seen
		}
		if s.Start > at {
			name := "header"
			if len(sections) > 0 {
				name = "after the " + sections[len(sections)-1].Name
				if sections[len(sections)-1].Kind == Record {
					name = "after " + sections[len(sections)-1].Name
				}
			}
			sections = append(sections, Section{Name: name, Kind: Unknown, Start: at, End: s.Start})
		}
		sections = append(sections, s)
		at = s.End
	}
	if at < len(g.data) {
		sections = append(sections, Section{Name: "end", Kind: Unknown, Start: at, End: len(g.data)})
	}
	return sections
}

// NationName returns the name of the nation with the given index, such as
// "England", or "nation 7" for a nation that is not a great power.
func (g *Game) NationName(index int) string {
	for _, n := range g.nations {
		if n.Index == index {
			return n.Name
		}
	}
	return fmt.Sprintf("nation %d", index)
}

// OwnerName names a value of the owner map, such as "England", "unowned"
// or "sea zone 30".
func (g *Game) OwnerName(owner byte) string {
	switch {
	case owner == ownerUnowned:
		return "unowned"
	case owner >= firstSeaZone:
		return fmt.Sprintf("sea zone %d", owner)
	default:
		return g.NationName(int(owner))
	}
}

// Describe says where offset off of the save is in the nation's record,
// and what it holds if that is known, such as "+0x52 money" or
// "marker+0x20e Timber". Offsets from the end of the record's header are
// written +0x...; those from the start of the warehouse marker, which
// moves as a game goes on, are written marker+0x....
func (n *Nation) Describe(off int) string {
	if off < n.body {
		return fmt.Sprintf("header+0x%x", off-n.start)
	}
	if n.err != nil {
		return fmt.Sprintf("+0x%x", off-n.body)
	}
	marker := n.warehouse - warehouseOffset
	var where string
	if off < marker {
		where = fmt.Sprintf("+0x%x", off-n.body)
	} else {
		where = fmt.Sprintf("marker+0x%x", off-marker)
	}
	switch {
	case off >= n.money && off < n.money+moneySize:
		return where + " money"
	case off >= marker && off < marker+len(warehouseMarker):
		return where + " marker"
	case off >= n.warehouse && off < n.warehouse+warehouseSize:
		return where + " " + Resource((off-n.warehouse)/2).String()
	}
	return where
}
