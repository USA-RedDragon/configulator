package main

import (
	"bytes"
	"io/fs"
	"strings"
	"testing"
)

func env(m map[string]string) func(string) (string, bool) {
	return func(k string) (string, bool) { v, ok := m[k]; return v, ok }
}

func files(m map[string]string) func(string) ([]byte, error) {
	return func(p string) ([]byte, error) {
		if v, ok := m[p]; ok {
			return []byte(v), nil
		}
		return nil, fs.ErrNotExist
	}
}

func exec(t *testing.T, args []string, e, f map[string]string) (string, error) {
	t.Helper()
	var out bytes.Buffer
	err := run(args, "", env(e), files(f), &out)
	return out.String(), err
}

func TestFlagsOverrideEnvAndFile(t *testing.T) {
	out, err := exec(t, []string{"-p", "7000"},
		map[string]string{"MYAPP_HTTP_PORT": "8000", "MYAPP_LOG_LEVEL": "warn"},
		map[string]string{"config.yaml": "http:\n  port: 9000\n  host: example.com\n"})
	if err != nil {
		t.Fatal(err)
	}
	for _, want := range []string{"http.port = 7000", "log-level = warn", "http.host = example.com"} {
		if !strings.Contains(out, want) {
			t.Errorf("output %q lacks %q", out, want)
		}
	}
}

func TestConfigFlagPicksFile(t *testing.T) {
	out, err := exec(t, []string{"-c", "other.yaml"}, nil,
		map[string]string{"other.yaml": "log-level: error\n"})
	if err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(out, "log-level = error") {
		t.Errorf("output %q lacks the file value", out)
	}
}

func TestMissingConfigFlagFileFails(t *testing.T) {
	_, err := exec(t, []string{"--config", "nope.yaml"}, nil, nil)
	if err == nil || !strings.Contains(err.Error(), "config file nope.yaml") {
		t.Fatalf("got %v", err)
	}
}

func TestSecretHiddenInPrintAndHelp(t *testing.T) {
	out, err := exec(t, []string{"--token", "hunter2"}, nil, nil)
	if err != nil {
		t.Fatal(err)
	}
	if strings.Contains(out, "hunter2") || !strings.Contains(out, "token = (redacted)") {
		t.Errorf("secret shown: %q", out)
	}
	help, err := exec(t, []string{"--help"}, nil, nil)
	if err != nil {
		t.Fatal(err)
	}
	if strings.Contains(help, "changeme") {
		t.Errorf("help shows the secret default:\n%s", help)
	}
}

func TestWithoutContextFromContextFails(t *testing.T) {
	var out bytes.Buffer
	err := run(nil, "no-context", env(nil), files(nil), &out)
	if err == nil || !strings.Contains(err.Error(), "no Configulator") {
		t.Fatalf("got %v", err)
	}
}

func TestCobraPrintsErrorsUnlessSilenced(t *testing.T) {
	var out bytes.Buffer
	err := run([]string{"--config", "nope.yaml"}, "cobra-errors", env(nil), files(nil), &out)
	if err == nil || !strings.HasPrefix(out.String(), "Error: ") {
		t.Fatalf("got %v, output %q", err, out.String())
	}
	out.Reset()
	err = run([]string{"--config", "nope.yaml"}, "", env(nil), files(nil), &out)
	if err == nil || out.Len() != 0 {
		t.Fatalf("got %v, output %q", err, out.String())
	}
}
