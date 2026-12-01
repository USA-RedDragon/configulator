package main

import (
	"bytes"
	"errors"
	"strings"
	"testing"

	configulator "github.com/USA-RedDragon/configulator/v2"
)

func environ(vars map[string]string) configulator.Getenv {
	return func(name string) (string, bool) {
		v, ok := vars[name]
		return v, ok
	}
}

func load(vars map[string]string, args ...string) (string, error) {
	var out bytes.Buffer
	err := run(args, environ(vars), &out)
	return out.String(), err
}

func TestDefaultsParsedAtLoad(t *testing.T) {
	out, err := load(nil, "absent.yaml")
	if err != nil {
		t.Fatal(err)
	}
	for _, want := range []string{"listen = 127.0.0.1", "level = warn"} {
		if !strings.Contains(out, want) {
			t.Errorf("output %q lacks %q", out, want)
		}
	}
}

func TestFileAndEnvUseUnmarshalText(t *testing.T) {
	out, err := load(map[string]string{"MYAPP_LISTEN": "10.0.0.1", "MYAPP_LEVEL": "DEBUG"})
	if err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(out, "listen = 10.0.0.1") || !strings.Contains(out, "level = debug") {
		t.Errorf("unexpected output %q", out)
	}
	out, err = load(nil)
	if err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(out, "level = error") {
		t.Errorf("file value missing from %q", out)
	}
}

func TestBadTextIsParseError(t *testing.T) {
	_, err := load(map[string]string{"MYAPP_LEVEL": "loud"})
	var parse *configulator.ParseError
	if !errors.As(err, &parse) || parse.Path != "level" {
		t.Fatalf("got %v, want a ParseError for level", err)
	}
}
