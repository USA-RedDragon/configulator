package main

import (
	"bytes"
	"io/fs"
	"testing"
)

func runWith(t *testing.T, args []string, env map[string]string, files map[string]string) string {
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
	if err := run(args, getenv, readFile, &out); err != nil {
		t.Fatal(err)
	}
	return out.String()
}

func TestLayers(t *testing.T) {
	got := runWith(t,
		[]string{"-log-level=warn"},
		map[string]string{"MYAPP_HTTP__PORT": "9001"},
		map[string]string{"config.yaml": "log-level: debug\nhttp:\n  host: example.com\n  port: 9090\n"})
	want := "log-level = warn\nhttp.host = example.com\nhttp.port = 9001\nworkers = 4\nmetrics = true\n"
	if got != want {
		t.Errorf("got %q, want %q", got, want)
	}
}

func TestConfigPathFromEnvironment(t *testing.T) {
	got := runWith(t, nil,
		map[string]string{"MYAPP_CONFIG": "/etc/myapp.yaml"},
		map[string]string{"/etc/myapp.yaml": "workers: 8\n"})
	if want := "log-level = info\nhttp.host = localhost\nhttp.port = 8080\nworkers = 8\nmetrics = true\n"; got != want {
		t.Errorf("got %q, want %q", got, want)
	}
}

func TestFileZeroValuesAreIgnored(t *testing.T) {
	got := runWith(t, nil, nil, map[string]string{"config.yaml": "workers: 0\nmetrics: false\n"})
	if want := "log-level = info\nhttp.host = localhost\nhttp.port = 8080\nworkers = 4\nmetrics = true\n"; got != want {
		t.Errorf("got %q, want %q", got, want)
	}
}

func TestFlagEqualToDefaultDoesNotOverrideEnvironment(t *testing.T) {
	got := runWith(t, []string{"-http.port=8080"}, map[string]string{"MYAPP_HTTP__PORT": "9001"}, nil)
	if want := "log-level = info\nhttp.host = localhost\nhttp.port = 9001\nworkers = 4\nmetrics = true\n"; got != want {
		t.Errorf("got %q, want %q", got, want)
	}
}
