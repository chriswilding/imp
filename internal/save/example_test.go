package save_test

import (
	"fmt"
	"log"
	"os"

	"github.com/chriswilding/imp/internal/save"
)

func Example() {
	data, err := os.ReadFile("../../examples/slot0.imp")
	if err != nil {
		log.Fatal(err)
	}
	g, err := save.Parse(data)
	if err != nil {
		log.Fatal(err)
	}
	n, err := g.Player()
	if err != nil {
		log.Fatal(err)
	}
	fmt.Println(n.Name, n.Money(), n.Stock(save.Coal))

	if err := n.SetStock(save.Coal, 50); err != nil {
		log.Fatal(err)
	}
	fmt.Println(n.Stock(save.Coal))
	// To keep the change, write g.Bytes() back to the file.

	// Output:
	// England 50800 0
	// 50
}
