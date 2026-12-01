// Check a loaded config with a Validate method.
package main

//go:generate go tool configulator -type Config -flags none

import (
	"errors"
	"fmt"
	"io"
	"os"

	configulator "github.com/USA-RedDragon/configulator/v2"
)

type Config struct {
	Token string `name:"token" required:"true" secret:"true" description:"API token"`
	HTTP  HTTP   `name:"http"`
	TLS   TLS    `name:"tls"`
}

type HTTP struct {
	Host string `name:"host" default:"localhost" description:"listen address"`
	Port uint16 `name:"port" default:"8080" description:"listen port"`
}

type TLS struct {
	Cert string `name:"cert" description:"certificate file"`
	Key  string `name:"key" description:"private key file"`
}

// ValidationError is the error Validate returns.
type ValidationError struct {
	Field  string
	Reason string
}

func (e *ValidationError) Error() string {
	return fmt.Sprintf("invalid config: %s: %s", e.Field, e.Reason)
}

// docgen:region validate
func (c Config) Validate() error {
	if c.HTTP.Port < 1024 {
		return &ValidationError{Field: "http.port", Reason: "must be 1024 or higher"}
	}
	if (c.TLS.Cert == "") != (c.TLS.Key == "") {
		return &ValidationError{Field: "tls", Reason: "cert and key must be set together"}
	}
	return nil
}

// docgen:end

// docgen:region run
func run(getenv configulator.Getenv, skipValidation bool, out io.Writer) error {
	c := configulator.New(ConfigSchema()).
		WithEnvironmentVariables(&configulator.EnvironmentVariableOptions{Prefix: "MYAPP_"}).
		WithEnviron(getenv)

	load := c.Load
	if skipValidation {
		load = c.LoadWithoutValidation
	}
	cfg, err := load()
	if err != nil {
		var ve *ValidationError
		if errors.As(err, &ve) {
			fmt.Fprintf(out, "field %s failed validation\n", ve.Field)
		}
		return err
	}
	_, err = fmt.Fprint(out, cfg.PrintConfig())
	return err
}

// docgen:end

func main() {
	err := run(os.LookupEnv, os.Getenv("MYAPP_SKIP_VALIDATION") != "", os.Stdout)
	if err != nil {
		fmt.Fprintln(os.Stdout, "error:", err)
	}
}
