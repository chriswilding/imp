package save

import (
	"bytes"
	"os"
	"path/filepath"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

// readExample returns an example save from the repository's examples
// folder.
func readExample(t *testing.T, name string) []byte {
	t.Helper()
	data, err := os.ReadFile(filepath.Join("..", "..", "examples", name))
	require.NoError(t, err)
	return data
}

// parseExample parses an example save.
func parseExample(t *testing.T, name string) *Game {
	t.Helper()
	g, err := Parse(readExample(t, name))
	require.NoError(t, err, "Parse(%s)", name)
	return g
}

func mustPlayer(t *testing.T, g *Game) *Nation {
	t.Helper()
	n, err := g.Player()
	require.NoError(t, err, "Player()")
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
			assert.Equal(t, ex.nation, n.Name, "Player().Name")
			assert.Equal(t, ex.money, n.Money(), "Money()")
			for r := range NumResources {
				assert.Equal(t, ex.stock[r], n.Stock(r), "Stock(%v)", r)
			}
		})
	}
}

func TestNations(t *testing.T) {
	for _, ex := range examples {
		t.Run(ex.file, func(t *testing.T) {
			g := parseExample(t, ex.file)
			assert.Equal(t, greatPowers, g.Nations(), "Nations()")
			// Every great power's warehouse can be found. In slot2.imp Sweden
			// has the same money as the player, so searching for the amount
			// alone would find the wrong nation.
			for _, name := range greatPowers {
				n, err := g.Nation(name)
				if assert.NoError(t, err, "Nation(%q)", name) {
					assert.Equal(t, name == ex.nation, n.Player, "Nation(%q).Player", name)
				}
			}
		})
	}
}

func TestNation(t *testing.T) {
	g := parseExample(t, "slot2.imp")
	tests := []struct {
		desc    string
		name    string
		want    string
		wantErr error
	}{
		{desc: "Exact", name: "Sweden", want: "Sweden"},
		{desc: "LowerCaseWithSpace", name: " sweden", want: "Sweden"},
		{desc: "UpperCase", name: "HOLLAND", want: "Holland"},
		{desc: "NotAGreatPower", name: "Prussia", wantErr: ErrUnknownNation},
	}
	for _, tt := range tests {
		t.Run(tt.desc, func(t *testing.T) {
			n, err := g.Nation(tt.name)
			if tt.wantErr != nil {
				require.ErrorIs(t, err, tt.wantErr, "Nation(%q)", tt.name)
				return
			}
			require.NoError(t, err, "Nation(%q)", tt.name)
			assert.Equal(t, tt.want, n.Name, "Nation(%q).Name", tt.name)
		})
	}
}

func TestSetMoneyAndSetStock(t *testing.T) {
	for _, ex := range examples {
		t.Run(ex.file, func(t *testing.T) {
			original := readExample(t, ex.file)
			g := parseExample(t, ex.file)
			n := mustPlayer(t, g)
			require.NoError(t, n.SetMoney(1_234_567), "SetMoney(1234567)")
			for r := range NumResources {
				require.NoError(t, n.SetStock(r, 500+int(r)), "SetStock(%v, %d)", r, 500+int(r))
			}

			reread, err := Parse(bytes.Clone(g.Bytes()))
			require.NoError(t, err, "Parse(changed save)")
			n2 := mustPlayer(t, reread)
			assert.Equal(t, 1_234_567, n2.Money(), "Money() after SetMoney")
			for r := range NumResources {
				assert.Equal(t, 500+int(r), n2.Stock(r), "Stock(%v) after SetStock", r)
			}

			// Only the treasury and the warehouse change.
			for i := range original {
				inMoney := i >= n.money && i < n.money+moneySize
				inWarehouse := i >= n.warehouse && i < n.warehouse+warehouseSize
				if !inMoney && !inWarehouse {
					assert.Equal(t, original[i], g.Bytes()[i], "byte %#x", i)
				}
			}
		})
	}
}

func TestSetOutOfRange(t *testing.T) {
	n := mustPlayer(t, parseExample(t, "slot0.imp"))
	// 6,710,886 breaks the research spending buttons in game.
	for _, amount := range []int{-1, MaxMoney + 1, 6_710_886, 1 << 32} {
		require.ErrorIs(t, n.SetMoney(amount), ErrRange, "SetMoney(%d)", amount)
	}
	require.NoError(t, n.SetMoney(MaxMoney), "SetMoney(%d)", MaxMoney)
	for _, amount := range []int{-1, MaxStock + 1, 40_000} {
		require.ErrorIs(t, n.SetStock(Wool, amount), ErrRange, "SetStock(Wool, %d)", amount)
	}
}

func TestCheck(t *testing.T) {
	for _, amount := range []int{0, MaxMoney} {
		require.NoError(t, CheckMoney(amount), "CheckMoney(%d)", amount)
	}
	for _, amount := range []int{-1, MaxMoney + 1} {
		require.ErrorIs(t, CheckMoney(amount), ErrRange, "CheckMoney(%d)", amount)
	}
	for _, amount := range []int{0, MaxStock} {
		require.NoError(t, CheckStock(Coal, amount), "CheckStock(Coal, %d)", amount)
	}
	for _, amount := range []int{-1, MaxStock + 1} {
		require.ErrorIs(t, CheckStock(Coal, amount), ErrRange, "CheckStock(Coal, %d)", amount)
	}
}

func TestParseNotSave(t *testing.T) {
	for _, data := range []string{"", "not a save", "IBMAa"} {
		_, err := Parse([]byte(data))
		assert.ErrorIs(t, err, ErrNotSave, "Parse(%q)", data)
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
		assert.Equal(t, tt.want, tt.r.String(), "Resource(%d).String()", int(tt.r))
	}
}
