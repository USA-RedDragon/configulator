package main

import (
	"bytes"
	"strings"
	"testing"
)

func noEnv(string) (string, bool) { return "", false }

func load(args ...string) (string, error) {
	var out bytes.Buffer
	err := run(args, noEnv, &out)
	return out.String(), err
}

func TestReadsTOML(t *testing.T) {
	out, err := load()
	if err != nil {
		t.Fatal(err)
	}
	for _, want := range []string{"timeout = 45s", "db.pool = 20", "db.url = postgres://alice@db.example.com/app"} {
		if !strings.Contains(out, want) {
			t.Errorf("output %q lacks %q", out, want)
		}
	}
}

func TestUnknownKeyIgnoredByDefault(t *testing.T) {
	out, err := load("--config", "extra.toml")
	if err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(out, "db.pool = 20") {
		t.Errorf("unexpected output %q", out)
	}
}

func TestStrictRejectsUnknownKey(t *testing.T) {
	_, err := load("--config", "extra.toml", "--strict")
	if err == nil || !strings.Contains(err.Error(), "missing in the target struct") {
		t.Fatalf("got %v", err)
	}
}

func TestWrongTypeIsAnError(t *testing.T) {
	_, err := load("--config", "badpool.toml")
	if err == nil || !strings.Contains(err.Error(), "badpool.toml") {
		t.Fatalf("got %v", err)
	}
}
