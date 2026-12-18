package main

import (
	"bytes"
	"context"
	"os"
	"path/filepath"
	"strings"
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

// copyFile copies the file src to dst.
func copyFile(dst, src string) error {
	data, err := os.ReadFile(src)
	if err != nil {
		return err
	}
	return os.WriteFile(dst, data, 0o644)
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

func TestSetKeepsFirstBackup(t *testing.T) {
	file := copyExample(t, "slot0.imp")
	out := requireSuccess(t, "set", "-money", "1", file)
	assert.Contains(t, out, "Backed up the original to "+file+".bak")
	out = requireSuccess(t, "set", "-money", "2", file)
	assert.Contains(t, out, "Kept the existing backup "+file+".bak")

	assert.Equal(t, readFile(t, examplePath("slot0.imp")), readFile(t, file+".bak"), "backup after two edits")
	_, n := player(t, file)
	assert.Equal(t, 2, n.Money(), "Money()")
}

func TestSetChecksValuesFirst(t *testing.T) {
	// Values are checked in resource order before the save is read, so the
	// missing file is never reported.
	missing := filepath.Join(t.TempDir(), "missing.imp")
	status, out := imp("set", "-all_resources", "40000", "-wool", "99999", missing)
	assert.Equal(t, subcommands.ExitFailure, status)
	assert.Contains(t, out, "imp: Wool 99999: amount out of range")

	status, out = imp("set", "-money", "-5", "-wool", "99999", missing)
	assert.Equal(t, subcommands.ExitFailure, status)
	assert.Contains(t, out, "imp: money -5: amount out of range")
}

// copyWithoutPlayer copies an example save in which England is the player
// into a temporary folder, without the leading space that marks England as
// the player, and returns the copy's path.
func copyWithoutPlayer(t *testing.T, name string) string {
	t.Helper()
	data := readFile(t, examplePath(name))
	marked := []byte("\x08 England\x08 England")
	require.Equal(t, 1, bytes.Count(data, marked), "England's record header in %s", name)
	path := filepath.Join(t.TempDir(), name)
	require.NoError(t, os.WriteFile(path, bytes.Replace(data, marked, []byte("\x07England\x07England"), 1), 0o644))
	return path
}

func TestCountryWithoutPlayer(t *testing.T) {
	file := copyWithoutPlayer(t, "slot0.imp")
	for _, cmd := range []string{"set -money 1", "reveal", "explore"} {
		args := append(strings.Fields(cmd), file)
		status, out := imp(args...)
		assert.Equal(t, subcommands.ExitFailure, status, "imp %v", args)
		assert.Contains(t, out, "name it with -country", "imp %v", args)
	}

	requireSuccess(t, "set", "-country", "England", "-money", "12345", file)
	requireSuccess(t, "reveal", "-country", "England", file)
	requireSuccess(t, "explore", "-country", "England", file)
	out := requireSuccess(t, "show", "-country", "England", file)
	assert.Contains(t, out, "Money: $12,345\n")
}

func TestCountryMustBePlayer(t *testing.T) {
	file := copyExample(t, "slot2.imp")
	for _, cmd := range []string{"set -money 1", "reveal", "explore"} {
		args := append(strings.Fields(cmd), "-country", "Sweden", file)
		status, out := imp(args...)
		assert.Equal(t, subcommands.ExitFailure, status, "imp %v", args)
		assert.Contains(t, out, "Sweden is a computer nation", "imp %v", args)
	}
	assert.Equal(t, readFile(t, examplePath("slot2.imp")), readFile(t, file), "the save")

	requireSuccess(t, "set", "-country", "holland", "-money", "1", file)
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

func TestDiff(t *testing.T) {
	out := requireSuccess(t, "diff", "-limit", "0",
		examplePath("detroit-before-prospecting.imp"), examplePath("detroit-after-prospecting.imp"))
	for _, want := range []string{
		"--- examples/detroit-before-prospecting.imp (398,774 bytes)\n",
		"+++ examples/detroit-after-prospecting.imp (399,273 bytes)\n",
		"\nMoney and resources:\n",
		"  England money: $513,850 -> $488,293\n",
		"  England coal: 9988 -> 9987\n",
		"\nOwner map: 3 tiles\n",
		"  row 41, column 15: unowned (255) -> nation 20\n",
		// The English explorer found diamonds in Detroit.
		"  row 24, column 23 (terrain 10), byte 13 prospected by: 00 -> 02 (+England)\n",
		"byte 13 on 11 tiles",
		"\nEngland: 49 changes\n",
		" +0x52 money: 3a d7 -> 65 73\n",
		" marker+0x20f Timber: ",
	} {
		assert.Contains(t, out, want)
	}
	assert.NotContains(t, out, "more; -limit 0 shows them all")
}

func TestDiffExplore(t *testing.T) {
	out := requireSuccess(t, "diff",
		examplePath("cuzco-before-exploring.imp"), examplePath("cuzco-after-exploring.imp"))
	assert.Contains(t, out, "\nMap: 153 tile bytes\n")
	assert.Contains(t, out, "  ... and 133 more; -limit 0 shows them all\n")

	out = requireSuccess(t, "diff", "-limit", "0",
		examplePath("cuzco-before-exploring.imp"), examplePath("cuzco-after-exploring.imp"))
	assert.Contains(t, out, "byte 27 hidden from: c5 -> c0 (-France -Sweden)\n")
}

func TestDiffAfterSet(t *testing.T) {
	file := copyExample(t, "slot0.imp")
	requireSuccess(t, "set", "-money", "1", "-coal", "50", file)
	out := requireSuccess(t, "diff", file+".bak", file)
	assert.Contains(t, out, "Money and resources:\n  England money: $50,800 -> $1\n  England coal: 0 -> 50\n")
	assert.Contains(t, out, "\nEngland: 2 changes\n")
	assert.Contains(t, out, " +0x52 money: 70 c6 -> 01 00\n")
	assert.Contains(t, out, " marker+0x217 Coal: 00 -> 32\n")
	assert.NotContains(t, out, "\nMap:")
}

func TestDiffSame(t *testing.T) {
	out := requireSuccess(t, "diff", examplePath("slot0.imp"), examplePath("slot0.imp"))
	assert.Contains(t, out, "\nThe saves are the same.\n")
	assert.NotContains(t, out, "Money")
}

func TestDiffFails(t *testing.T) {
	slot0 := examplePath("slot0.imp")
	tests := []struct {
		name string
		args []string
		want subcommands.ExitStatus
	}{
		{"OneFile", []string{slot0}, subcommands.ExitUsageError},
		{"ThreeFiles", []string{slot0, slot0, slot0}, subcommands.ExitUsageError},
		{"Missing", []string{slot0, filepath.Join(t.TempDir(), "missing.imp")}, subcommands.ExitFailure},
		{"NotASave", []string{slot0, examplePath("EXAMPLES.md")}, subcommands.ExitFailure},
		{"NegativeLimit", []string{"-limit", "-1", slot0, slot0}, subcommands.ExitFailure},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			args := append([]string{"diff"}, tt.args...)
			status, out := imp(args...)
			assert.Equal(t, tt.want, status, "imp %v printed:\n%s", args, out)
		})
	}
}
