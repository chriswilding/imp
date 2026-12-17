package save_test

import (
	"bytes"
	"errors"
	"os"
	"path/filepath"
	"slices"
	"testing"

	"github.com/chriswilding/imp/go/save"
)

// read returns an example save from the repository's examples folder.
func read(t *testing.T, name string) []byte {
	t.Helper()
	data, err := os.ReadFile(filepath.Join("..", "..", "examples", name))
	if err != nil {
		t.Fatal(err)
	}
	return data
}

func parse(t *testing.T, name string) *save.Game {
	t.Helper()
	return parseBytes(t, read(t, name))
}

// parseBytes parses a copy of data, so that changes to the game leave data
// as it was.
func parseBytes(t *testing.T, data []byte) *save.Game {
	t.Helper()
	g, err := save.Parse(bytes.Clone(data))
	if err != nil {
		t.Fatalf("Parse: %v", err)
	}
	return g
}

func player(t *testing.T, g *save.Game) *save.Nation {
	t.Helper()
	n, err := g.Player()
	if err != nil {
		t.Fatalf("Player: %v", err)
	}
	return n
}

// The examples described in examples/EXAMPLES.md.
var examples = []struct {
	file   string
	nation string
	money  int
	stock  map[save.Resource]int
}{
	{"slot0.imp", "England", 50_800, map[save.Resource]int{
		save.Wool: 12, save.Timber: 27, save.Tin: 8, save.Copper: 8, save.IronOre: 40,
		save.Horses: 6, save.Fabric: 4, save.Lumber: 20, save.Paper: 10, save.Bronze: 12,
		save.CastIron: 15, save.Grain: 107, save.Livestock: 36, save.Fish: 65,
	}},
	{"slot1.imp", "France", 23_200, map[save.Resource]int{
		save.Wool: 8, save.Timber: 16, save.Tin: 7, save.Copper: 7, save.IronOre: 30,
		save.Horses: 8, save.Fabric: 4, save.Lumber: 10, save.Paper: 9, save.Bronze: 8,
		save.CastIron: 12, save.Grain: 52, save.Livestock: 14, save.Fish: 36,
	}},
	{"slot2.imp", "Holland", 11_100, map[save.Resource]int{
		save.Wool: 4, save.Timber: 22, save.Tin: 6, save.Copper: 6, save.IronOre: 18,
		save.Horses: 6, save.Fabric: 5, save.Lumber: 5, save.Paper: 5, save.Bronze: 4,
		save.CastIron: 9, save.Grain: 29, save.Livestock: 10, save.Fish: 18,
	}},
	{"slot3.imp", "Spain", 8_000, map[save.Resource]int{
		save.Wool: 2, save.Timber: 12, save.Tin: 3, save.Copper: 3, save.IronOre: 15,
		save.Horses: 7, save.Fabric: 6, save.Lumber: 5, save.Paper: 2, save.Bronze: 2,
		save.CastIron: 5, save.Grain: 17, save.Livestock: 7, save.Fish: 13,
	}},
	// A later game, in which the warehouse is further from the treasury.
	{"slot0-explored.imp", "England", 605_086, map[save.Resource]int{
		save.Wool: 9953, save.Timber: 9889, save.Tin: 9966, save.Copper: 9932,
		save.IronOre: 9873, save.Coal: 9995, save.Cotton: 9999, save.SugarCane: 9879,
		save.Tobacco: 9999, save.Fur: 9999, save.Horses: 9998, save.Fabric: 9999,
		save.Lumber: 9947, save.Paper: 9971, save.Bronze: 9999, save.CastIron: 9975,
		save.Steel: 9999, save.RefinedSugar: 9932, save.Cigars: 9999, save.Hats: 9999,
		save.Grain: 9983, save.Livestock: 9999, save.Fish: 9740,
	}},
}

func TestPlayer(t *testing.T) {
	for _, ex := range examples {
		t.Run(ex.file, func(t *testing.T) {
			n := player(t, parse(t, ex.file))
			if n.Name != ex.nation {
				t.Errorf("player is %s, want %s", n.Name, ex.nation)
			}
			if got := n.Money(); got != ex.money {
				t.Errorf("Money() = %d, want %d", got, ex.money)
			}
			for r := range save.NumResources {
				if got, want := n.Stock(r), ex.stock[r]; got != want {
					t.Errorf("Stock(%v) = %d, want %d", r, got, want)
				}
			}
		})
	}
}

func TestNations(t *testing.T) {
	for _, ex := range examples {
		t.Run(ex.file, func(t *testing.T) {
			g := parse(t, ex.file)
			if got := g.Nations(); !slices.Equal(got, save.GreatPowers) {
				t.Errorf("Nations() = %v, want %v", got, save.GreatPowers)
			}
			// Every great power's warehouse can be found. In slot2.imp Sweden
			// has the same money as the player, so searching for the amount
			// alone would find the wrong nation.
			for _, name := range save.GreatPowers {
				n, err := g.Nation(name)
				if err != nil {
					t.Errorf("Nation(%q): %v", name, err)
					continue
				}
				if n.Player != (name == ex.nation) {
					t.Errorf("%s.Player = %v", name, n.Player)
				}
			}
		})
	}
}

func TestNationIgnoresCase(t *testing.T) {
	g := parse(t, "slot2.imp")
	n, err := g.Nation(" sweden")
	if err != nil || n.Name != "Sweden" {
		t.Errorf(`Nation(" sweden") = %v, %v`, n, err)
	}
	if _, err := g.Nation("Prussia"); !errors.Is(err, save.ErrUnknownNation) {
		t.Errorf("Nation(Prussia) error = %v, want ErrUnknownNation", err)
	}
}

func TestSetChangesOnlyTheTreasuryAndWarehouse(t *testing.T) {
	for _, ex := range examples {
		t.Run(ex.file, func(t *testing.T) {
			original := read(t, ex.file)
			g := parseBytes(t, original)
			n := player(t, g)
			if err := n.SetMoney(1_234_567); err != nil {
				t.Fatal(err)
			}
			for r := range save.NumResources {
				if err := n.SetStock(r, 500+int(r)); err != nil {
					t.Fatal(err)
				}
			}

			reread := player(t, parseBytes(t, g.Bytes()))
			if got := reread.Money(); got != 1_234_567 {
				t.Errorf("Money() = %d after SetMoney", got)
			}
			for r := range save.NumResources {
				if got := reread.Stock(r); got != 500+int(r) {
					t.Errorf("Stock(%v) = %d after SetStock", r, got)
				}
			}

			// Only the 4 treasury bytes and 46 warehouse bytes may change.
			if changed := countDiffs(original, g.Bytes()); changed > 4+46 {
				t.Errorf("%d bytes changed", changed)
			}
		})
	}
}

func countDiffs(a, b []byte) int {
	n := 0
	for i := range a {
		if a[i] != b[i] {
			n++
		}
	}
	return n
}

func TestSetRefusesAmountsOutOfRange(t *testing.T) {
	n := player(t, parse(t, "slot0.imp"))
	for _, amount := range []int{-1, save.MaxMoney + 1, 6_710_886, 1 << 32} {
		if err := n.SetMoney(amount); !errors.Is(err, save.ErrRange) {
			t.Errorf("SetMoney(%d) error = %v, want ErrRange", amount, err)
		}
	}
	if err := n.SetMoney(save.MaxMoney); err != nil {
		t.Errorf("SetMoney(MaxMoney): %v", err)
	}
	for _, amount := range []int{-1, save.MaxStock + 1, 40_000} {
		if err := n.SetStock(save.Wool, amount); !errors.Is(err, save.ErrRange) {
			t.Errorf("SetStock(Wool, %d) error = %v, want ErrRange", amount, err)
		}
	}
}

func TestParseRejectsOtherFiles(t *testing.T) {
	for _, data := range []string{"", "not a save", "IBMAa"} {
		if _, err := save.Parse([]byte(data)); !errors.Is(err, save.ErrNotSave) {
			t.Errorf("Parse(%q) error = %v, want ErrNotSave", data, err)
		}
	}
}

func TestResourceNames(t *testing.T) {
	tests := []struct {
		r         save.Resource
		name, key string
	}{
		{save.Wool, "Wool", "wool"},
		{save.IronOre, "Iron ore", "iron-ore"},
		{save.RefinedSugar, "Refined sugar", "refined-sugar"},
		{save.Livestock, "Livestock", "livestock"},
		{save.NumResources, "Resource(23)", "resource(23)"},
	}
	for _, tt := range tests {
		if got := tt.r.String(); got != tt.name {
			t.Errorf("String() = %q, want %q", got, tt.name)
		}
		if got := tt.r.Key(); got != tt.key {
			t.Errorf("Key() = %q, want %q", got, tt.key)
		}
	}
}
