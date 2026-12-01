package main

import (
	"bytes"
	"errors"
	"strings"
	"testing"

	configulator "github.com/USA-RedDragon/configulator/v2"
)

func env(m map[string]string) configulator.Getenv {
	return func(k string) (string, bool) { v, ok := m[k]; return v, ok }
}

func load(t *testing.T, m map[string]string, skip bool) (string, error) {
	t.Helper()
	var out bytes.Buffer
	err := run(env(m), skip, &out)
	return out.String(), err
}

func TestValidErrorIsReturnedAsIs(t *testing.T) {
	_, err := load(t, map[string]string{"MYAPP_TOKEN": "t", "MYAPP_HTTP_PORT": "80"}, false)
	var ve *ValidationError
	if !errors.As(err, &ve) || ve.Field != "http.port" {
		t.Fatalf("got %#v", err)
	}
	if _, ok := err.(*ValidationError); !ok {
		t.Fatalf("error is wrapped: %T", err)
	}
}

func TestLoadWithoutValidationSkipsValidate(t *testing.T) {
	out, err := load(t, map[string]string{"MYAPP_TOKEN": "t", "MYAPP_HTTP_PORT": "80"}, true)
	if err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(out, "http.port = 80") {
		t.Errorf("output %q", out)
	}
}

func TestRequiredStillCheckedWithoutValidation(t *testing.T) {
	_, err := load(t, nil, true)
	var req *configulator.RequiredError
	if !errors.As(err, &req) || req.Path != "token" {
		t.Fatalf("got %v", err)
	}
}

func TestValidateCrossField(t *testing.T) {
	_, err := load(t, map[string]string{"MYAPP_TOKEN": "t", "MYAPP_TLS_CERT": "a.pem"}, false)
	var ve *ValidationError
	if !errors.As(err, &ve) || ve.Field != "tls" {
		t.Fatalf("got %v", err)
	}
}

func TestEmptyValueCountsAsSet(t *testing.T) {
	if _, err := load(t, map[string]string{"MYAPP_TOKEN": ""}, false); err != nil {
		t.Fatal(err)
	}
}

func TestRequiredIsCheckedBeforeValidate(t *testing.T) {
	_, err := load(t, map[string]string{"MYAPP_HTTP_PORT": "80"}, false)
	var req *configulator.RequiredError
	if !errors.As(err, &req) {
		t.Fatalf("got %v", err)
	}
}
