// A hand-rolled loader: defaults, a YAML file, os.Getenv-style variables and stdlib flags.
package main

import (
	"flag"
	"fmt"
	"io"
	"os"
	"strconv"

	"github.com/goccy/go-yaml"
)

type Config struct {
	LogLevel string `yaml:"log-level"`
	HTTP     HTTP   `yaml:"http"`
	Workers  int    `yaml:"workers"`
	Metrics  bool   `yaml:"metrics"`
}

type HTTP struct {
	Host string `yaml:"host"`
	Port int    `yaml:"port"`
}

func load(args []string, getenv func(string) (string, bool), readFile func(string) ([]byte, error)) (*Config, error) {
	env := func(name string) string {
		v, _ := getenv(name)
		return v
	}
	cfg := Config{LogLevel: "info", HTTP: HTTP{Host: "localhost", Port: 8080}, Workers: 4, Metrics: true}

	fs := flag.NewFlagSet("myapp", flag.ContinueOnError)
	configPath := fs.String("config", "", "config file")
	logLevel := fs.String("log-level", "info", "log level")
	host := fs.String("http.host", "localhost", "listen address")
	port := fs.Int("http.port", 8080, "listen port")
	workers := fs.Int("workers", 4, "worker count")
	metrics := fs.Bool("metrics", true, "serve metrics")
	if err := fs.Parse(args); err != nil {
		return nil, err
	}

	path := *configPath
	if path == "" {
		path = env("MYAPP_CONFIG")
	}
	if path == "" {
		path = "config.yaml"
	}
	if data, err := readFile(path); err == nil {
		var f Config
		if err := yaml.Unmarshal(data, &f); err != nil {
			return nil, err
		}
		if f.LogLevel != "" {
			cfg.LogLevel = f.LogLevel
		}
		if f.HTTP.Host != "" {
			cfg.HTTP.Host = f.HTTP.Host
		}
		if f.HTTP.Port != 0 {
			cfg.HTTP.Port = f.HTTP.Port
		}
		if f.Workers != 0 {
			cfg.Workers = f.Workers
		}
		if f.Metrics {
			cfg.Metrics = true
		}
	}

	if v := env("MYAPP_LOG_LEVEL"); v != "" {
		cfg.LogLevel = v
	}
	if v := env("MYAPP_HTTP__HOST"); v != "" {
		cfg.HTTP.Host = v
	}
	if v := env("MYAPP_HTTP__PORT"); v != "" {
		cfg.HTTP.Port, _ = strconv.Atoi(v)
	}
	if v := env("MYAPP_WORKERS"); v != "" {
		cfg.Workers, _ = strconv.Atoi(v)
	}
	if v := env("MYAPP_METRICS"); v != "" {
		cfg.Metrics = v == "true"
	}

	if *logLevel != "info" {
		cfg.LogLevel = *logLevel
	}
	if *host != "localhost" {
		cfg.HTTP.Host = *host
	}
	if *port != 8080 {
		cfg.HTTP.Port = *port
	}
	if *workers != 4 {
		cfg.Workers = *workers
	}
	if !*metrics {
		cfg.Metrics = false
	}
	return &cfg, nil
}

func run(args []string, getenv func(string) (string, bool), readFile func(string) ([]byte, error), out io.Writer) error {
	cfg, err := load(args, getenv, readFile)
	if err != nil {
		return err
	}
	fmt.Fprintf(out, "log-level = %s\n", cfg.LogLevel)
	fmt.Fprintf(out, "http.host = %s\n", cfg.HTTP.Host)
	fmt.Fprintf(out, "http.port = %d\n", cfg.HTTP.Port)
	fmt.Fprintf(out, "workers = %d\n", cfg.Workers)
	fmt.Fprintf(out, "metrics = %t\n", cfg.Metrics)
	return nil
}

func main() {
	if err := run(os.Args[1:], os.LookupEnv, os.ReadFile, os.Stdout); err != nil {
		fmt.Fprintln(os.Stdout, err)
		os.Exit(1)
	}
}
