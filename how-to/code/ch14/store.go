//go:build !js

package main

import (
	"os"
	"path/filepath"
)

// file returns the name of the file.
func file() (string, error) {
	dir, err := os.UserConfigDir()
	if err != nil {
		return "", err
	}
	return filepath.Join(dir, "habits", "habits.json"), nil
}

func read() ([]byte, error) {
	name, err := file()
	if err != nil {
		return nil, err
	}
	return os.ReadFile(name)
}

func write(data []byte) error {
	name, err := file()
	if err != nil {
		return err
	}
	if err := os.MkdirAll(filepath.Dir(name), 0o700); err != nil {
		return err
	}
	// Write a new file first, so that the old one is safe until this is done.
	if err := os.WriteFile(name+".new", data, 0o600); err != nil {
		return err
	}
	return os.Rename(name+".new", name)
}
