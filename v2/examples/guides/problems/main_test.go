package main

import (
	"bytes"
	"strings"
	"testing"
)

func TestScenarios(t *testing.T) {
	env := func(m map[string]string) func(string) (string, bool) {
		return func(k string) (string, bool) { v, ok := m[k]; return v, ok }
	}
	cases := []struct {
		scenario string
		env      map[string]string
		wantType string
	}{
		{"flag-conflict", nil, "*configulator.FlagConflictError"},
		{"unknown-key", nil, "*configulator.DecodeError"},
		{"missing-file", nil, "*configulator.MissingFileError"},
		{"no-file", nil, "*configulator.NoFileFoundError"},
		{"bad-env", map[string]string{"MYAPP_HTTP_PORT": "eighty"}, "*configulator.ParseError"},
	}
	for _, c := range cases {
		var out bytes.Buffer
		if err := run([]string{c.scenario}, env(c.env), &out); err != nil {
			t.Fatalf("%s: %v", c.scenario, err)
		}
		if !strings.HasPrefix(out.String(), c.wantType+"\n") {
			t.Errorf("%s: got %q, want type %s", c.scenario, out.String(), c.wantType)
		}
	}
}
