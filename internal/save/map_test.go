package save

import "testing"

func mustMap(t *testing.T, g *Game) *Map {
	t.Helper()
	m, err := g.Map()
	if err != nil {
		t.Fatalf("Map() failed: %v", err)
	}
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
		if _, err := parseExample(t, file).Map(); err != nil {
			t.Errorf("%s: Map() failed: %v", file, err)
		}
	}
}

// The Detroit tile, where an English explorer found diamonds between the
// two Detroit examples.
const detroitRow, detroitColumn = 24, 23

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
		if got := tile.ProspectedBy(england); got != tt.want {
			t.Errorf("%s: Tile(%d, %d).ProspectedBy(England) = %v, want %v", tt.file, detroitRow, detroitColumn, got, tt.want)
		}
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
	if changed <= 300 {
		t.Fatalf("Reveal(England) = %d, want more than 300", changed)
	}

	prospectable := 0
	for row := range MapHeight {
		for col := range MapWidth {
			tile := m.Tile(row, col)
			if inGame.Tile(row, col).ProspectedBy(england) && !tile.ProspectedBy(england) {
				t.Errorf("Tile(%d, %d) was prospected in game but not by Reveal", row, col)
			}
			switch {
			case tile.Prospectable():
				prospectable++
				if !tile.ProspectedBy(england) {
					t.Errorf("Tile(%d, %d).ProspectedBy(England) = false after Reveal, want true", row, col)
				}
			case tile.ProspectedBy(england) != before.Tile(row, col).ProspectedBy(england):
				t.Errorf("Reveal changed Tile(%d, %d), which explorers cannot prospect", row, col)
			}
		}
	}
	if prospectable <= 500 {
		t.Errorf("%d tiles are prospectable, want more than 500", prospectable)
	}
	if !m.Tile(detroitRow, detroitColumn).Prospectable() {
		t.Errorf("Tile(%d, %d).Prospectable() = false, want true", detroitRow, detroitColumn)
	}

	const englandBit = 1 << 1
	checkBitChanges(t, original, g.Bytes(), changed, func(b byte) byte { return b | englandBit })

	if got := m.Reveal(england); got != 0 {
		t.Errorf("second Reveal(England) = %d, want 0", got)
	}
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
			if got := m.Tile(rc[0], rc[1]).HiddenFrom(england); got != tt.want {
				t.Errorf("%s: Tile(%d, %d).HiddenFrom(England) = %v, want %v", tt.file, rc[0], rc[1], got, tt.want)
			}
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
	if changed <= 1000 {
		t.Fatalf("Explore(England) = %d, want more than 1000", changed)
	}
	hidden := 0
	for tile := range m.Tiles() {
		if tile.HiddenFrom(england) {
			hidden++
		}
	}
	if hidden != 0 {
		t.Errorf("after Explore(England), %d tiles are hidden from England, want 0", hidden)
	}

	const englandBit = 1 << 1
	checkBitChanges(t, original, g.Bytes(), changed, func(b byte) byte { return b &^ englandBit })

	if got := m.Explore(england); got != 0 {
		t.Errorf("second Explore(England) = %d, want 0", got)
	}
}

// checkBitChanges checks that exactly want bytes differ between before and
// after, and that each changed byte is change of what it was.
func checkBitChanges(t *testing.T, before, after []byte, want int, change func(byte) byte) {
	t.Helper()
	got := 0
	for i := range before {
		if before[i] == after[i] {
			continue
		}
		got++
		if after[i] != change(before[i]) {
			t.Errorf("byte %#x changed from %#02x to %#02x, want %#02x", i, before[i], after[i], change(before[i]))
		}
	}
	if got != want {
		t.Errorf("%d bytes changed, want %d", got, want)
	}
}
