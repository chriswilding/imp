package main

import (
	"flag"
	"fmt"
	"io"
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

// write writes data to w.path if it is set, or else to file after copying
// file to file.bak. It prints where it made the backup to stdout, and
// returns the path it wrote.
func (w *writeFlags) write(stdout io.Writer, file string, data []byte) (string, error) {
	if w.path != "" {
		return w.path, writeFile(w.path, data)
	}
	if !w.noBackup {
		backup := file + ".bak"
		if err := copyFile(backup, file); err != nil {
			return "", fmt.Errorf("back up %s: %w", file, err)
		}
		fmt.Fprintln(stdout, "Backed up the original to", backup)
	}
	return file, writeFile(file, data)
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
			f.Close()
			os.Remove(f.Name())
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

// copyFile copies the file src to dst.
func copyFile(dst, src string) error {
	in, err := os.Open(src)
	if err != nil {
		return err
	}
	defer in.Close()
	out, err := os.Create(dst)
	if err != nil {
		return err
	}
	if _, err := io.Copy(out, in); err != nil {
		out.Close()
		return err
	}
	return out.Close()
}
