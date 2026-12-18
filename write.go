package main

import (
	"errors"
	"flag"
	"fmt"
	"io"
	"io/fs"
	"os"
	"path/filepath"
)

// writeFlags are the flags of a command that changes a saved game: where to
// write it, and whether to back it up first.
type writeFlags struct {
	path     string
	noBackup bool
}

func (w *writeFlags) setFlags(f *flag.FlagSet) {
	f.StringVar(&w.path, "o", "", "write the changed game to `path` instead of changing the file")
	f.BoolVar(&w.noBackup, "no_backup", false, "do not copy the file to FILE.bak before changing it")
}

// write writes data to w.path if it is set, or else to file after backing
// file up to file.bak. It prints what it did with the backup to stdout, and
// returns the path it wrote.
//
// An existing file.bak is kept, never overwritten: it holds the save as it
// was before imp first changed it, so editing the same save again and again
// never loses the original.
func (w *writeFlags) write(stdout io.Writer, file string, data []byte) (string, error) {
	if w.path != "" {
		return w.path, writeFile(w.path, data)
	}
	if !w.noBackup {
		backup := file + ".bak"
		made, err := backUp(backup, file)
		if err != nil {
			return "", fmt.Errorf("back up %s: %w", file, err)
		}
		if made {
			fmt.Fprintln(stdout, "Backed up the original to", backup)
		} else {
			fmt.Fprintln(stdout, "Kept the existing backup", backup)
		}
	}
	return file, writeFile(file, data)
}

// backUp copies the file src to dst unless dst already exists. It reports
// whether it made the copy.
func backUp(dst, src string) (made bool, err error) {
	data, err := os.ReadFile(src)
	if err != nil {
		return false, err
	}
	f, err := os.OpenFile(dst, os.O_WRONLY|os.O_CREATE|os.O_EXCL, 0o644)
	if errors.Is(err, fs.ErrExist) {
		return false, nil
	}
	if err != nil {
		return false, err
	}
	if _, err := f.Write(data); err != nil {
		_ = f.Close() // Already failing: report the write error.
		return false, err
	}
	return true, f.Close()
}

// writeFile writes data to a temporary file beside path and renames it into
// place, so that a failed write never leaves a half-written save.
func writeFile(path string, data []byte) (err error) {
	f, err := os.CreateTemp(filepath.Dir(path), filepath.Base(path)+".*.tmp")
	if err != nil {
		return err
	}
	defer func() {
		if err != nil {
			// Already failing: report the first error, not these.
			_ = f.Close()
			_ = os.Remove(f.Name())
		}
	}()
	if err := f.Chmod(0o644); err != nil {
		return err
	}
	if _, err := f.Write(data); err != nil {
		return err
	}
	if err := f.Sync(); err != nil {
		return err
	}
	if err := f.Close(); err != nil {
		return err
	}
	return os.Rename(f.Name(), path)
}
