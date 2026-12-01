package main

import (
	"bytes"
	"strings"
	"testing"

	configulator "github.com/USA-RedDragon/configulator/v2"
)

func env(m map[string]string) configulator.Getenv {
	return func(k string) (string, bool) { v, ok := m[k]; return v, ok }
}

func TestLayersApplyInOrder(t *testing.T) {
	var out bytes.Buffer
	err := run([]string{"--http.port", "9100"}, env(map[string]string{"MYAPP_HTTP_PORT": "9001", "MYAPP_HTTP_HOST": "example.com"}), &out)
	if err != nil {
		t.Fatal(err)
	}
	for _, want := range []string{"http.port = 9100", "http.host = example.com", "log-level = debug", "http.port  cli", "http.host  env"} {
		if !strings.Contains(out.String(), want) {
			t.Errorf("output lacks %q:\n%s", want, out.String())
		}
	}
}

func TestSecretIsRedacted(t *testing.T) {
	var out bytes.Buffer
	if err := run(nil, env(nil), &out); err != nil {
		t.Fatal(err)
	}
	if strings.Contains(out.String(), "alice:secret") || !strings.Contains(out.String(), "db.url = (redacted)") {
		t.Errorf("secret printed:\n%s", out.String())
	}
}
