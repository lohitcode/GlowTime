package config

import (
	"os"
	"path/filepath"
	"testing"
)

func TestLoadEnvFile(t *testing.T) {
	path := filepath.Join(t.TempDir(), "jev.env")
	content := `# credentials
JEV_API_KEY=secret
JEV_MODEL="jev-1.14.0"
export JEV_BASE_URL='https://api.typesafe.ai/v1/systemone'
EMPTY=
NOT_A_PAIR
`
	if err := os.WriteFile(path, []byte(content), 0o600); err != nil {
		t.Fatal(err)
	}

	values, err := LoadEnvFile(path)
	if err != nil {
		t.Fatal(err)
	}
	want := map[string]string{
		"JEV_API_KEY":  "secret",
		"JEV_MODEL":    "jev-1.14.0",
		"JEV_BASE_URL": "https://api.typesafe.ai/v1/systemone",
		"EMPTY":        "",
	}
	for key, wantValue := range want {
		if got := values[key]; got != wantValue {
			t.Errorf("%s = %q, want %q", key, got, wantValue)
		}
	}
	if _, ok := values["NOT_A_PAIR"]; ok {
		t.Error("line without = should be ignored")
	}
}

func TestLoadEnvFileMissingIsNotAnError(t *testing.T) {
	values, err := LoadEnvFile(filepath.Join(t.TempDir(), "missing.env"))
	if err != nil {
		t.Fatal(err)
	}
	if len(values) != 0 {
		t.Fatalf("values = %v", values)
	}
}
