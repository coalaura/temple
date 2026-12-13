package main

import (
	"crypto/rand"
	"errors"
	"fmt"
	"os"
	"path/filepath"
)

func writeOutput(path string, content []byte) error {
	mode := os.FileMode(0o644)

	info, err := os.Lstat(path)
	if err == nil {
		if info.Mode()&os.ModeSymlink != 0 {
			path, err = filepath.EvalSymlinks(path)
			if err != nil {
				return err
			}

			info, err = os.Stat(path)
			if err != nil {
				return err
			}
		}

		if !info.Mode().IsRegular() {
			return fmt.Errorf("destination is not a regular file")
		}

		mode = info.Mode().Perm()
	} else if !errors.Is(err, os.ErrNotExist) {
		return err
	}

	temporary, err := createOutputTemp(filepath.Dir(path), mode)
	if err != nil {
		return err
	}

	defer os.Remove(temporary.Name())
	defer temporary.Close()

	_, err = temporary.Write(content)
	if err != nil {
		return err
	}

	if info != nil {
		err = temporary.Chmod(mode)
		if err != nil {
			return err
		}
	}

	err = temporary.Sync()
	if err != nil {
		return err
	}

	err = temporary.Close()
	if err != nil {
		return err
	}

	return os.Rename(temporary.Name(), path)
}

func createOutputTemp(directory string, mode os.FileMode) (*os.File, error) {
	for {
		path := filepath.Join(directory, ".temple-"+rand.Text())

		// Unlike chmod after CreateTemp, OpenFile respects umask for new destinations.
		file, err := os.OpenFile(path, os.O_WRONLY|os.O_CREATE|os.O_EXCL, mode)
		if errors.Is(err, os.ErrExist) {
			continue
		}

		return file, err
	}
}
