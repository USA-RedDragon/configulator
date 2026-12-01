package main

import (
	"bytes"
	"io/fs"
	"strings"
	"testing"

	configulator "github.com/USA-RedDragon/configulator/v2"
)

func exec(t *testing.T, args []string, env map[string]string, files map[string]string) string {
	t.Helper()
	getenv := func(k string) (string, bool) { v, ok := env[k]; return v, ok }
	read := func(p string) ([]byte, error) {
		if v, ok := files[p]; ok {
			return []byte(v), nil
		}
		return nil, fs.ErrNotExist
	}
	var out bytes.Buffer
	if err := run(args, getenv, read, &out); err != nil {
		t.Fatal(err)
	}
	return out.String()
}

func TestLayersAreReported(t *testing.T) {
	out := exec(t, []string{"--http.host", "0.0.0.0"},
		map[string]string{"MYAPP_HTTP_PORT": "9001"},
		map[string]string{"config.yaml": "log-level: debug\n"})
	for _, want := range []string{
		"http.host              cli      --http.host",
		"http.port              env      MYAPP_HTTP_PORT",
		"log-level              file     config.yaml",
		"token has no origin",
		`how=search`,
	} {
		if !strings.Contains(out, want) {
			t.Errorf("output lacks %q:\n%s", want, out)
		}
	}
}

func TestCollectionElementPaths(t *testing.T) {
	out := exec(t, nil, nil, map[string]string{"config.yaml": "peers:\n  - name: bob\npools:\n  eu.west: {}\n"})
	for _, want := range []string{
		"peers[0].name",
		"peers[0].slots         default  element default",
		`pools."eu.west".size   default  element default`,
	} {
		if !strings.Contains(out, want) {
			t.Errorf("output lacks %q:\n%s", want, out)
		}
	}
}

func TestConfigFlagIsReported(t *testing.T) {
	out := exec(t, []string{"-c", "other.yaml"}, nil, map[string]string{"other.yaml": "log-level: warn\n"})
	if !strings.Contains(out, `path="other.yaml" how=config flag`) {
		t.Errorf("output:\n%s", out)
	}
}

func TestNoFile(t *testing.T) {
	out := exec(t, nil, nil, nil)
	if !strings.Contains(out, `path="" how=none searched=[config.yaml]`) {
		t.Errorf("output:\n%s", out)
	}
}

func TestReportBeforeLoadIsEmpty(t *testing.T) {
	c := configulator.New(ConfigSchema())
	rep := c.Report()
	if len(rep.Paths()) != 0 {
		t.Errorf("paths before Load: %v", rep.Paths())
	}
	if _, ok := rep.Origin("http.port"); ok {
		t.Error("origin before Load")
	}
}
