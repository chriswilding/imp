package main

import (
	"flag"
	"fmt"
	"io"
	"os"
	"path/filepath"
)

// output is where a command writes the changed save.
type output struct {
	path     string
	noBackup bool
}

func (o *output) register(fs *flag.FlagSet) {
	fs.StringVar(&o.path, "o", "", "write the changed game to `PATH` instead of changing FILE")
	fs.BoolVar(&o.noBackup, "no-backup", false, "do not copy FILE to FILE.bak before changing it")
}

// write writes data to o.path, or else to file after backing file up. It
// returns the path written.
func (o *output) write(file string, data []byte, stdout io.Writer) (string, error) {
	if o.path != "" {
		return o.path, writeFile(o.path, data)
	}
	if !o.noBackup {
		backup := file + ".bak"
		if err := copyFile(backup, file); err != nil {
			return "", fmt.Errorf("backing up: %w", err)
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
