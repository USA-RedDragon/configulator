package main

import (
	"bytes"
	"strings"
	"testing"
)

func exec(t *testing.T, persistent bool, args ...string) (string, error) {
	t.Helper()
	env := func(string) (string, bool) { return "", false }
	var out bytes.Buffer
	err := run(args, persistent, env, &out)
	return out.String(), err
}

func TestFlagsBeforeAndAfterSubcommand(t *testing.T) {
	for _, args := range [][]string{
		{"--http.port", "9000", "serve"},
		{"serve", "--http.port", "9000"},
		{"serve", "--tls", "--http.port=9000"},
	} {
		out, err := exec(t, true, args...)
		if err != nil {
			t.Fatalf("%v: %v", args, err)
		}
		if want := ":9000\n"; !strings.HasSuffix(out, want) {
			t.Errorf("%v: output %q lacks %q", args, out, want)
		}
	}
}

func TestSubcommandKeepsOwnFlag(t *testing.T) {
	if _, err := exec(t, true, "show", "--tls"); err == nil {
		t.Fatal("show accepted the serve flag --tls")
	}
}

func TestHelpListsGlobalFlags(t *testing.T) {
	out, err := exec(t, true, "serve", "--help")
	if err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(out, "Global Flags:") || !strings.Contains(out, "--http.port") {
		t.Errorf("help lacks the global flags:\n%s", out)
	}
}

func TestFlagsBoundToFlagsFailOnSubcommand(t *testing.T) {
	_, err := exec(t, false, "serve", "--http.port", "1")
	if err == nil || err.Error() != "unknown flag: --http.port" {
		t.Fatalf("got %v", err)
	}
	if _, err := exec(t, false, "--http.port", "1"); err != nil {
		t.Fatalf("root command: %v", err)
	}
}
