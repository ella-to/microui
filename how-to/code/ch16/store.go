//go:build !js

package main

import (
	"os"
	"path/filepath"
)

// file is where the habits are kept.
func file() (string, error) {
	dir, err := os.UserConfigDir()
	if err != nil {
		return "", err
	}
	return filepath.Join(dir, "tinywins", "habits.json"), nil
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
	// Under another name first: a crash half way must not cost everything.
	if err := os.WriteFile(name+".new", data, 0o600); err != nil {
		return err
	}
	return os.Rename(name+".new", name)
}
