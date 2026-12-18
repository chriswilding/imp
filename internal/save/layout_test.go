package save

import (
	"fmt"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestSections(t *testing.T) {
	g := parseExample(t, "slot0.imp")
	sections := g.Sections()

	var names []string
	at := 0
	for _, s := range sections {
		names = append(names, s.Name)
		assert.Equal(t, at, s.Start, "%s starts where the section before it ends", s.Name)
		assert.Less(t, s.Start, s.End, "%s is not empty", s.Name)
		at = s.End
		assert.Equal(t, s.Kind == Record, s.Nation != nil, "%s has a nation only if it is a record", s.Name)
	}
	assert.Equal(t, len(g.Bytes()), at, "the sections end where the save does")
	assert.Equal(t, []string{
		"header", "owner map", "after the owner map", "map", "after the map",
		"France", "England", "Sweden", "Holland", "Portugal", "Spain",
	}, names)

	assert.Equal(t, Section{Name: "owner map", Kind: Owners, Start: 0x2C, End: 0x2C + MapWidth*MapHeight}, sections[1])
	assert.Equal(t, Tiles, sections[3].Kind)
	assert.Equal(t, g.tiles, sections[3].Start)
	assert.Equal(t, MapWidth*MapHeight*TileSize, sections[3].End-sections[3].Start)
	assert.Equal(t, "England", sections[6].Nation.Name)
}

func TestSectionsWithoutMap(t *testing.T) {
	// A save whose map cannot be found is still split up.
	g := parseExample(t, "slot0.imp")
	g.tiles = -1
	var names []string
	for _, s := range g.Sections() {
		names = append(names, s.Name)
	}
	assert.Equal(t, []string{"header", "owner map", "after the owner map", "France", "England", "Sweden", "Holland", "Portugal", "Spain"}, names)
}

func TestDescribe(t *testing.T) {
	g := parseExample(t, "slot0.imp")
	england := mustPlayer(t, g)
	marker := england.warehouse - warehouseOffset
	tests := []struct {
		off  int
		want string
	}{
		{england.start, "header+0x0"},
		{england.body - 1, "header+0x15"},
		{england.body, "+0x0"},
		{england.money, "+0x52 money"},
		{england.money + 3, "+0x55 money"},
		{england.money + 4, "+0x56"},
		{marker - 1, fmt.Sprintf("+0x%x", marker-1-england.body)},
		{marker, "marker+0x0 marker"},
		{marker + 0x30, "marker+0x30"},
		{england.warehouse, "marker+0x20c Wool"},
		{england.warehouse + 1, "marker+0x20d Wool"},
		{england.warehouse + 2*int(Coal), "marker+0x216 Coal"},
		{england.warehouse + 2*int(Livestock) + 1, "marker+0x239 Livestock"},
		{england.warehouse + warehouseSize, "marker+0x23a"},
	}
	for _, tt := range tests {
		assert.Equal(t, tt.want, england.Describe(tt.off), "Describe(%#x)", tt.off)
	}
}

func TestNationAndOwnerNames(t *testing.T) {
	g := parseExample(t, "slot0.imp")
	tests := []struct {
		owner byte
		want  string
	}{
		{0, "France"},
		{1, "England"},
		{5, "Spain"},
		{6, "nation 6"},
		{21, "nation 21"},
		{22, "sea zone 22"},
		{254, "sea zone 254"},
		{255, "unowned"},
	}
	for _, tt := range tests {
		assert.Equal(t, tt.want, g.OwnerName(tt.owner), "OwnerName(%d)", tt.owner)
	}
	require.Equal(t, "Holland", g.NationName(3))
	require.Equal(t, "nation 7", g.NationName(7))
}
