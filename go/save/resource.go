package save

import (
	"strconv"
	"strings"
)

// A Resource is one of the goods a nation keeps in its warehouse.
type Resource int

// The resources, in the order the game stores them.
const (
	Wool Resource = iota
	Timber
	Tin
	Copper
	IronOre
	Coal
	Cotton
	SugarCane
	Tobacco
	Fur
	Horses
	Fabric
	Lumber
	Paper
	Bronze
	CastIron
	Steel
	RefinedSugar
	Cigars
	Hats
	Grain
	Fish
	Livestock

	// NumResources is the number of resources. Range over it to visit
	// every resource:
	//
	//	for r := range save.NumResources { ... }
	NumResources Resource = iota
)

var resourceNames = [NumResources]string{
	"Wool", "Timber", "Tin", "Copper", "Iron ore", "Coal", "Cotton",
	"Sugar cane", "Tobacco", "Fur", "Horses", "Fabric", "Lumber", "Paper",
	"Bronze", "Cast iron", "Steel", "Refined sugar", "Cigars", "Hats",
	"Grain", "Fish", "Livestock",
}

// String returns the resource's name as people write it, such as "Iron ore".
func (r Resource) String() string {
	if r < 0 || r >= NumResources {
		return "Resource(" + strconv.Itoa(int(r)) + ")"
	}
	return resourceNames[r]
}

// Key returns the resource's name in lower case with dashes for spaces, such
// as "iron-ore", for use on a command line.
func (r Resource) Key() string {
	return strings.ReplaceAll(strings.ToLower(r.String()), " ", "-")
}
