package main

import (
	"bytes"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/chriswilding/imp/go/save"
)

func examplePath(file string) string {
	return filepath.Join("..", "..", "..", "examples", file)
}

// copyExample copies an example save into a temporary folder and returns
// its new path.
func copyExample(t *testing.T, file, as string) string {
	t.Helper()
	data, err := os.ReadFile(examplePath(file))
	if err != nil {
		t.Fatal(err)
	}
	path := filepath.Join(t.TempDir(), as)
	if err := os.WriteFile(path, data, 0o644); err != nil {
		t.Fatal(err)
	}
	return path
}

func imp(args ...string) (string, error) {
	var out, errOut bytes.Buffer
	err := run(args, &out, &errOut)
	return out.String() + errOut.String(), err
}

func mustRead(t *testing.T, path string) []byte {
	t.Helper()
	data, err := os.ReadFile(path)
	if err != nil {
		t.Fatal(err)
	}
	return data
}

func loadFile(t *testing.T, path string) *save.Save {
	t.Helper()
	s, err := save.FromBytes(mustRead(t, path))
	if err != nil {
		t.Fatal(err)
	}
	return s
}

func TestSetAndShow(t *testing.T) {
	file := copyExample(t, "slot0.imp", "slot0.imp")

	// Flags may come before or after the file, as with the Rust version.
	if out, err := imp("set", file, "--money", "99999", "--all-resources", "50", "--coal", "7"); err != nil {
		t.Fatalf("%v\n%s", err, out)
	}
	if !bytes.Equal(mustRead(t, file+".bak"), mustRead(t, examplePath("slot0.imp"))) {
		t.Error("the backup is not the original")
	}

	out, err := imp("show", file)
	if err != nil {
		t.Fatal(err)
	}
	for _, want := range []string{
		"Playing as England",
		"Money: $99,999",
		"Coal                7",
		"Wool               50",
	} {
		if !strings.Contains(out, want) {
			t.Errorf("show does not say %q:\n%s", want, out)
		}
	}

	if _, err := imp("set", file); err == nil {
		t.Error("set with nothing to change succeeded")
	}
}

func TestSetFlagsBeforeFileAndOutput(t *testing.T) {
	file := copyExample(t, "slot1.imp", "slot1.imp")
	dest := filepath.Join(filepath.Dir(file), "new.imp")
	if out, err := imp("set", "--wool", "123", "--output", dest, file); err != nil {
		t.Fatalf("%v\n%s", err, out)
	}
	if !bytes.Equal(mustRead(t, file), mustRead(t, examplePath("slot1.imp"))) {
		t.Error("the original was changed")
	}
	if _, err := os.Stat(file + ".bak"); err == nil {
		t.Error("a backup was made although --output was given")
	}
	s := loadFile(t, dest)
	p, _ := s.Player()
	l, _ := s.Layout(p)
	if got := s.Resources(l)[0]; got != 123 {
		t.Errorf("wool is %d", got)
	}
}

func TestRefusesToChangeComputerNations(t *testing.T) {
	file := copyExample(t, "slot2.imp", "slot2.imp")
	if _, err := imp("set", file, "--country", "Sweden", "--money", "1"); err == nil {
		t.Error("changing Sweden succeeded")
	}
	if !bytes.Equal(mustRead(t, file), mustRead(t, examplePath("slot2.imp"))) {
		t.Error("the save was changed")
	}
}

func TestRefusesAmountsOutOfRange(t *testing.T) {
	file := copyExample(t, "slot0.imp", "slot0.imp")
	for _, args := range [][]string{
		{"--money", "5368711"},
		{"--money", "-1"},
		{"--wool", "32768"},
		{"--all-resources", "lots"},
	} {
		if _, err := imp(append([]string{"set", file}, args...)...); err == nil {
			t.Errorf("%v was accepted", args)
		}
	}
	if !bytes.Equal(mustRead(t, file), mustRead(t, examplePath("slot0.imp"))) {
		t.Error("the save was changed")
	}
}

func TestReveal(t *testing.T) {
	file := copyExample(t, "detroit-before-prospecting.imp", "detroit.imp")
	if out, err := imp("reveal", file); err != nil {
		t.Fatalf("%v\n%s", err, out)
	}
	if !bytes.Equal(mustRead(t, file+".bak"), mustRead(t, examplePath("detroit-before-prospecting.imp"))) {
		t.Error("the backup is not the original")
	}
	s := loadFile(t, file)
	england, _ := s.Player()
	if ok, err := s.IsProspected(england, 24, 23); err != nil || !ok {
		t.Errorf("Detroit not prospected: %v", err)
	}
}

func TestExplore(t *testing.T) {
	file := copyExample(t, "cuzco-before-exploring.imp", "cuzco.imp")
	if out, err := imp("explore", file); err != nil {
		t.Fatalf("%v\n%s", err, out)
	}
	if _, err := os.Stat(file + ".bak"); err != nil {
		t.Error("no backup was made")
	}
	s := loadFile(t, file)
	england, _ := s.Player()
	if hidden, err := s.IsHidden(england, 0, 0); err != nil || hidden {
		t.Errorf("tile 0,0 still hidden: %v", err)
	}
}

func TestEveryResourceHasAFlag(t *testing.T) {
	file := copyExample(t, "slot0.imp", "slot0.imp")
	for _, r := range save.Resources {
		if out, err := imp("set", file, "--no-backup", "--"+r.Key, "1"); err != nil {
			t.Errorf("--%s: %v\n%s", r.Key, err, out)
		}
	}
}

func TestThousands(t *testing.T) {
	for n, want := range map[uint32]string{0: "0", 800: "800", 50800: "50,800", 2147483647: "2,147,483,647"} {
		if got := thousands(n); got != want {
			t.Errorf("thousands(%d) = %q, want %q", n, got, want)
		}
	}
}
