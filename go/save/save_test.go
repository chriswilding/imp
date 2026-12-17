package save

import (
	"os"
	"path/filepath"
	"slices"
	"testing"
)

// examplePath returns the path of an example save in the repository's
// examples/ folder.
func examplePath(file string) string {
	return filepath.Join("..", "..", "examples", file)
}

func read(t *testing.T, file string) []byte {
	t.Helper()
	data, err := os.ReadFile(examplePath(file))
	if err != nil {
		t.Fatal(err)
	}
	return data
}

func load(t *testing.T, file string) *Save {
	t.Helper()
	s, err := FromBytes(read(t, file))
	if err != nil {
		t.Fatalf("%s: %v", file, err)
	}
	return s
}

func player(t *testing.T, s *Save) Nation {
	t.Helper()
	n, err := s.Player()
	if err != nil {
		t.Fatal(err)
	}
	return n
}

func layout(t *testing.T, s *Save, n Nation) Layout {
	t.Helper()
	l, err := s.Layout(n)
	if err != nil {
		t.Fatal(err)
	}
	return l
}

type example struct {
	file   string
	nation string
	money  uint32
	// In the order of examples/EXAMPLES.md, which lists livestock before fish.
	resources [23]uint16
}

var examples = []example{
	{"slot0.imp", "England", 50_800, [23]uint16{12, 27, 8, 8, 40, 0, 0, 0, 0, 0, 6, 4, 20, 10, 12, 15, 0, 0, 0, 0, 107, 36, 65}},
	{"slot1.imp", "France", 23_200, [23]uint16{8, 16, 7, 7, 30, 0, 0, 0, 0, 0, 8, 4, 10, 9, 8, 12, 0, 0, 0, 0, 52, 14, 36}},
	{"slot2.imp", "Holland", 11_100, [23]uint16{4, 22, 6, 6, 18, 0, 0, 0, 0, 0, 6, 5, 5, 5, 4, 9, 0, 0, 0, 0, 29, 10, 18}},
	{"slot3.imp", "Spain", 8_000, [23]uint16{2, 12, 3, 3, 15, 0, 0, 0, 0, 0, 7, 6, 5, 2, 2, 5, 0, 0, 0, 0, 17, 7, 13}},
	// A later game, in which the warehouse is further from the treasury.
	{"slot0-explored.imp", "England", 605_086, [23]uint16{
		9953, 9889, 9966, 9932, 9873, 9995, 9999, 9879, 9999, 9999, 9998, 9999, 9947, 9971,
		9999, 9975, 9999, 9932, 9999, 9999, 9983, 9999, 9740,
	}},
}

// The resource names in the order EXAMPLES.md lists them.
var examplesOrder = []string{
	"wool", "timber", "tin", "copper", "iron-ore", "coal", "cotton", "sugar-cane",
	"tobacco", "fur", "horses", "fabric", "lumber", "paper", "bronze", "cast-iron",
	"steel", "refined-sugar", "cigars", "hats", "grain", "livestock", "fish",
}

func (e example) expected(key string) uint16 {
	return e.resources[slices.Index(examplesOrder, key)]
}

func TestFindsThePlayerMoneyAndResources(t *testing.T) {
	for _, ex := range examples {
		s := load(t, ex.file)
		p := player(t, s)
		if p.Name != ex.nation {
			t.Errorf("%s: player is %s, want %s", ex.file, p.Name, ex.nation)
		}
		l := layout(t, s, p)
		if got := s.Money(l); got != ex.money {
			t.Errorf("%s: money %d, want %d", ex.file, got, ex.money)
		}
		got := s.Resources(l)
		for i, r := range Resources {
			if want := ex.expected(r.Key); got[i] != want {
				t.Errorf("%s %s: %d, want %d", ex.file, r.Key, got[i], want)
			}
		}
	}
}

func TestFindsAllSixGreatPowers(t *testing.T) {
	for _, ex := range examples {
		s := load(t, ex.file)
		var names []string
		players := 0
		for _, n := range s.Nations() {
			names = append(names, n.Name)
			if n.IsPlayer {
				players++
			}
		}
		if !slices.Equal(names, GreatPowers[:]) {
			t.Errorf("%s: nations %v", ex.file, names)
		}
		if players != 1 {
			t.Errorf("%s: %d players", ex.file, players)
		}
	}
}

func TestFindsEveryGreatPowerWarehouse(t *testing.T) {
	// In slot2.imp Sweden has the same money as the player, so searching for
	// the value alone would find the wrong nation.
	for _, ex := range examples {
		s := load(t, ex.file)
		for _, n := range s.Nations() {
			if _, err := s.Layout(n); err != nil {
				t.Errorf("%s %s: %v", ex.file, n.Name, err)
			}
		}
	}
}

func TestEditsChangeOnlyTheNamedBytes(t *testing.T) {
	for _, ex := range examples {
		original := read(t, ex.file)
		s, err := FromBytes(slices.Clone(original))
		if err != nil {
			t.Fatal(err)
		}
		l := layout(t, s, player(t, s))
		if err := s.SetMoney(l, 1_234_567); err != nil {
			t.Fatal(err)
		}
		for i := range ResourceCount {
			if err := s.SetResource(l, i, 500+uint16(i)); err != nil {
				t.Fatal(err)
			}
		}

		reread, err := FromBytes(slices.Clone(s.Bytes()))
		if err != nil {
			t.Fatal(err)
		}
		l2 := layout(t, reread, player(t, reread))
		if l != l2 {
			t.Errorf("%s: layout moved from %+v to %+v", ex.file, l, l2)
		}
		if got := reread.Money(l2); got != 1_234_567 {
			t.Errorf("%s: money %d", ex.file, got)
		}
		for i, got := range reread.Resources(l2) {
			if got != 500+uint16(i) {
				t.Errorf("%s: resource %d is %d", ex.file, i, got)
			}
		}

		if len(original) != len(s.Bytes()) {
			t.Fatalf("%s: length changed", ex.file)
		}
		for i := range original {
			if original[i] == s.Bytes()[i] {
				continue
			}
			inMoney := i >= l.Money && i < l.Money+4
			inResources := i >= l.Resources && i < l.Resources+2*ResourceCount
			if !inMoney && !inResources {
				t.Errorf("%s: byte %#x changed", ex.file, i)
			}
		}
	}
}

func TestRejectsValuesOutOfRange(t *testing.T) {
	s := load(t, "slot0.imp")
	l := layout(t, s, player(t, s))
	// 6,710,886 breaks the research spending buttons in game.
	for _, m := range []uint32{^uint32(0), 6_710_886, 5_368_711} {
		if s.SetMoney(l, m) == nil {
			t.Errorf("money %d was accepted", m)
		}
	}
	if err := s.SetMoney(l, 5_368_710); err != nil {
		t.Error(err)
	}
	if s.SetResource(l, 0, 40_000) == nil {
		t.Error("40,000 wool was accepted")
	}
	if s.SetResource(l, ResourceCount, 1) == nil {
		t.Error("a resource past the last was accepted")
	}
}

func TestRejectsFilesThatAreNotSaves(t *testing.T) {
	for _, data := range [][]byte{[]byte("not a save"), nil, []byte("IBMAa")} {
		if _, err := FromBytes(data); err == nil {
			t.Errorf("%q was accepted", data)
		}
	}
}

// detroit is the Detroit tile (row, column), counted from 0 at the top left.
var detroit = [2]int{24, 23}

func must[T any](t *testing.T) func(T, error) T {
	return func(v T, err error) T {
		t.Helper()
		if err != nil {
			t.Fatal(err)
		}
		return v
	}
}

func TestProspectingDetroitSetsTheEnglishBit(t *testing.T) {
	ok := must[bool](t)
	before := load(t, "detroit-before-prospecting.imp")
	after := load(t, "detroit-after-prospecting.imp")
	england := player(t, before)
	if england.Name != "England" {
		t.Fatalf("player is %s", england.Name)
	}
	if ok(before.IsProspected(england, detroit[0], detroit[1])) {
		t.Error("Detroit prospected before")
	}
	if !ok(after.IsProspected(england, detroit[0], detroit[1])) {
		t.Error("Detroit not prospected after")
	}
}

func TestFindsTheMapInEveryExample(t *testing.T) {
	for _, file := range []string{
		"slot0.imp", "slot1.imp", "slot2.imp", "slot3.imp", "slot0-explored.imp",
		"detroit-before-prospecting.imp", "detroit-after-prospecting.imp",
		"cuzco-before-exploring.imp", "cuzco-after-exploring.imp",
	} {
		s := load(t, file)
		if _, err := s.IsProspected(player(t, s), 0, 0); err != nil {
			t.Errorf("%s: %v", file, err)
		}
	}
}

func TestRevealProspectsEveryTileEnglandHadAndChangesNothingElse(t *testing.T) {
	ok := must[bool](t)
	original := read(t, "detroit-before-prospecting.imp")
	s, err := FromBytes(slices.Clone(original))
	if err != nil {
		t.Fatal(err)
	}
	after := load(t, "detroit-after-prospecting.imp")
	before := load(t, "detroit-before-prospecting.imp")
	england := player(t, s)

	changed, err := s.RevealResources(england)
	if err != nil {
		t.Fatal(err)
	}
	if changed <= 300 {
		t.Fatalf("only %d tiles changed", changed)
	}

	prospectable := 0
	for row := range MapHeight {
		for col := range MapWidth {
			if ok(after.IsProspected(england, row, col)) && !ok(s.IsProspected(england, row, col)) {
				t.Errorf("%d,%d: prospected in game but not by reveal", row, col)
			}
			// Tiles explorers cannot prospect are left as they were.
			if ok(s.IsProspectable(row, col)) {
				prospectable++
				if !ok(s.IsProspected(england, row, col)) {
					t.Errorf("%d,%d: not prospected", row, col)
				}
			} else if ok(s.IsProspected(england, row, col)) != ok(before.IsProspected(england, row, col)) {
				t.Errorf("%d,%d: changed but cannot be prospected", row, col)
			}
		}
	}
	if prospectable <= 500 {
		t.Errorf("only %d prospectable tiles", prospectable)
	}
	if !ok(s.IsProspectable(detroit[0], detroit[1])) {
		t.Error("Detroit is not prospectable")
	}

	// Only the prospecting bytes change, and only by setting England's bit.
	diffs := 0
	for i := range original {
		if original[i] != s.Bytes()[i] {
			diffs++
			if s.Bytes()[i] != original[i]|0x02 {
				t.Errorf("byte %#x: %#x -> %#x", i, original[i], s.Bytes()[i])
			}
		}
	}
	if diffs != changed {
		t.Errorf("%d bytes changed, but %d tiles reported", diffs, changed)
	}

	// Revealing twice changes nothing more.
	if n, _ := s.RevealResources(england); n != 0 {
		t.Errorf("second reveal changed %d tiles", n)
	}
}

// Two tiles near Cuzco that an English explorer uncovered.
var cuzco = [][2]int{{21, 19}, {21, 20}}

func TestExploringNearCuzcoUncoversTilesForEngland(t *testing.T) {
	ok := must[bool](t)
	before := load(t, "cuzco-before-exploring.imp")
	after := load(t, "cuzco-after-exploring.imp")
	england := player(t, before)
	for _, rc := range cuzco {
		if !ok(before.IsHidden(england, rc[0], rc[1])) {
			t.Errorf("%v not hidden before", rc)
		}
		if ok(after.IsHidden(england, rc[0], rc[1])) {
			t.Errorf("%v hidden after", rc)
		}
	}
}

func TestExploreUncoversEveryTileAndChangesNothingElse(t *testing.T) {
	ok := must[bool](t)
	original := read(t, "cuzco-before-exploring.imp")
	s, err := FromBytes(slices.Clone(original))
	if err != nil {
		t.Fatal(err)
	}
	england := player(t, s)

	changed, err := s.ExploreMap(england)
	if err != nil {
		t.Fatal(err)
	}
	if changed <= 1000 {
		t.Fatalf("only %d tiles changed", changed)
	}
	for row := range MapHeight {
		for col := range MapWidth {
			if ok(s.IsHidden(england, row, col)) {
				t.Errorf("%d,%d still hidden", row, col)
			}
		}
	}

	// Only the hidden bytes change, and only by clearing England's bit.
	diffs := 0
	for i := range original {
		if original[i] != s.Bytes()[i] {
			diffs++
			if s.Bytes()[i] != original[i]&^0x02 {
				t.Errorf("byte %#x: %#x -> %#x", i, original[i], s.Bytes()[i])
			}
		}
	}
	if diffs != changed {
		t.Errorf("%d bytes changed, but %d tiles reported", diffs, changed)
	}

	if n, _ := s.ExploreMap(england); n != 0 {
		t.Errorf("second explore changed %d tiles", n)
	}
}
