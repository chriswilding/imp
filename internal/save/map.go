package save

import (
	"bytes"
	"errors"
	"fmt"
	"iter"
)

// The map's size, in tiles.
const (
	MapWidth  = 108
	MapHeight = 60
)

// ErrNoMap is returned by [Game.Map] when the map cannot be found.
var ErrNoMap = errors.New("could not find the map")

// TileSize is the size of a tile record, in bytes.
const TileSize = 40

// Offsets of the bytes of a tile record that are understood.
const (
	TileProspected = 13 // one bit per nation that has prospected the tile
	TileTerrain    = 18 // the terrain; 0 is sea
	TileFiller     = 21 // four bytes that are almost always ff
	TileHidden     = 27 // one bit per nation the tile is still hidden from
)

const (
	tileCount        = MapWidth * MapHeight
	tilesSearchLimit = 0x20000
)

// tilesPrefix comes just before the tile records, after a length-prefixed
// name and a byte that is 0 or 1.
var tilesPrefix = []byte{0x05, 0x00, 0x00}

// A Map is the game's map: [MapHeight] rows of [MapWidth] tiles, each a
// 40 byte record.
type Map struct {
	data []byte // the tile records
}

// Map returns the game's map.
func (g *Game) Map() (*Map, error) {
	if g.tiles < 0 {
		return nil, ErrNoMap
	}
	return &Map{data: g.data[g.tiles : g.tiles+tileCount*TileSize]}, nil
}

// A Tile is one tile of a [Map].
type Tile []byte

// Tile returns the tile in row and column, counted from 0 at the top left.
// It panics if there is no such tile.
func (m *Map) Tile(row, column int) Tile {
	if row < 0 || row >= MapHeight || column < 0 || column >= MapWidth {
		panic(fmt.Sprintf("save: no tile at row %d, column %d", row, column))
	}
	i := (row*MapWidth + column) * TileSize
	return Tile(m.data[i : i+TileSize])
}

// Tiles returns every tile, row by row from the top left.
func (m *Map) Tiles() iter.Seq[Tile] {
	return func(yield func(Tile) bool) {
		for i := 0; i < len(m.data); i += TileSize {
			if !yield(Tile(m.data[i : i+TileSize])) {
				return
			}
		}
	}
}

// Terrain returns the tile's terrain type. 0 is sea; 8 to 11 are hills,
// mountains, swamp and desert.
func (t Tile) Terrain() int { return int(t[TileTerrain]) }

// Prospectable reports whether an explorer can prospect the tile: only
// hills, mountains, swamp and desert can be.
func (t Tile) Prospectable() bool { return t.Terrain() >= 8 && t.Terrain() <= 11 }

// ProspectedBy reports whether n has prospected the tile.
func (t Tile) ProspectedBy(n *Nation) bool { return t[TileProspected]&n.bit() != 0 }

// HiddenFrom reports whether the tile is still hidden from n, drawn black on
// its map.
func (t Tile) HiddenFrom(n *Nation) bool { return t[TileHidden]&n.bit() != 0 }

func (n *Nation) bit() byte { return 1 << n.Index }

// Reveal marks every tile an explorer can prospect as prospected by n, so
// that the game shows n the minerals there. It returns how many tiles
// changed.
func (m *Map) Reveal(n *Nation) int {
	changed := 0
	for t := range m.Tiles() {
		if t.Prospectable() && !t.ProspectedBy(n) {
			t[TileProspected] |= n.bit()
			changed++
		}
	}
	return changed
}

// Explore uncovers every tile, land and sea, for n, as if its explorers and
// ships had been everywhere. It returns how many tiles changed.
func (m *Map) Explore(n *Nation) int {
	changed := 0
	for t := range m.Tiles() {
		if t.HiddenFrom(n) {
			t[TileHidden] &^= n.bit()
			changed++
		}
	}
	return changed
}

// findTiles returns the offset of the first tile record, or -1 unless
// exactly one place in the save looks like the map.
func findTiles(data []byte) int {
	limit := min(len(data), tilesSearchLimit)
	found := -1
	for p := 1; p+len(tilesPrefix) < limit; p++ {
		if !bytes.Equal(data[p:p+len(tilesPrefix)], tilesPrefix) || data[p-1] > 1 || !endsWithName(data[:p-1]) {
			continue
		}
		start := p + len(tilesPrefix)
		if !looksLikeTiles(data[start:]) {
			continue
		}
		if found >= 0 {
			return -1
		}
		found = start
	}
	return found
}

// looksLikeTiles reports whether data starts with the tile records: at least
// nine in ten of them have their four ff bytes.
func looksLikeTiles(data []byte) bool {
	if len(data) < tileCount*TileSize {
		return false
	}
	m := Map{data: data[:tileCount*TileSize]}
	filled := 0
	for t := range m.Tiles() {
		if bytes.Equal(t[TileFiller:TileFiller+4], []byte{0xff, 0xff, 0xff, 0xff}) {
			filled++
		}
	}
	return filled*10 >= tileCount*9
}

// endsWithName reports whether data ends with a length-prefixed name.
func endsWithName(data []byte) bool {
	for n := minNameLen; n <= maxNameLen; n++ {
		if len(data) > n && int(data[len(data)-n-1]) == n && isName(data[len(data)-n:]) {
			return true
		}
	}
	return false
}
