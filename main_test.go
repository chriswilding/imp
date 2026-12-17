package main

import (
	"bytes"
	"context"
	"os"
	"path/filepath"
	"testing"

	"github.com/google/subcommands"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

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
	require.NoError(t, copyFile(path, examplePath(name)))
	return path
}

func readFile(t *testing.T, path string) []byte {
	t.Helper()
	data, err := os.ReadFile(path)
	require.NoError(t, err)
	return data
}

// imp runs the command line in args and returns its exit status and
// everything it printed.
func imp(args ...string) (subcommands.ExitStatus, string) {
	var out bytes.Buffer
	status := run(context.Background(), args, &out, &out)
	return status, out.String()
}

// requireSuccess runs the command line in args and stops the test unless it
// succeeds. It returns what the command printed.
func requireSuccess(t *testing.T, args ...string) string {
	t.Helper()
	status, out := imp(args...)
	require.Equal(t, subcommands.ExitSuccess, status, "imp %v printed:\n%s", args, out)
	return out
}

// player parses the saved game in path and returns it with the nation being
// played.
func player(t *testing.T, path string) (*save.Game, *save.Nation) {
	t.Helper()
	g, err := save.Parse(readFile(t, path))
	require.NoError(t, err, "save.Parse(%s)", path)
	n, err := g.Player()
	require.NoError(t, err, "Player()")
	return g, n
}

func TestSetAndShow(t *testing.T) {
	file := copyExample(t, "slot0.imp")
	requireSuccess(t, "set", "-money", "99999", "-all_resources", "50", "-coal", "7", file)
	assert.Equal(t, readFile(t, examplePath("slot0.imp")), readFile(t, file+".bak"), "backup")

	out := requireSuccess(t, "show", file)
	assert.Contains(t, out, "Playing as England\n")
	assert.Contains(t, out, "Money: $99,999\n")
	assert.Contains(t, out, "Coal                7")
	assert.Contains(t, out, "Wool               50")
	assert.Contains(t, out, "(-iron_ore)")
}

func TestSetOutput(t *testing.T) {
	file := copyExample(t, "slot1.imp")
	dest := filepath.Join(t.TempDir(), "new.imp")
	requireSuccess(t, "set", "-wool", "123", "-o", dest, file)

	assert.Equal(t, readFile(t, examplePath("slot1.imp")), readFile(t, file), "the original")
	assert.NoFileExists(t, file+".bak")
	_, n := player(t, dest)
	assert.Equal(t, 123, n.Stock(save.Wool), "Stock(Wool)")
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
			status, out := imp(args...)
			assert.Equal(t, tt.want, status, "imp %v printed:\n%s", args, out)
			assert.Equal(t, readFile(t, examplePath(tt.file)), readFile(t, file), "the save after imp %v", args)
		})
	}
}

func TestSetFlagsAfterFile(t *testing.T) {
	file := copyExample(t, "slot0.imp")
	status, _ := imp("set", file, "-money", "1")
	assert.Equal(t, subcommands.ExitUsageError, status)
}

func TestSetEveryResource(t *testing.T) {
	file := copyExample(t, "slot0.imp")
	for r := range save.NumResources {
		args := []string{"set", "-no_backup", "-" + flagName(r), "1", file}
		status, out := imp(args...)
		assert.Equal(t, subcommands.ExitSuccess, status, "imp %v printed:\n%s", args, out)
	}
}

func TestReveal(t *testing.T) {
	file := copyExample(t, "detroit-before-prospecting.imp")
	requireSuccess(t, "reveal", file)
	assert.Equal(t, readFile(t, examplePath("detroit-before-prospecting.imp")), readFile(t, file+".bak"), "backup")

	g, england := player(t, file)
	m, err := g.Map()
	require.NoError(t, err, "Map()")
	assert.True(t, m.Tile(24, 23).ProspectedBy(england), "Tile(24, 23).ProspectedBy(England)")
}

func TestExplore(t *testing.T) {
	file := copyExample(t, "cuzco-before-exploring.imp")
	requireSuccess(t, "explore", file)

	g, england := player(t, file)
	m, err := g.Map()
	require.NoError(t, err, "Map()")
	assert.False(t, m.Tile(0, 0).HiddenFrom(england), "Tile(0, 0).HiddenFrom(England)")

	out := requireSuccess(t, "explore", file)
	assert.Contains(t, out, "nothing to change", "imp explore a second time")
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
		assert.Equal(t, tt.want, thousands(tt.n), "thousands(%d)", tt.n)
	}
}
