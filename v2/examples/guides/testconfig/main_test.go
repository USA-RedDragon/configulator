package main

import (
	"bytes"
	"errors"
	"io/fs"
	"strings"
	"testing"

	configulator "github.com/USA-RedDragon/configulator/v2"
)

func env(vars map[string]string) configulator.Getenv {
	return func(name string) (string, bool) {
		v, ok := vars[name]
		return v, ok
	}
}

func files(contents map[string]string) func(string) ([]byte, error) {
	return func(path string) ([]byte, error) {
		s, ok := contents[path]
		if !ok {
			return nil, fs.ErrNotExist
		}
		return []byte(s), nil
	}
}

// docgen:region defaults
func TestDefaults(t *testing.T) {
	cfg, err := configure(env(nil), files(nil)).Default()
	if err != nil {
		t.Fatal(err)
	}
	if cfg.LogLevel != "info" || cfg.HTTP.Port != 8080 {
		t.Errorf("got %+v", cfg)
	}
}

// docgen:end

// docgen:region layers
func TestEnvOverridesFile(t *testing.T) {
	getenv := env(map[string]string{"MYAPP_HTTP_PORT": "9001", "MYAPP_DB_URL": "postgres://bob@db.example.com/app"})
	readFile := files(map[string]string{"config.yaml": "log-level: debug\nhttp:\n  port: 9090\n"})

	cfg, err := configure(getenv, readFile).Load()
	if err != nil {
		t.Fatal(err)
	}
	if cfg.LogLevel != "debug" {
		t.Errorf("log-level = %q, want the file's debug", cfg.LogLevel)
	}
	if cfg.HTTP.Port != 9001 {
		t.Errorf("http.port = %d, want the environment's 9001", cfg.HTTP.Port)
	}
}

// docgen:end

func TestRunPrintsRedactedConfig(t *testing.T) {
	var out bytes.Buffer
	getenv := env(map[string]string{"MYAPP_DB_URL": "postgres://alice:hunter2@db.example.com/app"})
	if err := run(getenv, files(nil), &out); err != nil {
		t.Fatal(err)
	}
	if strings.Contains(out.String(), "hunter2") {
		t.Errorf("output leaks the secret: %q", out.String())
	}
}

// docgen:region errors
func TestMissingRequired(t *testing.T) {
	_, err := configure(env(nil), files(nil)).Load()
	var req *configulator.RequiredError
	if !errors.As(err, &req) {
		t.Fatalf("err = %v, want a RequiredError", err)
	}
	if req.Path != "db.url" {
		t.Errorf("Path = %q, want db.url", req.Path)
	}
}

func TestBadPort(t *testing.T) {
	getenv := env(map[string]string{"MYAPP_HTTP_PORT": "http", "MYAPP_DB_URL": "x"})
	_, err := configure(getenv, files(nil)).Load()
	var pe *configulator.ParseError
	if !errors.As(err, &pe) {
		t.Fatalf("err = %v, want a ParseError", err)
	}
	if pe.Path != "http.port" || pe.Source != "MYAPP_HTTP_PORT" {
		t.Errorf("got path %q source %q", pe.Path, pe.Source)
	}
}

// docgen:end

func TestExplicitFileMissing(t *testing.T) {
	c := configure(env(map[string]string{"MYAPP_DB_URL": "x"}), files(nil)).
		WithFile(&configulator.FileOptions{Explicit: "/etc/myapp.yaml"})
	_, err := c.Load()
	var missing *configulator.MissingFileError
	if !errors.As(err, &missing) {
		t.Fatalf("err = %v, want a MissingFileError", err)
	}
}

func TestReaderErrorIsNotAbsence(t *testing.T) {
	readFile := func(string) ([]byte, error) { return nil, errors.New("permission denied") }
	_, err := configure(env(map[string]string{"MYAPP_DB_URL": "x"}), readFile).Load()
	var sp *configulator.SearchPathError
	if !errors.As(err, &sp) {
		t.Fatalf("err = %v, want a SearchPathError", err)
	}
	t.Log(err)
}

func TestDefaultSkipsRequired(t *testing.T) {
	cfg, err := configure(env(nil), files(nil)).Default()
	if err != nil || cfg.DB.URL != "" {
		t.Fatalf("got %+v, %v", cfg, err)
	}
	t.Logf("Default returned no error and db.url = %q", cfg.DB.URL)
}
