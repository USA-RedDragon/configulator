package main

import (
	"bytes"
	"errors"
	"os"
	"path/filepath"
	"strings"
	"testing"

	configulator "github.com/USA-RedDragon/configulator/v2"
)

func noEnv(string) (string, bool) { return "", false }

func runIn(t *testing.T, dir string, args ...string) (string, error) {
	t.Helper()
	t.Chdir(dir)
	var out bytes.Buffer
	err := run(args, noEnv, &out)
	return out.String(), err
}

func write(t *testing.T, dir, name, body string) {
	t.Helper()
	if err := os.WriteFile(filepath.Join(dir, name), []byte(body), 0o644); err != nil {
		t.Fatal(err)
	}
}

func TestSearchPathFile(t *testing.T) {
	dir := t.TempDir()
	write(t, dir, "config.yaml", "log-level: debug\nhttp:\n  port: 9090\n")
	out, err := runIn(t, dir)
	if err != nil {
		t.Fatal(err)
	}
	for _, want := range []string{"log-level = debug", "http.port = 9090", "http.host = localhost", "file: config.yaml"} {
		if !strings.Contains(out, want) {
			t.Errorf("output %q lacks %q", out, want)
		}
	}
}

func TestMissingSearchFileUsesDefaults(t *testing.T) {
	out, err := runIn(t, t.TempDir())
	if err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(out, "http.port = 8080") || strings.Contains(out, "file:") {
		t.Errorf("unexpected output %q", out)
	}
}

func TestExplicitFileMustExist(t *testing.T) {
	dir := t.TempDir()
	write(t, dir, "config.yaml", "log-level: debug\n")
	_, err := runIn(t, dir, "--config", "nope.yaml")
	var missing *configulator.MissingFileError
	if !errors.As(err, &missing) {
		t.Fatalf("got %v, want a MissingFileError", err)
	}
}

func TestEmptyFileLoadsDefaults(t *testing.T) {
	dir := t.TempDir()
	write(t, dir, "empty.yaml", "")
	out, err := runIn(t, dir, "--config", "empty.yaml")
	if err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(out, "file: empty.yaml") || !strings.Contains(out, "log-level = info") {
		t.Errorf("unexpected output %q", out)
	}
}

func TestSearchPathDirectoryIsAnError(t *testing.T) {
	dir := t.TempDir()
	if err := os.Mkdir(filepath.Join(dir, "config.yaml"), 0o755); err != nil {
		t.Fatal(err)
	}
	_, err := runIn(t, dir)
	var bad *configulator.SearchPathError
	if !errors.As(err, &bad) {
		t.Fatalf("got %v, want a SearchPathError", err)
	}
}

func TestUnknownExtension(t *testing.T) {
	dir := t.TempDir()
	write(t, dir, "notes.txt", "log-level: debug\n")
	_, err := runIn(t, dir, "--config", "notes.txt")
	if err == nil || !strings.Contains(err.Error(), "no decoder configured") {
		t.Fatalf("got %v", err)
	}
}
