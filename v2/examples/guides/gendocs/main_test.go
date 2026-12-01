package main

import (
	"bytes"
	"strings"
	"testing"
)

func TestRun(t *testing.T) {
	env := map[string]string{"MYAPP_HTTP_PORT": "9001"}
	getenv := func(name string) (string, bool) {
		v, ok := env[name]
		return v, ok
	}
	var out bytes.Buffer
	if err := run([]string{"-timeout=5s"}, getenv, &out); err != nil {
		t.Fatal(err)
	}
	for _, want := range []string{"log-level = debug", "http.port = 9001", "db.url = (redacted)"} {
		if !strings.Contains(out.String(), want) {
			t.Errorf("output %q lacks %q", out.String(), want)
		}
	}
}
