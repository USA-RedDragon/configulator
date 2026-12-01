package main

import (
	"bytes"
	"errors"
	iofs "io/fs"
	"strings"
	"testing"

	configulator "github.com/USA-RedDragon/configulator/v2"
)

func TestEveryScenarioTriggersItsType(t *testing.T) {
	for _, s := range scenarios {
		t.Run(s.name, func(t *testing.T) {
			err := s.load()
			if err == nil {
				t.Fatal("Load returned no error")
			}
			if !s.is(err) {
				t.Fatalf("errors.As does not match: %T %v", err, err)
			}
		})
	}
}

func TestFieldsOfEachError(t *testing.T) {
	byName := map[string]error{}
	for _, s := range scenarios {
		byName[s.name] = s.load()
	}

	var pe *configulator.ParseError
	if !errors.As(byName["ParseError from an env var"], &pe) || pe.Path != "http.port" || pe.Source != "MYAPP_HTTP_PORT" || pe.Value != "eighty" {
		t.Errorf("env ParseError: %+v", pe)
	}
	if !errors.As(byName["ParseError from a JSON file"], &pe) || pe.Source != "config.json" {
		t.Errorf("file ParseError: %+v", pe)
	}

	var de *configulator.DecodeError
	if !errors.As(byName["DecodeError from malformed JSON"], &de) || de.Path != "config.json" {
		t.Errorf("DecodeError: %+v", de)
	}

	var ue *configulator.UnknownKeyError
	if !errors.As(byName["UnknownKeyError from a misspelled key"], &ue) || ue.Path != "http.prot" {
		t.Errorf("UnknownKeyError: %+v", ue)
	}

	var oe *configulator.OpaqueSpellingError
	if !errors.As(byName["OpaqueSpellingError from a TOML table where a string belongs"], &oe) || oe.Path != "timeout" {
		t.Errorf("OpaqueSpellingError: %+v", oe)
	}

	var me *configulator.MissingFileError
	if !errors.As(byName["MissingFileError from an explicit file"], &me) || me.Path != "missing.json" {
		t.Errorf("MissingFileError: %+v", me)
	}

	var se *configulator.SearchPathError
	if !errors.As(byName["SearchPathError from a directory"], &se) || se.Path != "config.json" {
		t.Errorf("SearchPathError: %+v", se)
	}

	var ne *configulator.NoFileFoundError
	if !errors.As(byName["NoFileFoundError with RequireFound"], &ne) || len(ne.Searched) != 1 {
		t.Errorf("NoFileFoundError: %+v", ne)
	}

	var re *configulator.RequiredError
	if !errors.As(byName["RequiredError from an unset field"], &re) || re.Path != "token" {
		t.Errorf("RequiredError: %+v", re)
	}

	var be *configulator.BadEnvOptionsError
	if !errors.As(byName["BadEnvOptionsError from a lowercase prefix"], &be) || be.Field != "Prefix" || be.Value != "myapp_" {
		t.Errorf("BadEnvOptionsError: %+v", be)
	}

	var fe *configulator.FlagConflictError
	if !errors.As(byName["FlagConflictError from a taken flag name"], &fe) || fe.Flag != "http.port" || fe.Shorthand != "" {
		t.Errorf("FlagConflictError name: %+v", fe)
	}
	if !errors.As(byName["FlagConflictError from a taken shorthand"], &fe) || fe.Shorthand != "p" || fe.Existing != "verbose" {
		t.Errorf("FlagConflictError shorthand: %+v", fe)
	}
}

func TestMissingFileUnwrapsToFsError(t *testing.T) {
	for _, s := range scenarios {
		if !strings.HasPrefix(s.name, "MissingFileError") {
			continue
		}
		if err := s.load(); !errors.Is(err, iofs.ErrNotExist) {
			t.Errorf("errors.Is(err, fs.ErrNotExist) is false for %v", err)
		}
	}
}

func TestRunPrintsEveryScenario(t *testing.T) {
	var out bytes.Buffer
	if err := run(&out); err != nil {
		t.Fatal(err)
	}
	if got := strings.Count(out.String(), "errors.As matches: true"); got != len(scenarios) {
		t.Errorf("%d of %d scenarios matched", got, len(scenarios))
	}
}
