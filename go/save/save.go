// Package save reads and edits Imperialism 2 saved game files.
//
// The layout below was worked out from the example saves in examples/ and is
// described in examples/FORMAT.md.
//
// A save holds one record per nation. A record starts with the nation's name
// written twice as a length-prefixed string, then the nation's index as a
// 16-bit little-endian number, then the bytes ff ff. In the record of the
// human player the name has a leading space (" England").
//
// In a great power's record:
//   - the treasury is a 32-bit little-endian number, 0x52 bytes after the
//     ff ff that follows the names;
//   - the warehouse is a block of 23 16-bit big-endian numbers that starts
//     0x20C bytes after the 48 byte warehouseMarker, which appears once in
//     each great power's record. The distance from the treasury to the
//     marker changes as a game goes on.
package save

import (
	"bytes"
	"encoding/binary"
	"errors"
	"fmt"
	"slices"
	"strings"
)

// Resource is one of the goods kept in a nation's warehouse.
type Resource struct {
	// Key is the name used on the command line, such as "iron-ore".
	Key string
	// Label is the name shown to people, such as "Iron ore".
	Label string
}

// Resources lists the resources in the order the game stores them.
var Resources = [...]Resource{
	{"wool", "Wool"},
	{"timber", "Timber"},
	{"tin", "Tin"},
	{"copper", "Copper"},
	{"iron-ore", "Iron ore"},
	{"coal", "Coal"},
	{"cotton", "Cotton"},
	{"sugar-cane", "Sugar cane"},
	{"tobacco", "Tobacco"},
	{"fur", "Fur"},
	{"horses", "Horses"},
	{"fabric", "Fabric"},
	{"lumber", "Lumber"},
	{"paper", "Paper"},
	{"bronze", "Bronze"},
	{"cast-iron", "Cast iron"},
	{"steel", "Steel"},
	{"refined-sugar", "Refined sugar"},
	{"cigars", "Cigars"},
	{"hats", "Hats"},
	{"grain", "Grain"},
	{"fish", "Fish"},
	{"livestock", "Livestock"},
}

// ResourceCount is the number of resources in a warehouse.
const ResourceCount = len(Resources)

// GreatPowers are the nations a human can play. Only their records are
// searched for.
var GreatPowers = [...]string{"France", "England", "Sweden", "Holland", "Portugal", "Spain"}

// MaxMoney is the largest treasury the editor will write. The save holds
// money as a 32 bit number, but in game the buttons that raise research
// spending stop working with too much money. Tested in game: 5,368,710 works
// and 6,710,886 breaks them, so the editor stays at the highest amount known
// to work.
const MaxMoney uint32 = 5_368_710

// MaxResource is the largest stock of one resource the editor will write.
// The game may treat the number as signed, so values above 32,767 are
// refused.
const MaxResource uint16 = 32_767

// The map is 108 tiles wide and 60 tall.
const (
	MapWidth  = 108
	MapHeight = 60
	tileCount = MapWidth * MapHeight
)

// Every save starts with these bytes.
var magic = []byte("IBMAa")

// Twelve 32-bit little-endian numbers found once in each great power's
// record, a fixed distance before its warehouse.
var warehouseMarker = []byte{
	0x03, 0, 0, 0, 0x0c, 0, 0, 0, 0x10, 0, 0, 0, 0x0b, 0, 0, 0,
	0x07, 0, 0, 0, 0x02, 0, 0, 0, 0x04, 0, 0, 0, 0x00, 0, 0, 0,
	0x03, 0, 0, 0, 0x05, 0, 0, 0, 0x01, 0, 0, 0, 0x06, 0, 0, 0,
}

const (
	// Treasury offset, counted from the end of the record header.
	moneyFromHeader = 0x52
	// Warehouse offset, counted from the start of warehouseMarker.
	resourcesFromMarker = 0x20C

	// Each tile is a 40 byte record, stored row by row.
	tileSize = 40
	// In a tile record: one bit per nation (bit 0 France, bit 1 England,
	// ...) set once that nation has prospected the tile.
	tileProspected = 13
	// In a tile record: the terrain; 0 is sea.
	tileTerrain = 18
	// In a tile record: four bytes (21 to 24) that are almost always ff,
	// used to check that the tile records were found.
	tileFillerStart = 21
	tileFillerEnd   = 25
	// In a tile record: one bit per nation set while the tile is still
	// hidden from that nation, drawn black on its map.
	tileHidden = 27

	// Where the tiles are searched for.
	tilesSearchLimit = 0x2_0000
)

// The terrains an explorer can prospect: hills, mountains, swamp and desert.
// In a new game the Old World's tiles of types 8, 9 and 10 start prospected
// by everyone; deserts are 11 and Detroit's mountains are 10.
func prospectable(terrain byte) bool { return terrain >= 8 && terrain <= 11 }

// The tile records follow a length-prefixed name, a byte that is 0 or 1, and
// these three bytes.
var tilesPrefix = []byte{0x05, 0x00, 0x00}

// Nation is a great power's record found in a save.
type Nation struct {
	Name     string
	Index    uint16
	IsPlayer bool
	// Start is the offset of the record's first byte.
	Start int
	// Body is the offset of the first byte after the record header (names,
	// index, ff ff).
	Body int
}

// Layout says where the editable fields of one nation are in the file.
type Layout struct {
	Money     int
	Resources int
}

// Save is a saved game held in memory.
type Save struct {
	data    []byte
	nations []Nation
	// Where the map's tile records start, or -1 if they were not found.
	tiles int
}

// FromBytes reads a saved game. The save keeps data and edits it in place.
func FromBytes(data []byte) (*Save, error) {
	if !bytes.HasPrefix(data, magic) {
		return nil, fmt.Errorf("this does not look like an Imperialism 2 saved game (it does not start with %q)", magic)
	}
	nations := findNations(data)
	if len(nations) == 0 {
		return nil, errors.New("no nation records were found in this saved game")
	}
	return &Save{data: data, nations: nations, tiles: findTiles(data)}, nil
}

// Bytes returns the saved game, with any changes made to it.
func (s *Save) Bytes() []byte { return s.data }

// Nations returns the great powers found in the save, in file order.
func (s *Save) Nations() []Nation { return s.nations }

// Player returns the nation the human is playing.
func (s *Save) Player() (Nation, error) {
	var players []Nation
	for _, n := range s.nations {
		if n.IsPlayer {
			players = append(players, n)
		}
	}
	switch len(players) {
	case 1:
		return players[0], nil
	case 0:
		return Nation{}, errors.New("could not tell which nation the player is; name it with --country")
	default:
		names := make([]string, len(players))
		for i, n := range players {
			names[i] = n.Name
		}
		return Nation{}, fmt.Errorf("more than one nation looks like the player (%s); name one with --country", strings.Join(names, ", "))
	}
}

// Nation finds a great power by name, ignoring case.
func (s *Save) Nation(name string) (Nation, error) {
	for _, n := range s.nations {
		if strings.EqualFold(n.Name, strings.TrimSpace(name)) {
			return n, nil
		}
	}
	return Nation{}, fmt.Errorf("no nation called %q in this saved game; expected one of: %s", name, strings.Join(GreatPowers[:], ", "))
}

// Layout works out where the treasury and warehouse of nation are.
func (s *Save) Layout(nation Nation) (Layout, error) {
	money := nation.Body + moneyFromHeader
	if money+4 > len(s.data) {
		return Layout{}, fmt.Errorf("the record for %s is cut short", nation.Name)
	}

	// The record runs until the next great power's record, or the end.
	end := len(s.data)
	for _, n := range s.nations {
		if n.Start > nation.Start && n.Start < end {
			end = n.Start
		}
	}
	unexpected := fmt.Errorf("the record for %s has an unexpected layout; nothing was changed", nation.Name)

	record := s.data[nation.Body:end]
	marker := -1
	for i := 0; i+len(warehouseMarker) <= len(record); i++ {
		if bytes.Equal(record[i:i+len(warehouseMarker)], warehouseMarker) {
			if marker >= 0 {
				return Layout{}, unexpected
			}
			marker = nation.Body + i
		}
	}
	if marker < 0 {
		return Layout{}, fmt.Errorf("could not find the warehouse of %s", nation.Name)
	}
	resources := marker + resourcesFromMarker
	if marker < money+4 || resources+2*ResourceCount > end {
		return Layout{}, unexpected
	}
	return Layout{Money: money, Resources: resources}, nil
}

// Money returns the treasury.
func (s *Save) Money(l Layout) uint32 {
	return binary.LittleEndian.Uint32(s.data[l.Money:])
}

// SetMoney changes the treasury.
func (s *Save) SetMoney(l Layout, amount uint32) error {
	if amount > MaxMoney {
		return fmt.Errorf("money must be at most %d, not %d", MaxMoney, amount)
	}
	binary.LittleEndian.PutUint32(s.data[l.Money:], amount)
	return nil
}

// Resources returns the warehouse, in the order of Resources.
func (s *Save) Resources(l Layout) [ResourceCount]uint16 {
	var out [ResourceCount]uint16
	for i := range out {
		out[i] = binary.BigEndian.Uint16(s.data[l.Resources+2*i:])
	}
	return out
}

// SetResource changes the stock of resource number index in Resources.
func (s *Save) SetResource(l Layout, index int, amount uint16) error {
	if index < 0 || index >= ResourceCount {
		return fmt.Errorf("there is no resource number %d", index)
	}
	if amount > MaxResource {
		return fmt.Errorf("%s must be at most %d, not %d", Resources[index].Label, MaxResource, amount)
	}
	binary.BigEndian.PutUint16(s.data[l.Resources+2*index:], amount)
	return nil
}

func (s *Save) tileStart() (int, error) {
	if s.tiles < 0 {
		return 0, errors.New("could not find the map in this saved game")
	}
	return s.tiles, nil
}

// RevealResources marks every hill, mountain, swamp and desert tile as
// prospected by nation, so the game shows that nation any minerals hidden
// there. It returns how many tiles changed.
func (s *Save) RevealResources(nation Nation) (int, error) {
	if nation.Index >= 7 {
		return 0, fmt.Errorf("%s cannot prospect, so its map cannot be revealed", nation.Name)
	}
	bit := byte(1) << nation.Index
	start, err := s.tileStart()
	if err != nil {
		return 0, err
	}
	changed := 0
	for t := range tileCount {
		r := start + t*tileSize
		if !prospectable(s.data[r+tileTerrain]) {
			continue
		}
		if s.data[r+tileProspected]&bit == 0 {
			s.data[r+tileProspected] |= bit
			changed++
		}
	}
	return changed, nil
}

// ExploreMap uncovers every tile of the map for nation, land and sea, as if
// its explorers and ships had been everywhere. It returns how many tiles
// changed.
func (s *Save) ExploreMap(nation Nation) (int, error) {
	if nation.Index >= 8 {
		return 0, fmt.Errorf("%s has no map of its own, so it cannot be explored", nation.Name)
	}
	bit := byte(1) << nation.Index
	start, err := s.tileStart()
	if err != nil {
		return 0, err
	}
	changed := 0
	for t := range tileCount {
		h := start + t*tileSize + tileHidden
		if s.data[h]&bit != 0 {
			s.data[h] &^= bit
			changed++
		}
	}
	return changed, nil
}

// tile returns the offset of the tile in row and column, counted from 0 at
// the top left.
func (s *Save) tile(row, column int) (int, error) {
	if row < 0 || row >= MapHeight || column < 0 || column >= MapWidth {
		return 0, fmt.Errorf("there is no tile at row %d, column %d", row, column)
	}
	start, err := s.tileStart()
	if err != nil {
		return 0, err
	}
	return start + (row*MapWidth+column)*tileSize, nil
}

// IsHidden reports whether the tile in row and column is still hidden from
// nation.
func (s *Save) IsHidden(nation Nation, row, column int) (bool, error) {
	r, err := s.tile(row, column)
	if err != nil {
		return false, err
	}
	return s.data[r+tileHidden]&(1<<nation.Index) != 0, nil
}

// IsProspectable reports whether an explorer can prospect the tile in row
// and column.
func (s *Save) IsProspectable(row, column int) (bool, error) {
	r, err := s.tile(row, column)
	if err != nil {
		return false, err
	}
	return prospectable(s.data[r+tileTerrain]), nil
}

// IsProspected reports whether nation has prospected the tile in row and
// column.
func (s *Save) IsProspected(nation Nation, row, column int) (bool, error) {
	r, err := s.tile(row, column)
	if err != nil {
		return false, err
	}
	return s.data[r+tileProspected]&(1<<nation.Index) != 0, nil
}

// findTiles finds the start of the map's tile records. The search must find
// exactly one place that fits; otherwise it returns -1.
func findTiles(data []byte) int {
	limit := min(len(data), tilesSearchLimit)
	found := -1
	for p := 1; p+len(tilesPrefix) < limit; p++ {
		if !bytes.Equal(data[p:p+len(tilesPrefix)], tilesPrefix) {
			continue
		}
		if data[p-1] > 1 || !endsName(data[:p-1]) {
			continue
		}
		t := p + len(tilesPrefix)
		if !looksLikeTiles(data, t) {
			continue
		}
		if found >= 0 {
			return -1
		}
		found = t
	}
	return found
}

func looksLikeTiles(data []byte, start int) bool {
	if start+tileCount*tileSize > len(data) {
		return false
	}
	filled := 0
	for t := range tileCount {
		r := start + t*tileSize
		all := true
		for _, b := range data[r+tileFillerStart : r+tileFillerEnd] {
			if b != 0xff {
				all = false
				break
			}
		}
		if all {
			filled++
		}
	}
	return filled*10 >= tileCount*9
}

func isNameByte(b byte) bool {
	return b == ' ' || (b >= 'a' && b <= 'z') || (b >= 'A' && b <= 'Z')
}

// endsName reports whether data ends with a length-prefixed name of letters
// and spaces.
func endsName(data []byte) bool {
	for n := 3; n <= 32; n++ {
		if len(data) <= n || int(data[len(data)-n-1]) != n {
			continue
		}
		ok := true
		for _, b := range data[len(data)-n:] {
			if !isNameByte(b) {
				ok = false
				break
			}
		}
		if ok {
			return true
		}
	}
	return false
}

// findNations finds the great powers' records:
// len name len name index(u16 le) ff ff.
func findNations(data []byte) []Nation {
	var nations []Nation
	for i := 0; i < len(data); {
		if n, ok := nationAt(data, i); ok {
			nations = append(nations, n)
			i = n.Body
		} else {
			i++
		}
	}
	return nations
}

func nationAt(data []byte, start int) (Nation, bool) {
	raw, index, body, ok := headerAt(data, start)
	if !ok {
		return Nation{}, false
	}
	name := strings.TrimLeft(raw, " ")
	if !slices.Contains(GreatPowers[:], name) {
		return Nation{}, false
	}
	return Nation{
		Name:     name,
		Index:    index,
		IsPlayer: strings.HasPrefix(raw, " "),
		Start:    start,
		Body:     body,
	}, true
}

// headerAt reads a record header of any nation, great power or not, at
// start. It returns the name as stored, the nation's index and the offset
// just past the header.
func headerAt(data []byte, start int) (name string, index uint16, body int, ok bool) {
	if start >= len(data) {
		return "", 0, 0, false
	}
	n := int(data[start])
	if n < 3 || n > 32 {
		return "", 0, 0, false
	}
	second := start + 1 + n
	after := second + 1 + n
	if after+4 > len(data) || int(data[second]) != n {
		return "", 0, 0, false
	}
	first := data[start+1 : second]
	if !bytes.Equal(first, data[second+1:after]) {
		return "", 0, 0, false
	}
	if data[after+2] != 0xff || data[after+3] != 0xff {
		return "", 0, 0, false
	}
	for _, b := range first {
		if !isNameByte(b) {
			return "", 0, 0, false
		}
	}
	return string(first), binary.LittleEndian.Uint16(data[after:]), after + 4, true
}
