package main

import (
	"bytes"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/chriswilding/imp/go/save"
)

func example(name string) string {
	return filepath.Join("..", "..", "..", "examples", name)
}

// copyExample copies an example save into a temporary folder and returns
// the copy's path.
func copyExample(t *testing.T, name string) string {
	t.Helper()
	path := filepath.Join(t.TempDir(), name)
	if err := copyFile(path, example(name)); err != nil {
		t.Fatal(err)
	}
	return path
}

func readFile(t *testing.T, path string) []byte {
	t.Helper()
	data, err := os.ReadFile(path)
	if err != nil {
		t.Fatal(err)
	}
	return data
}

// imp runs a command and returns what it printed.
func imp(t *testing.T, args ...string) (string, error) {
	t.Helper()
	var out bytes.Buffer
	err := run(args, &out, &out)
	return out.String(), err
}

func player(t *testing.T, path string) (*save.Game, *save.Nation) {
	t.Helper()
	g, err := save.Parse(readFile(t, path))
	if err != nil {
		t.Fatal(err)
	}
	n, err := g.Player()
	if err != nil {
		t.Fatal(err)
	}
	return g, n
}

func TestSetAndShow(t *testing.T) {
	file := copyExample(t, "slot0.imp")
	if out, err := imp(t, "set", "-money", "99999", "-all-resources", "50", "-coal", "7", file); err != nil {
		t.Fatalf("set: %v\n%s", err, out)
	}
	if !bytes.Equal(readFile(t, file+".bak"), readFile(t, example("slot0.imp"))) {
		t.Error("the backup is not the original")
	}

	out, err := imp(t, "show", file)
	if err != nil {
		t.Fatalf("show: %v", err)
	}
	for _, want := range []string{
		"Playing as England\n",
		"Money: $99,999\n",
		"Coal                7",
		"Wool               50",
	} {
		if !strings.Contains(out, want) {
			t.Errorf("show output lacks %q:\n%s", want, out)
		}
	}
}

func TestSetOutput(t *testing.T) {
	file := copyExample(t, "slot1.imp")
	dest := filepath.Join(t.TempDir(), "new.imp")
	if out, err := imp(t, "set", "-wool", "123", "-o", dest, file); err != nil {
		t.Fatalf("%v\n%s", err, out)
	}
	if !bytes.Equal(readFile(t, file), readFile(t, example("slot1.imp"))) {
		t.Error("the original was changed")
	}
	if _, err := os.Stat(file + ".bak"); err == nil {
		t.Error("a backup was made although -o was given")
	}
	if _, n := player(t, dest); n.Stock(save.Wool) != 123 {
		t.Errorf("wool is %d, want 123", n.Stock(save.Wool))
	}
}

func TestSetErrors(t *testing.T) {
	tests := []struct {
		name      string
		file      string
		args      []string
		fileFirst bool
	}{
		{"nothing to change", "slot0.imp", nil, false},
		{"computer nation", "slot2.imp", []string{"-country", "Sweden", "-money", "1"}, false},
		{"too much money", "slot0.imp", []string{"-money", "5368711"}, false},
		{"negative money", "slot0.imp", []string{"-money", "-1"}, false},
		{"too much wool", "slot0.imp", []string{"-wool", "32768"}, false},
		{"not a number", "slot0.imp", []string{"-all-resources", "lots"}, false},
		{"flags after file", "slot0.imp", []string{"-money", "1"}, true},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			file := copyExample(t, tt.file)
			args := append([]string{"set"}, tt.args...)
			args = append(args, file)
			if tt.fileFirst {
				args = append([]string{"set", file}, tt.args...)
			}
			if _, err := imp(t, args...); err == nil {
				t.Error("succeeded")
			}
			if !bytes.Equal(readFile(t, file), readFile(t, example(tt.file))) {
				t.Error("the save was changed")
			}
		})
	}
}

func TestEveryResourceHasAFlag(t *testing.T) {
	file := copyExample(t, "slot0.imp")
	for r := range save.NumResources {
		if out, err := imp(t, "set", "-no-backup", "-"+r.Key(), "1", file); err != nil {
			t.Errorf("-%s: %v\n%s", r.Key(), err, out)
		}
	}
}

func TestReveal(t *testing.T) {
	file := copyExample(t, "detroit-before-prospecting.imp")
	if out, err := imp(t, "reveal", file); err != nil {
		t.Fatalf("%v\n%s", err, out)
	}
	if !bytes.Equal(readFile(t, file+".bak"), readFile(t, example("detroit-before-prospecting.imp"))) {
		t.Error("the backup is not the original")
	}
	g, england := player(t, file)
	m, err := g.Map()
	if err != nil {
		t.Fatal(err)
	}
	if !m.Tile(24, 23).ProspectedBy(england) {
		t.Error("Detroit is not prospected")
	}
}

func TestExplore(t *testing.T) {
	file := copyExample(t, "cuzco-before-exploring.imp")
	if out, err := imp(t, "explore", file); err != nil {
		t.Fatalf("%v\n%s", err, out)
	}
	g, england := player(t, file)
	m, err := g.Map()
	if err != nil {
		t.Fatal(err)
	}
	if m.Tile(0, 0).HiddenFrom(england) {
		t.Error("the top left tile is still hidden")
	}
	if out, _ := imp(t, "explore", file); !strings.Contains(out, "nothing to change") {
		t.Errorf("exploring twice said %q", out)
	}
}

func TestThousands(t *testing.T) {
	tests := map[int]string{0: "0", 800: "800", 50_800: "50,800", 605_086: "605,086", 2_147_483_647: "2,147,483,647"}
	for n, want := range tests {
		if got := thousands(n); got != want {
			t.Errorf("thousands(%d) = %q, want %q", n, got, want)
		}
	}
}
