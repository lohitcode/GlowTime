package config

import (
	"bufio"
	"errors"
	"os"
	"path/filepath"
	"strings"
)

// JevEnvPath returns the optional credentials file used by comment mode.
// It deliberately lives in ~/.config/lumen on every platform (not the OS
// config directory used by config.json), so the documented path is stable and
// matches the convention used by most CLI tools.
func JevEnvPath() string {
	home, err := os.UserHomeDir()
	if err != nil {
		return filepath.Join(Dir(), "jev.env")
	}
	return filepath.Join(home, ".config", "lumen", "jev.env")
}

// LoadEnvFile reads simple KEY=VALUE lines from path. Missing files are not an
// error. Blank lines, comments, an optional "export" prefix, and matching
// single or double quotes around a value are supported; variables are not
// expanded.
func LoadEnvFile(path string) (map[string]string, error) {
	values := map[string]string{}
	f, err := os.Open(path)
	if errors.Is(err, os.ErrNotExist) {
		return values, nil
	}
	if err != nil {
		return nil, err
	}
	defer f.Close()

	scanner := bufio.NewScanner(f)
	for scanner.Scan() {
		line := strings.TrimSpace(scanner.Text())
		if line == "" || strings.HasPrefix(line, "#") {
			continue
		}
		line = strings.TrimPrefix(line, "export ")
		key, value, ok := strings.Cut(line, "=")
		if !ok {
			continue
		}
		key = strings.TrimSpace(key)
		if key == "" {
			continue
		}
		values[key] = trimQuotes(strings.TrimSpace(value))
	}
	if err := scanner.Err(); err != nil {
		return nil, err
	}
	return values, nil
}

func trimQuotes(s string) string {
	if len(s) < 2 {
		return s
	}
	first, last := s[0], s[len(s)-1]
	if (first == '"' && last == '"') || (first == '\'' && last == '\'') {
		return s[1 : len(s)-1]
	}
	return s
}
