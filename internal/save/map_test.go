package save

import (
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func mustMap(t *testing.T, g *Game) *Map {
	t.Helper()
	m, err := g.Map()
	require.NoError(t, err, "Map()")
	return m
}

func TestMap(t *testing.T) {
	for _, file := range []string{
		"slot0.imp",
		"slot1.imp",
		"slot2.imp",
		"slot3.imp",
		"slot0-explored.imp",
		"detroit-before-prospecting.imp",
		"detroit-after-prospecting.imp",
		"cuzco-before-exploring.imp",
		"cuzco-after-exploring.imp",
	} {
		_, err := parseExample(t, file).Map()
		assert.NoError(t, err, "%s: Map()", file)
	}
}

// The Detroit tile, where an English explorer found diamonds between the
// two Detroit examples.
const detroitRow, detroitColumn = 24, 23

// englandBit is England's bit in a tile's per-nation bitmasks.
const englandBit = 1 << 1

func TestTileProspectedBy(t *testing.T) {
	tests := []struct {
		file string
		want bool
	}{
		{"detroit-before-prospecting.imp", false},
		{"detroit-after-prospecting.imp", true},
	}
	for _, tt := range tests {
		g := parseExample(t, tt.file)
		england := mustPlayer(t, g)
		tile := mustMap(t, g).Tile(detroitRow, detroitColumn)
		assert.Equal(t, tt.want, tile.ProspectedBy(england),
			"%s: Tile(%d, %d).ProspectedBy(England)", tt.file, detroitRow, detroitColumn)
	}
}

func TestReveal(t *testing.T) {
	const file = "detroit-before-prospecting.imp"
	original := readExample(t, file)
	g := parseExample(t, file)
	england := mustPlayer(t, g)
	m := mustMap(t, g)
	before := mustMap(t, parseExample(t, file))
	inGame := mustMap(t, parseExample(t, "detroit-after-prospecting.imp"))

	changed := m.Reveal(england)
	require.Greater(t, changed, 300, "Reveal(England)")

	prospectable := 0
	for row := range MapHeight {
		for col := range MapWidth {
			tile := m.Tile(row, col)
			if inGame.Tile(row, col).ProspectedBy(england) {
				assert.True(t, tile.ProspectedBy(england), "Tile(%d, %d) was prospected in game but not by Reveal", row, col)
			}
			if tile.Prospectable() {
				prospectable++
				assert.True(t, tile.ProspectedBy(england), "Tile(%d, %d).ProspectedBy(England) after Reveal", row, col)
			} else {
				assert.Equal(t, before.Tile(row, col).ProspectedBy(england), tile.ProspectedBy(england),
					"Reveal changed Tile(%d, %d), which explorers cannot prospect", row, col)
			}
		}
	}
	assert.Greater(t, prospectable, 500, "prospectable tiles")
	assert.True(t, m.Tile(detroitRow, detroitColumn).Prospectable(), "Tile(%d, %d).Prospectable()", detroitRow, detroitColumn)

	assertBitChanges(t, original, g.Bytes(), changed, func(b byte) byte { return b | englandBit })
	assert.Zero(t, m.Reveal(england), "second Reveal(England)")
}

func TestTileHiddenFrom(t *testing.T) {
	// Two tiles near Cuzco that an English explorer uncovered between the
	// two Cuzco examples.
	tiles := [][2]int{{21, 19}, {21, 20}}
	tests := []struct {
		file string
		want bool
	}{
		{"cuzco-before-exploring.imp", true},
		{"cuzco-after-exploring.imp", false},
	}
	for _, tt := range tests {
		g := parseExample(t, tt.file)
		england := mustPlayer(t, g)
		m := mustMap(t, g)
		for _, rc := range tiles {
			assert.Equal(t, tt.want, m.Tile(rc[0], rc[1]).HiddenFrom(england),
				"%s: Tile(%d, %d).HiddenFrom(England)", tt.file, rc[0], rc[1])
		}
	}
}

func TestExplore(t *testing.T) {
	const file = "cuzco-before-exploring.imp"
	original := readExample(t, file)
	g := parseExample(t, file)
	england := mustPlayer(t, g)
	m := mustMap(t, g)

	changed := m.Explore(england)
	require.Greater(t, changed, 1000, "Explore(England)")
	hidden := 0
	for tile := range m.Tiles() {
		if tile.HiddenFrom(england) {
			hidden++
		}
	}
	assert.Zero(t, hidden, "tiles hidden from England after Explore")

	assertBitChanges(t, original, g.Bytes(), changed, func(b byte) byte { return b &^ englandBit })
	assert.Zero(t, m.Explore(england), "second Explore(England)")
}

// assertBitChanges checks that exactly want bytes differ between before and
// after, and that each changed byte is change of what it was.
func assertBitChanges(t *testing.T, before, after []byte, want int, change func(byte) byte) {
	t.Helper()
	require.Len(t, after, len(before), "changed save length")
	got := 0
	for i := range before {
		if before[i] != after[i] {
			got++
			assert.Equal(t, change(before[i]), after[i], "byte %#x", i)
		}
	}
	assert.Equal(t, want, got, "bytes changed")
}
