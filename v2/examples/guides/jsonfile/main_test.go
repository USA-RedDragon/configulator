package main

import (
	"bytes"
	"errors"
	"strings"
	"testing"

	configulator "github.com/USA-RedDragon/configulator/v2"
)

func noEnv(string) (string, bool) { return "", false }

func load(args ...string) (string, error) {
	var out bytes.Buffer
	err := run(args, noEnv, &out)
	return out.String(), err
}

func TestReadsJSON(t *testing.T) {
	out, err := load()
	if err != nil {
		t.Fatal(err)
	}
	for _, want := range []string{"timeout = 45s", "http.port = 9090", "http.host = localhost"} {
		if !strings.Contains(out, want) {
			t.Errorf("output %q lacks %q", out, want)
		}
	}
}

func TestStrictRejectsUnknownKey(t *testing.T) {
	_, err := load("--config", "extra.json")
	var unknown *configulator.UnknownKeyError
	if !errors.As(err, &unknown) || unknown.Path != "http.tls" {
		t.Fatalf("got %v, want an UnknownKeyError for http.tls", err)
	}
}

func TestLenientIgnoresUnknownKey(t *testing.T) {
	out, err := load("--config", "extra.json", "--lenient")
	if err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(out, "http.port = 9090") {
		t.Errorf("unexpected output %q", out)
	}
}

func TestWrongTypeIsParseError(t *testing.T) {
	_, err := load("--config", "badport.json")
	var parse *configulator.ParseError
	if !errors.As(err, &parse) || parse.Path != "http.port" {
		t.Fatalf("got %v, want a ParseError for http.port", err)
	}
}
