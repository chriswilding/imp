package main

import (
	"bytes"
	"context"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/google/subcommands"

	"github.com/chriswilding/imp/internal/save"
)

func examplePath(name string) string {
	return filepath.Join("examples", name)
}

// copyExample copies an example save into a temporary folder and returns
// the copy's path.
func copyExample(t *testing.T, name string) string {
	t.Helper()
	path := filepath.Join(t.TempDir(), name)
	if err := copyFile(path, examplePath(name)); err != nil {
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

// imp runs the command line in args and returns its exit status and
// everything it printed.
func imp(args ...string) (subcommands.ExitStatus, string) {
	var out bytes.Buffer
	status := run(context.Background(), args, &out, &out)
	return status, out.String()
}

// player parses the saved game in path and returns it with the nation being
// played.
func player(t *testing.T, path string) (*save.Game, *save.Nation) {
	t.Helper()
	g, err := save.Parse(readFile(t, path))
	if err != nil {
		t.Fatalf("save.Parse(%s) failed: %v", path, err)
	}
	n, err := g.Player()
	if err != nil {
		t.Fatalf("Player() failed: %v", err)
	}
	return g, n
}

func TestSetAndShow(t *testing.T) {
	file := copyExample(t, "slot0.imp")
	args := []string{"set", "-money", "99999", "-all_resources", "50", "-coal", "7", file}
	if status, out := imp(args...); status != subcommands.ExitSuccess {
		t.Fatalf("imp %v = %v, want success; output:\n%s", args, status, out)
	}
	if !bytes.Equal(readFile(t, file+".bak"), readFile(t, examplePath("slot0.imp"))) {
		t.Errorf("imp %v: the backup differs from the original", args)
	}

	status, out := imp("show", file)
	if status != subcommands.ExitSuccess {
		t.Fatalf("imp show = %v, want success; output:\n%s", status, out)
	}
	for _, want := range []string{
		"Playing as England\n",
		"Money: $99,999\n",
		"Coal                7",
		"Wool               50",
		"(-iron_ore)",
	} {
		if !strings.Contains(out, want) {
			t.Errorf("imp show printed:\n%s\nwant it to contain %q", out, want)
		}
	}
}

func TestSetOutput(t *testing.T) {
	file := copyExample(t, "slot1.imp")
	dest := filepath.Join(t.TempDir(), "new.imp")
	args := []string{"set", "-wool", "123", "-o", dest, file}
	if status, out := imp(args...); status != subcommands.ExitSuccess {
		t.Fatalf("imp %v = %v, want success; output:\n%s", args, status, out)
	}
	if !bytes.Equal(readFile(t, file), readFile(t, examplePath("slot1.imp"))) {
		t.Errorf("imp %v changed %s", args, file)
	}
	if _, err := os.Stat(file + ".bak"); err == nil {
		t.Errorf("imp %v made a backup, want none", args)
	}
	if _, n := player(t, dest); n.Stock(save.Wool) != 123 {
		t.Errorf("after imp %v, Stock(Wool) = %d, want 123", args, n.Stock(save.Wool))
	}
}

func TestSetFails(t *testing.T) {
	tests := []struct {
		name string
		file string
		args []string
		want subcommands.ExitStatus
	}{
		{"NothingToChange", "slot0.imp", nil, subcommands.ExitFailure},
		{"ComputerNation", "slot2.imp", []string{"-country", "Sweden", "-money", "1"}, subcommands.ExitFailure},
		{"TooMuchMoney", "slot0.imp", []string{"-money", "5368711"}, subcommands.ExitFailure},
		{"NegativeMoney", "slot0.imp", []string{"-money", "-1"}, subcommands.ExitFailure},
		{"TooMuchWool", "slot0.imp", []string{"-wool", "32768"}, subcommands.ExitFailure},
		{"NotANumber", "slot0.imp", []string{"-all_resources", "lots"}, subcommands.ExitUsageError},
		{"UnknownFlag", "slot0.imp", []string{"-gold", "1"}, subcommands.ExitUsageError},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			file := copyExample(t, tt.file)
			args := append(append([]string{"set"}, tt.args...), file)
			if status, out := imp(args...); status != tt.want {
				t.Errorf("imp %v = %v, want %v; output:\n%s", args, status, tt.want, out)
			}
			if !bytes.Equal(readFile(t, file), readFile(t, examplePath(tt.file))) {
				t.Errorf("imp %v changed the save", args)
			}
		})
	}
}

func TestSetFlagsAfterFile(t *testing.T) {
	file := copyExample(t, "slot0.imp")
	args := []string{"set", file, "-money", "1"}
	if status, _ := imp(args...); status != subcommands.ExitUsageError {
		t.Errorf("imp %v = %v, want %v", args, status, subcommands.ExitUsageError)
	}
}

func TestSetEveryResource(t *testing.T) {
	file := copyExample(t, "slot0.imp")
	for r := range save.NumResources {
		args := []string{"set", "-no_backup", "-" + flagName(r), "1", file}
		if status, out := imp(args...); status != subcommands.ExitSuccess {
			t.Errorf("imp %v = %v, want success; output:\n%s", args, status, out)
		}
	}
}

func TestReveal(t *testing.T) {
	file := copyExample(t, "detroit-before-prospecting.imp")
	if status, out := imp("reveal", file); status != subcommands.ExitSuccess {
		t.Fatalf("imp reveal = %v, want success; output:\n%s", status, out)
	}
	if !bytes.Equal(readFile(t, file+".bak"), readFile(t, examplePath("detroit-before-prospecting.imp"))) {
		t.Error("imp reveal: the backup differs from the original")
	}
	g, england := player(t, file)
	m, err := g.Map()
	if err != nil {
		t.Fatalf("Map() failed: %v", err)
	}
	if !m.Tile(24, 23).ProspectedBy(england) {
		t.Error("after imp reveal, Tile(24, 23).ProspectedBy(England) = false, want true")
	}
}

func TestExplore(t *testing.T) {
	file := copyExample(t, "cuzco-before-exploring.imp")
	if status, out := imp("explore", file); status != subcommands.ExitSuccess {
		t.Fatalf("imp explore = %v, want success; output:\n%s", status, out)
	}
	g, england := player(t, file)
	m, err := g.Map()
	if err != nil {
		t.Fatalf("Map() failed: %v", err)
	}
	if m.Tile(0, 0).HiddenFrom(england) {
		t.Error("after imp explore, Tile(0, 0).HiddenFrom(England) = true, want false")
	}
	if _, out := imp("explore", file); !strings.Contains(out, "nothing to change") {
		t.Errorf("imp explore a second time printed %q, want it to say there is nothing to change", out)
	}
}

func TestThousands(t *testing.T) {
	tests := []struct {
		n    int
		want string
	}{
		{0, "0"},
		{800, "800"},
		{50_800, "50,800"},
		{605_086, "605,086"},
		{2_147_483_647, "2,147,483,647"},
	}
	for _, tt := range tests {
		if got := thousands(tt.n); got != tt.want {
			t.Errorf("thousands(%d) = %q, want %q", tt.n, got, tt.want)
		}
	}
}
