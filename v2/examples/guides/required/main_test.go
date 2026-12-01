package main

import (
	"bytes"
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

func load(vars map[string]string, args ...string) string {
	var out bytes.Buffer
	if err := run(args, environ(vars), &out); err != nil {
		return "error: " + err.Error()
	}
	return out.String()
}

func TestMissingRequiredField(t *testing.T) {
	if got := load(nil); got != "missing setting: db.url\n" {
		t.Errorf("got %q", got)
	}
}

func TestRequiredSetByEnv(t *testing.T) {
	got := load(map[string]string{"MYAPP_DB_URL": "postgres://db.example.com/app"})
	if !strings.Contains(got, "cache = <unset>") {
		t.Errorf("optional struct should stay unset, got %q", got)
	}
}

func TestOptionalStructChecksFieldsOnlyWhenPresent(t *testing.T) {
	env := map[string]string{"MYAPP_DB_URL": "x"}
	if got := load(env, "--cache.ttl=1m"); got != "missing setting: cache.addr\n" {
		t.Errorf("got %q", got)
	}
	env["MYAPP_CACHE_ADDR"] = "cache.example.com:6379"
	if got := load(env, "--cache.ttl=1m"); !strings.Contains(got, "cache.addr = cache.example.com:6379") {
		t.Errorf("got %q", got)
	}
}

func TestEmptyValueCountsAsSet(t *testing.T) {
	got := load(map[string]string{"MYAPP_DB_URL": "x", "MYAPP_REGION": ""})
	if !strings.Contains(got, "region = \n") {
		t.Errorf("got %q", got)
	}
}
