package save_test

import (
	"testing"

	"github.com/chriswilding/imp/go/save"
)

func gameMap(t *testing.T, g *save.Game) *save.Map {
	t.Helper()
	m, err := g.Map()
	if err != nil {
		t.Fatal(err)
	}
	return m
}

func TestMapIsFoundInEveryExample(t *testing.T) {
	for _, file := range []string{
		"slot0.imp", "slot1.imp", "slot2.imp", "slot3.imp", "slot0-explored.imp",
		"detroit-before-prospecting.imp", "detroit-after-prospecting.imp",
		"cuzco-before-exploring.imp", "cuzco-after-exploring.imp",
	} {
		if _, err := parse(t, file).Map(); err != nil {
			t.Errorf("%s: %v", file, err)
		}
	}
}

// The Detroit tile, where an English explorer found diamonds between the
// two Detroit examples.
const detroitRow, detroitColumn = 24, 23

func TestProspectingDetroitSetsEnglandsBit(t *testing.T) {
	before := parse(t, "detroit-before-prospecting.imp")
	after := parse(t, "detroit-after-prospecting.imp")
	england := player(t, before)

	if gameMap(t, before).Tile(detroitRow, detroitColumn).ProspectedBy(england) {
		t.Error("Detroit prospected before")
	}
	if !gameMap(t, after).Tile(detroitRow, detroitColumn).ProspectedBy(england) {
		t.Error("Detroit not prospected after")
	}
}

func TestReveal(t *testing.T) {
	original := read(t, "detroit-before-prospecting.imp")
	g := parseBytes(t, original)
	england := player(t, g)
	m := gameMap(t, g)
	before := gameMap(t, parse(t, "detroit-before-prospecting.imp"))
	inGame := gameMap(t, parse(t, "detroit-after-prospecting.imp"))

	changed := m.Reveal(england)
	if changed <= 300 {
		t.Fatalf("Reveal changed only %d tiles", changed)
	}

	prospectable := 0
	for row := range save.MapHeight {
		for col := range save.MapWidth {
			tile := m.Tile(row, col)
			if inGame.Tile(row, col).ProspectedBy(england) && !tile.ProspectedBy(england) {
				t.Errorf("%d,%d: prospected in game but not by Reveal", row, col)
			}
			switch {
			case tile.Prospectable():
				prospectable++
				if !tile.ProspectedBy(england) {
					t.Errorf("%d,%d: not prospected", row, col)
				}
			case tile.ProspectedBy(england) != before.Tile(row, col).ProspectedBy(england):
				t.Errorf("%d,%d: changed, but explorers cannot prospect it", row, col)
			}
		}
	}
	if prospectable <= 500 {
		t.Errorf("only %d prospectable tiles", prospectable)
	}
	if !m.Tile(detroitRow, detroitColumn).Prospectable() {
		t.Error("Detroit is not prospectable")
	}

	// Only England's bit is set, once per changed tile.
	assertOnlyBitChanged(t, original, g.Bytes(), changed, func(b byte) byte { return b | 0x02 })

	if n := m.Reveal(england); n != 0 {
		t.Errorf("second Reveal changed %d tiles", n)
	}
}

// Two tiles near Cuzco that an English explorer uncovered between the two
// Cuzco examples.
var cuzco = [][2]int{{21, 19}, {21, 20}}

func TestExploringNearCuzcoClearsEnglandsBit(t *testing.T) {
	before := gameMap(t, parse(t, "cuzco-before-exploring.imp"))
	after := gameMap(t, parse(t, "cuzco-after-exploring.imp"))
	england := player(t, parse(t, "cuzco-before-exploring.imp"))
	for _, rc := range cuzco {
		if !before.Tile(rc[0], rc[1]).HiddenFrom(england) {
			t.Errorf("%v not hidden before", rc)
		}
		if after.Tile(rc[0], rc[1]).HiddenFrom(england) {
			t.Errorf("%v hidden after", rc)
		}
	}
}

func TestExplore(t *testing.T) {
	original := read(t, "cuzco-before-exploring.imp")
	g := parseBytes(t, original)
	england := player(t, g)
	m := gameMap(t, g)

	changed := m.Explore(england)
	if changed <= 1000 {
		t.Fatalf("Explore changed only %d tiles", changed)
	}
	for tile := range m.Tiles() {
		if tile.HiddenFrom(england) {
			t.Fatal("a tile is still hidden")
		}
	}

	// Only England's bit is cleared, once per changed tile.
	assertOnlyBitChanged(t, original, g.Bytes(), changed, func(b byte) byte { return b &^ 0x02 })

	if n := m.Explore(england); n != 0 {
		t.Errorf("second Explore changed %d tiles", n)
	}
}

func assertOnlyBitChanged(t *testing.T, before, after []byte, want int, change func(byte) byte) {
	t.Helper()
	if len(before) != len(after) {
		t.Fatalf("length changed from %d to %d", len(before), len(after))
	}
	diffs := 0
	for i := range before {
		if before[i] == after[i] {
			continue
		}
		diffs++
		if after[i] != change(before[i]) {
			t.Errorf("byte %#x: %#02x became %#02x", i, before[i], after[i])
		}
	}
	if diffs != want {
		t.Errorf("%d bytes changed, want %d", diffs, want)
	}
}
