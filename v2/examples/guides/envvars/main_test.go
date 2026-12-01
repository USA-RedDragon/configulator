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

func TestNamesFromPrefixAndTags(t *testing.T) {
	out, err := load(map[string]string{
		"MYAPP_LOG_LEVEL":         "debug",
		"MYAPP_HTTP_LISTEN_PORT":  "9001",
		"MYAPP_TAGS":              "a,b,c",
		"MYAPP_CACHE_SERVER_ADDR": "cache.example.org:6379",
		"MYAPP_SCRATCH_DIR":       "/elsewhere",
	})
	if err != nil {
		t.Fatal(err)
	}
	for _, want := range []string{
		"log-level = debug",
		"http.listen-port = 9001",
		"tags = [a b c]",
		"cache.addr = cache.example.org:6379",
		"scratch-dir = /tmp/myapp",
	} {
		if !strings.Contains(out, want) {
			t.Errorf("output %q lacks %q", out, want)
		}
	}
}

func TestEmptyPrefix(t *testing.T) {
	out, err := load(map[string]string{"LOG_LEVEL": "warn"}, "-prefix", "")
	if err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(out, "log-level = warn") {
		t.Errorf("output %q lacks the log level", out)
	}
}

func TestDoubleUnderscoreSeparator(t *testing.T) {
	out, err := load(map[string]string{"MYAPP_HTTP__LISTEN_PORT": "9001", "MYAPP_HTTP_LISTEN_PORT": "7"}, "-separator", "__")
	if err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(out, "http.listen-port = 9001") {
		t.Errorf("output %q lacks the port", out)
	}
}

func TestBadPrefix(t *testing.T) {
	_, err := load(nil, "-prefix", "myapp_")
	var bad *configulator.BadEnvOptionsError
	if !errors.As(err, &bad) || bad.Field != "Prefix" {
		t.Fatalf("got %v, want a BadEnvOptionsError for Prefix", err)
	}
}

func TestBadValue(t *testing.T) {
	_, err := load(map[string]string{"MYAPP_HTTP_LISTEN_PORT": "abc"})
	var parse *configulator.ParseError
	if !errors.As(err, &parse) || parse.Source != "MYAPP_HTTP_LISTEN_PORT" {
		t.Fatalf("got %v, want a ParseError from MYAPP_HTTP_LISTEN_PORT", err)
	}
}
