package config

import (
	"os"
	"path/filepath"
	"testing"
)

func writeTemp(t *testing.T, content string) string {
	t.Helper()
	path := filepath.Join(t.TempDir(), "routes.json")
	if err := os.WriteFile(path, []byte(content), 0o644); err != nil {
		t.Fatal(err)
	}
	return path
}

func TestLoad(t *testing.T) {
	path := writeTemp(t, `[{"prefix":"/users","targets":["http://localhost:9001"]}]`)

	routes, err := Load(path)
	if err != nil {
		t.Fatal(err)
	}
	if len(routes) != 1 || routes[0].Prefix != "/users" || routes[0].Targets[0] != "http://localhost:9001" {
		t.Fatalf("unexpected routes: %+v", routes)
	}
}

func TestLoadMissingFile(t *testing.T) {
	if _, err := Load("does-not-exist.json"); err == nil {
		t.Fatal("expected an error for a missing file")
	}
}

func TestLoadInvalidJSON(t *testing.T) {
	path := writeTemp(t, `not json`)
	if _, err := Load(path); err == nil {
		t.Fatal("expected an err for invalid JSON")
	}
}
