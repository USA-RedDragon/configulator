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

func TestPrintConfigRedactsSecrets(t *testing.T) {
	out, err := load(map[string]string{"MYAPP_DB_PASSWORD": "hunter2", "MYAPP_API_KEY": "abc123", "MYAPP_API_PIN": "1234"})
	if err != nil {
		t.Fatal(err)
	}
	for _, secret := range []string{"hunter2", "abc123", "1234"} {
		if strings.Contains(out, secret) {
			t.Errorf("output %q contains the secret %q", out, secret)
		}
	}
	if !strings.Contains(out, "db.password = (redacted)") {
		t.Errorf("output %q lacks the redacted password", out)
	}
	if !strings.Contains(out, "key length: 6") {
		t.Errorf("the program cannot read the real key: %q", out)
	}
}

func TestParseErrorRedactsSecret(t *testing.T) {
	_, err := load(map[string]string{"MYAPP_API_PIN": "12x4"})
	var parse *configulator.ParseError
	if !errors.As(err, &parse) {
		t.Fatalf("got %v, want a ParseError", err)
	}
	if strings.Contains(err.Error(), "12x4") || parse.Value != "(redacted)" {
		t.Errorf("error %q shows the secret", err)
	}
}

func TestHelpOmitsSecretDefault(t *testing.T) {
	out, err := load(nil, "--help")
	if err != nil {
		t.Fatal(err)
	}
	if strings.Contains(out, "dev-only-key") {
		t.Errorf("help %q shows the secret default", out)
	}
	if !strings.Contains(out, `(default "db.example.com")`) {
		t.Errorf("help %q lacks the plain default", out)
	}
}
