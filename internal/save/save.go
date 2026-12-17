// Package save reads and changes Imperialism 2 saved games.
//
// A save holds one record per nation. A record starts with the nation's name
// written twice as a length-prefixed string, then the nation's index as a
// 16-bit little-endian number, then the bytes ff ff. In the record of the
// nation the human is playing, the name has a leading space (" England").
//
// In the record of each great power:
//   - the treasury is a 32-bit little-endian number 0x52 bytes after the
//     ff ff that ends the record's header;
//   - the warehouse is 23 16-bit big-endian numbers, one per [Resource],
//     0x20C bytes after a 48 byte marker that appears once in the record.
//     The distance from the treasury to the marker grows as a game goes on.
//
// The map is described in [Map].
package save

import (
	"bytes"
	"encoding/binary"
	"errors"
	"fmt"
	"slices"
	"strings"
)

// Limits on what this package writes.
const (
	// MaxMoney is the most money a nation can be given. The game stores
	// money as a 32-bit number, but with too much of it the buttons that
	// raise research spending stop working: in game, 5,368,710 works and
	// 6,710,886 does not.
	MaxMoney = 5_368_710

	// MaxStock is the most of one resource a nation can be given. The game
	// may treat stocks as signed 16-bit numbers.
	MaxStock = 32_767
)

// greatPowers are the nations a human can play, in the order a save holds
// them.
var greatPowers = []string{"France", "England", "Sweden", "Holland", "Portugal", "Spain"}

var (
	// ErrNotSave is returned by [Parse] for data that is not an
	// Imperialism 2 saved game.
	ErrNotSave = errors.New("not an Imperialism 2 saved game")

	// ErrNoPlayer is returned by [Game.Player] when no single nation looks
	// like the one the human is playing.
	ErrNoPlayer = errors.New("could not tell which nation the player is")

	// ErrUnknownNation is returned by [Game.Nation] for a name that is not
	// a great power in the save.
	ErrUnknownNation = errors.New("no such nation")

	// ErrLayout is returned when a nation's record is not laid out as
	// expected, so its treasury and warehouse cannot be found safely.
	ErrLayout = errors.New("unexpected record layout")

	// ErrRange is returned when an amount is too large to write.
	ErrRange = errors.New("amount out of range")
)

const (
	magic               = "IBMAa"
	moneyOffset         = 0x52  // from the end of the record header
	warehouseOffset     = 0x20C // from the start of warehouseMarker
	minNameLen          = 3
	maxNameLen          = 32
	warehouseSize       = 2 * int(NumResources)
	moneySize           = 4
	recordHeaderTrailer = 4 // index (2 bytes) and ff ff
)

// warehouseMarker is twelve 32-bit little-endian numbers found once in each
// great power's record, a fixed distance before its warehouse.
var warehouseMarker = []byte{
	3, 0, 0, 0, 12, 0, 0, 0, 16, 0, 0, 0, 11, 0, 0, 0,
	7, 0, 0, 0, 2, 0, 0, 0, 4, 0, 0, 0, 0, 0, 0, 0,
	3, 0, 0, 0, 5, 0, 0, 0, 1, 0, 0, 0, 6, 0, 0, 0,
}

// A Game is a saved game held in memory.
type Game struct {
	data    []byte
	nations []*Nation
	tiles   int // offset of the first tile record, or -1 if not found
}

// Parse reads a saved game from data. The Game keeps data and changes it in
// place; use [Game.Bytes] to get the changed save.
func Parse(data []byte) (*Game, error) {
	if !bytes.HasPrefix(data, []byte(magic)) {
		return nil, ErrNotSave
	}
	g := &Game{data: data, tiles: findTiles(data)}
	for i := 0; i < len(data); {
		n, ok := g.nationAt(i)
		if !ok {
			i++
			continue
		}
		g.nations = append(g.nations, n)
		i = n.body
	}
	if len(g.nations) == 0 {
		return nil, fmt.Errorf("%w: no nation records found", ErrNotSave)
	}
	for i, n := range g.nations {
		end := len(data)
		if i+1 < len(g.nations) {
			end = g.nations[i+1].start
		}
		n.err = n.locate(end)
	}
	return g, nil
}

// Bytes returns the saved game, with any changes made to it.
func (g *Game) Bytes() []byte { return g.data }

// Nations returns the names of the great powers in the save, in the order
// the save holds them.
func (g *Game) Nations() []string {
	names := make([]string, len(g.nations))
	for i, n := range g.nations {
		names[i] = n.Name
	}
	return names
}

// Player returns the nation the human is playing.
func (g *Game) Player() (*Nation, error) {
	var player *Nation
	for _, n := range g.nations {
		if !n.Player {
			continue
		}
		if player != nil {
			return nil, fmt.Errorf("%w: both %s and %s look like the player", ErrNoPlayer, player.Name, n.Name)
		}
		player = n
	}
	if player == nil {
		return nil, ErrNoPlayer
	}
	if player.err != nil {
		return nil, player.err
	}
	return player, nil
}

// Nation returns the great power called name, ignoring case.
func (g *Game) Nation(name string) (*Nation, error) {
	for _, n := range g.nations {
		if !strings.EqualFold(n.Name, strings.TrimSpace(name)) {
			continue
		}
		if n.err != nil {
			return nil, n.err
		}
		return n, nil
	}
	return nil, fmt.Errorf("%w: %q (want one of %s)", ErrUnknownNation, name, strings.Join(greatPowers, ", "))
}

// nationAt reads the header of a great power's record at offset start:
// len name len name index ff ff.
func (g *Game) nationAt(start int) (*Nation, bool) {
	d := g.data
	n := int(d[start])
	if n < minNameLen || n > maxNameLen {
		return nil, false
	}
	second := start + 1 + n
	body := second + 1 + n + recordHeaderTrailer
	if body > len(d) || int(d[second]) != n {
		return nil, false
	}
	raw := d[start+1 : second]
	trailer := d[body-recordHeaderTrailer : body]
	if !bytes.Equal(raw, d[second+1:second+1+n]) || trailer[2] != 0xff || trailer[3] != 0xff || !isName(raw) {
		return nil, false
	}
	name := strings.TrimLeft(string(raw), " ")
	if !slices.Contains(greatPowers, name) {
		return nil, false
	}
	return &Nation{
		Name:   name,
		Index:  int(binary.LittleEndian.Uint16(trailer)),
		Player: raw[0] == ' ',
		game:   g,
		start:  start,
		body:   body,
	}, true
}

// isName reports whether b holds only ASCII letters and spaces.
func isName(b []byte) bool {
	for _, c := range b {
		if c != ' ' && (c < 'A' || c > 'Z') && (c < 'a' || c > 'z') {
			return false
		}
	}
	return true
}
