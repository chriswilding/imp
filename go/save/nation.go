package save

import (
	"bytes"
	"encoding/binary"
	"fmt"
)

// A Nation is a great power in a saved game.
type Nation struct {
	Name   string // such as "England"
	Index  int    // the game's number for the nation, from 0
	Player bool   // whether the human is playing this nation

	game      *Game
	start     int   // offset of the record
	body      int   // offset just past the record header
	money     int   // offset of the treasury
	warehouse int   // offset of the warehouse
	err       error // why the treasury and warehouse could not be found
}

// locate finds the treasury and warehouse in the record, which ends at end.
func (n *Nation) locate(end int) error {
	n.money = n.body + moneyOffset
	record := n.game.data[n.body:end]
	i := bytes.Index(record, warehouseMarker)
	if i < 0 {
		return fmt.Errorf("%w: no warehouse found for %s", ErrLayout, n.Name)
	}
	if bytes.Contains(record[i+1:], warehouseMarker) {
		return fmt.Errorf("%w: %s has two warehouses", ErrLayout, n.Name)
	}
	marker := n.body + i
	n.warehouse = marker + warehouseOffset
	if marker < n.money+moneySize || n.warehouse+warehouseSize > end {
		return fmt.Errorf("%w: %s's treasury and warehouse overlap or overrun", ErrLayout, n.Name)
	}
	return nil
}

// Money returns the nation's treasury.
func (n *Nation) Money() int {
	return int(binary.LittleEndian.Uint32(n.game.data[n.money:]))
}

// SetMoney changes the nation's treasury. It refuses amounts above
// [MaxMoney].
func (n *Nation) SetMoney(amount int) error {
	if amount < 0 || amount > MaxMoney {
		return fmt.Errorf("money %d: %w (0 to %d)", amount, ErrRange, MaxMoney)
	}
	binary.LittleEndian.PutUint32(n.game.data[n.money:], uint32(amount))
	return nil
}

// Stock returns how much of r the nation has in its warehouse.
func (n *Nation) Stock(r Resource) int {
	return int(binary.BigEndian.Uint16(n.game.data[n.stock(r):]))
}

// SetStock changes how much of r the nation has in its warehouse. It refuses
// amounts above [MaxStock].
func (n *Nation) SetStock(r Resource, amount int) error {
	if amount < 0 || amount > MaxStock {
		return fmt.Errorf("%s %d: %w (0 to %d)", r, amount, ErrRange, MaxStock)
	}
	binary.BigEndian.PutUint16(n.game.data[n.stock(r):], uint16(amount))
	return nil
}

func (n *Nation) stock(r Resource) int {
	if r < 0 || r >= NumResources {
		panic(fmt.Sprintf("save: invalid resource %d", r))
	}
	return n.warehouse + 2*int(r)
}
