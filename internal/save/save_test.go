package save

import (
	"bytes"
	"errors"
	"os"
	"path/filepath"
	"slices"
	"testing"
)

// readExample returns an example save from the repository's examples
// folder.
func readExample(t *testing.T, name string) []byte {
	t.Helper()
	data, err := os.ReadFile(filepath.Join("..", "..", "examples", name))
	if err != nil {
		t.Fatal(err)
	}
	return data
}

// parseExample parses a copy of an example save.
func parseExample(t *testing.T, name string) *Game {
	t.Helper()
	g, err := Parse(readExample(t, name))
	if err != nil {
		t.Fatalf("Parse(%s) failed: %v", name, err)
	}
	return g
}

func mustPlayer(t *testing.T, g *Game) *Nation {
	t.Helper()
	n, err := g.Player()
	if err != nil {
		t.Fatalf("Player() failed: %v", err)
	}
	return n
}

// The examples described in examples/EXAMPLES.md.
var examples = []struct {
	file   string
	nation string
	money  int
	stock  map[Resource]int
}{
	{
		file:   "slot0.imp",
		nation: "England",
		money:  50_800,
		stock: map[Resource]int{
			Wool: 12, Timber: 27, Tin: 8, Copper: 8, IronOre: 40, Horses: 6,
			Fabric: 4, Lumber: 20, Paper: 10, Bronze: 12, CastIron: 15,
			Grain: 107, Livestock: 36, Fish: 65,
		},
	},
	{
		file:   "slot1.imp",
		nation: "France",
		money:  23_200,
		stock: map[Resource]int{
			Wool: 8, Timber: 16, Tin: 7, Copper: 7, IronOre: 30, Horses: 8,
			Fabric: 4, Lumber: 10, Paper: 9, Bronze: 8, CastIron: 12,
			Grain: 52, Livestock: 14, Fish: 36,
		},
	},
	{
		file:   "slot2.imp",
		nation: "Holland",
		money:  11_100,
		stock: map[Resource]int{
			Wool: 4, Timber: 22, Tin: 6, Copper: 6, IronOre: 18, Horses: 6,
			Fabric: 5, Lumber: 5, Paper: 5, Bronze: 4, CastIron: 9,
			Grain: 29, Livestock: 10, Fish: 18,
		},
	},
	{
		file:   "slot3.imp",
		nation: "Spain",
		money:  8_000,
		stock: map[Resource]int{
			Wool: 2, Timber: 12, Tin: 3, Copper: 3, IronOre: 15, Horses: 7,
			Fabric: 6, Lumber: 5, Paper: 2, Bronze: 2, CastIron: 5,
			Grain: 17, Livestock: 7, Fish: 13,
		},
	},
	{
		// A later game, in which the warehouse is further from the treasury.
		file:   "slot0-explored.imp",
		nation: "England",
		money:  605_086,
		stock: map[Resource]int{
			Wool: 9953, Timber: 9889, Tin: 9966, Copper: 9932, IronOre: 9873,
			Coal: 9995, Cotton: 9999, SugarCane: 9879, Tobacco: 9999, Fur: 9999,
			Horses: 9998, Fabric: 9999, Lumber: 9947, Paper: 9971, Bronze: 9999,
			CastIron: 9975, Steel: 9999, RefinedSugar: 9932, Cigars: 9999,
			Hats: 9999, Grain: 9983, Livestock: 9999, Fish: 9740,
		},
	},
}

func TestPlayer(t *testing.T) {
	for _, ex := range examples {
		t.Run(ex.file, func(t *testing.T) {
			n := mustPlayer(t, parseExample(t, ex.file))
			if n.Name != ex.nation {
				t.Errorf("Player().Name = %q, want %q", n.Name, ex.nation)
			}
			if got := n.Money(); got != ex.money {
				t.Errorf("Money() = %d, want %d", got, ex.money)
			}
			for r := range NumResources {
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
			g := parseExample(t, ex.file)
			if got := g.Nations(); !slices.Equal(got, greatPowers) {
				t.Errorf("Nations() = %v, want %v", got, greatPowers)
			}
			// Every great power's warehouse can be found. In slot2.imp Sweden
			// has the same money as the player, so searching for the amount
			// alone would find the wrong nation.
			for _, name := range greatPowers {
				n, err := g.Nation(name)
				if err != nil {
					t.Errorf("Nation(%q) failed: %v", name, err)
					continue
				}
				if got, want := n.Player, name == ex.nation; got != want {
					t.Errorf("Nation(%q).Player = %v, want %v", name, got, want)
				}
			}
		})
	}
}

func TestNation(t *testing.T) {
	g := parseExample(t, "slot2.imp")
	tests := []struct {
		name    string
		want    string
		wantErr error
	}{
		{name: "Sweden", want: "Sweden"},
		{name: " sweden", want: "Sweden"},
		{name: "HOLLAND", want: "Holland"},
		{name: "Prussia", wantErr: ErrUnknownNation},
	}
	for _, tt := range tests {
		n, err := g.Nation(tt.name)
		if !errors.Is(err, tt.wantErr) {
			t.Errorf("Nation(%q) error = %v, want %v", tt.name, err, tt.wantErr)
			continue
		}
		if err == nil && n.Name != tt.want {
			t.Errorf("Nation(%q).Name = %q, want %q", tt.name, n.Name, tt.want)
		}
	}
}

func TestSetMoneyAndSetStock(t *testing.T) {
	for _, ex := range examples {
		t.Run(ex.file, func(t *testing.T) {
			original := readExample(t, ex.file)
			g := parseExample(t, ex.file)
			n := mustPlayer(t, g)
			if err := n.SetMoney(1_234_567); err != nil {
				t.Fatalf("SetMoney(1234567) failed: %v", err)
			}
			for r := range NumResources {
				if err := n.SetStock(r, 500+int(r)); err != nil {
					t.Fatalf("SetStock(%v, %d) failed: %v", r, 500+int(r), err)
				}
			}

			reread, err := Parse(bytes.Clone(g.Bytes()))
			if err != nil {
				t.Fatalf("Parse(changed save) failed: %v", err)
			}
			n2 := mustPlayer(t, reread)
			if got := n2.Money(); got != 1_234_567 {
				t.Errorf("Money() after SetMoney(1234567) = %d, want 1234567", got)
			}
			for r := range NumResources {
				if got, want := n2.Stock(r), 500+int(r); got != want {
					t.Errorf("Stock(%v) after SetStock = %d, want %d", r, got, want)
				}
			}

			// Only the treasury and the warehouse change.
			for i := range original {
				inMoney := i >= n.money && i < n.money+moneySize
				inWarehouse := i >= n.warehouse && i < n.warehouse+warehouseSize
				if original[i] != g.Bytes()[i] && !inMoney && !inWarehouse {
					t.Errorf("byte %#x changed from %#02x to %#02x", i, original[i], g.Bytes()[i])
				}
			}
		})
	}
}

func TestSetOutOfRange(t *testing.T) {
	n := mustPlayer(t, parseExample(t, "slot0.imp"))
	// 6,710,886 breaks the research spending buttons in game.
	for _, amount := range []int{-1, MaxMoney + 1, 6_710_886, 1 << 32} {
		if err := n.SetMoney(amount); !errors.Is(err, ErrRange) {
			t.Errorf("SetMoney(%d) = %v, want %v", amount, err, ErrRange)
		}
	}
	if err := n.SetMoney(MaxMoney); err != nil {
		t.Errorf("SetMoney(%d) = %v, want nil", MaxMoney, err)
	}
	for _, amount := range []int{-1, MaxStock + 1, 40_000} {
		if err := n.SetStock(Wool, amount); !errors.Is(err, ErrRange) {
			t.Errorf("SetStock(Wool, %d) = %v, want %v", amount, err, ErrRange)
		}
	}
}

func TestParseNotSave(t *testing.T) {
	for _, data := range []string{"", "not a save", "IBMAa"} {
		if _, err := Parse([]byte(data)); !errors.Is(err, ErrNotSave) {
			t.Errorf("Parse(%q) error = %v, want %v", data, err, ErrNotSave)
		}
	}
}

func TestResourceString(t *testing.T) {
	tests := []struct {
		r    Resource
		want string
	}{
		{Wool, "Wool"},
		{IronOre, "Iron ore"},
		{RefinedSugar, "Refined sugar"},
		{Livestock, "Livestock"},
		{NumResources, "Resource(23)"},
	}
	for _, tt := range tests {
		if got := tt.r.String(); got != tt.want {
			t.Errorf("Resource(%d).String() = %q, want %q", int(tt.r), got, tt.want)
		}
	}
}
