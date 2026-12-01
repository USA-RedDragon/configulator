package main

import (
	"bytes"
	"strings"
	"testing"
)

func exec(args ...string) (string, error) {
	env := func(string) (string, bool) { return "", false }
	var out bytes.Buffer
	err := run(args, env, &out)
	return out.String(), err
}

func TestBoolFlagTakesValueOnlyAfterEquals(t *testing.T) {
	out, err := exec("-debug=false")
	if err != nil || !strings.Contains(out, "debug = false") {
		t.Fatalf("got %q, %v", out, err)
	}
	out, err = exec("--debug=false")
	if err != nil || !strings.Contains(out, "debug = false") {
		t.Fatalf("got %q, %v", out, err)
	}
	if _, err := exec("-debug", "false"); err == nil || !strings.Contains(err.Error(), `unexpected arguments ["false"]`) {
		t.Fatalf("got %v", err)
	}
}

func TestNoShorthand(t *testing.T) {
	if _, err := exec("-c", "config.json"); err == nil || !strings.Contains(err.Error(), "flag provided but not defined: -c") {
		t.Fatalf("got %v", err)
	}
}

func TestNestedFlagUsesDot(t *testing.T) {
	out, err := exec("-http.port", "9000")
	if err != nil || !strings.Contains(out, "http.port = 9000") {
		t.Fatalf("got %q, %v", out, err)
	}
}

func TestConfigFlagMissingFile(t *testing.T) {
	if _, err := exec("-config", "absent.json"); err == nil || !strings.Contains(err.Error(), "config file absent.json") {
		t.Fatalf("got %v", err)
	}
}
