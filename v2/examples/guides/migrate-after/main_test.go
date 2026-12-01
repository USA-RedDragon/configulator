package main

import (
	"bytes"
	"errors"
	"io/fs"
	"testing"

	configulator "github.com/USA-RedDragon/configulator/v2"
)

func runWith(t *testing.T, args []string, env map[string]string, files map[string]string) (string, error) {
	t.Helper()
	getenv := func(name string) (string, bool) {
		v, ok := env[name]
		return v, ok
	}
	readFile := func(path string) ([]byte, error) {
		s, ok := files[path]
		if !ok {
			return nil, fs.ErrNotExist
		}
		return []byte(s), nil
	}
	var out bytes.Buffer
	err := run(args, getenv, readFile, &out)
	return out.String(), err
}

func TestLayers(t *testing.T) {
	got, err := runWith(t,
		[]string{"-log-level=warn"},
		map[string]string{"MYAPP_HTTP__PORT": "9001"},
		map[string]string{"config.yaml": "log-level: debug\nhttp:\n  host: example.com\n  port: 9090\n"})
	if err != nil {
		t.Fatal(err)
	}
	want := "log-level = warn\nhttp.host = example.com\nhttp.port = 9001\nworkers = 4\nmetrics = true\n"
	if got != want {
		t.Errorf("got %q, want %q", got, want)
	}
}

func TestConfigPathFromEnvironment(t *testing.T) {
	got, err := runWith(t, nil,
		map[string]string{"MYAPP_CONFIG": "/etc/myapp.yaml"},
		map[string]string{"/etc/myapp.yaml": "workers: 8\n"})
	if err != nil {
		t.Fatal(err)
	}
	if want := "log-level = info\nhttp.host = localhost\nhttp.port = 8080\nworkers = 8\nmetrics = true\n"; got != want {
		t.Errorf("got %q, want %q", got, want)
	}
}

func TestFileZeroValuesStick(t *testing.T) {
	got, err := runWith(t, nil, nil, map[string]string{"config.yaml": "workers: 0\nmetrics: false\n"})
	if err != nil {
		t.Fatal(err)
	}
	if want := "log-level = info\nhttp.host = localhost\nhttp.port = 8080\nworkers = 0\nmetrics = false\n"; got != want {
		t.Errorf("got %q, want %q", got, want)
	}
}

func TestFlagEqualToDefaultOverridesEnvironment(t *testing.T) {
	got, err := runWith(t, []string{"-http.port=8080"}, map[string]string{"MYAPP_HTTP__PORT": "9001"}, nil)
	if err != nil {
		t.Fatal(err)
	}
	if want := "log-level = info\nhttp.host = localhost\nhttp.port = 8080\nworkers = 4\nmetrics = true\n"; got != want {
		t.Errorf("got %q, want %q", got, want)
	}
}

func TestBadPortIsAnError(t *testing.T) {
	_, err := runWith(t, nil, map[string]string{"MYAPP_HTTP__PORT": "abc"}, nil)
	var pe *configulator.ParseError
	if !errors.As(err, &pe) || pe.Path != "http.port" {
		t.Fatalf("err = %v, want a ParseError for http.port", err)
	}
}

func TestMissingExplicitFileIsAnError(t *testing.T) {
	_, err := runWith(t, nil, map[string]string{"MYAPP_CONFIG": "/etc/absent.yaml"}, nil)
	var missing *configulator.MissingFileError
	if !errors.As(err, &missing) {
		t.Fatalf("err = %v, want a MissingFileError", err)
	}
}
