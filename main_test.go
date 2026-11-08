package main

import (
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/lohitcode/lumen/config"
	"github.com/lohitcode/lumen/light"
)

func writeJevEnv(t *testing.T, body string) {
	t.Helper()
	path := config.JevEnvPath()
	if err := os.MkdirAll(filepath.Dir(path), 0o700); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(path, []byte(body), 0o600); err != nil {
		t.Fatal(err)
	}
}

func clearJevEnv(t *testing.T) {
	t.Helper()
	for _, key := range []string{"JEV_API_KEY", "TYPESAFE_API_KEY", "JEV_MODEL", "JEV_BASE_URL"} {
		t.Setenv(key, "")
	}
}

func TestJevConfigReadsEnvFile(t *testing.T) {
	home := t.TempDir()
	t.Setenv("HOME", home)
	clearJevEnv(t)
	writeJevEnv(t, "JEV_API_KEY=file-key\nJEV_MODEL=file-model\nJEV_BASE_URL=https://example.test/v1\n")

	cfg, err := jevConfig()
	if err != nil {
		t.Fatal(err)
	}
	if cfg.APIKey != "file-key" || cfg.Model != "file-model" || cfg.BaseURL != "https://example.test/v1" {
		t.Fatalf("config = %+v", cfg)
	}
}

func TestJevConfigEnvOverridesFile(t *testing.T) {
	home := t.TempDir()
	t.Setenv("HOME", home)
	clearJevEnv(t)
	writeJevEnv(t, "JEV_API_KEY=file-key\nJEV_MODEL=file-model\nJEV_BASE_URL=https://file.test/v1\n")
	t.Setenv("JEV_API_KEY", "env-key")
	t.Setenv("JEV_MODEL", "env-model")

	cfg, err := jevConfig()
	if err != nil {
		t.Fatal(err)
	}
	if cfg.APIKey != "env-key" || cfg.Model != "env-model" {
		t.Fatalf("config = %+v", cfg)
	}
	if cfg.BaseURL != "https://file.test/v1" {
		t.Fatalf("base URL = %q, want file fallback", cfg.BaseURL)
	}
}

func TestJevConfigAcceptsTypesafeAPIKey(t *testing.T) {
	home := t.TempDir()
	t.Setenv("HOME", home)
	clearJevEnv(t)
	t.Setenv("TYPESAFE_API_KEY", "typesafe-key")

	cfg, err := jevConfig()
	if err != nil {
		t.Fatal(err)
	}
	if cfg.APIKey != "typesafe-key" {
		t.Fatalf("key = %q", cfg.APIKey)
	}
}

func TestJevConfigRequiresKey(t *testing.T) {
	home := t.TempDir()
	t.Setenv("HOME", home)
	clearJevEnv(t)

	_, err := jevConfig()
	if err == nil || !strings.Contains(err.Error(), "JEV_API_KEY") {
		t.Fatalf("err = %v", err)
	}
}

type namedLight struct {
	light.Light
}

func (namedLight) Driver() string  { return "fake" }
func (namedLight) Address() string { return "10.0.0.1" }
func (namedLight) Label() string   { return "Fake @ 10.0.0.1" }

func TestDisplayNamePrefersAlias(t *testing.T) {
	l := namedLight{}
	labels := map[string]string{config.NamesKey("fake", "10.0.0.1"): "Study Lamp"}
	if got := displayName(l, labels); got != "Study Lamp" {
		t.Fatalf("displayName = %q", got)
	}
	if got := displayName(l, map[string]string{}); got != "Fake @ 10.0.0.1" {
		t.Fatalf("displayName fallback = %q", got)
	}
}
