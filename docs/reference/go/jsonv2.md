# Package decoders/jsonv2

The package at `github.com/USA-RedDragon/configulator/v2/decoders/jsonv2`. See [pkg.go.dev](https://pkg.go.dev/github.com/USA-RedDragon/configulator/v2/decoders/jsonv2).

<!-- docgen:doc pkg=decoders/jsonv2 -->
Package jsonv2 has JSON decoders for FileOptions.Decoders, built on encoding/json/v2.
<!-- /docgen:doc -->

## Strict

<!-- docgen:doc pkg=decoders/jsonv2 name=Strict -->
Strict rejects unknown members.
<!-- /docgen:doc -->

## Lenient

<!-- docgen:doc pkg=decoders/jsonv2 name=Lenient -->
Lenient ignores unknown members.
<!-- /docgen:doc -->

## Example

<!-- docgen:code file=v2/examples/jsonv2/main.go -->
```go
// encoding/json/v2 and env only, no third-party dependencies.
package main

//go:generate go tool configulator -type Config -flags none

import (
	"fmt"
	"time"

	configulator "github.com/USA-RedDragon/configulator/v2"
)

type Config struct {
	Listen  string        `name:"listen" default:":8080"`
	Timeout time.Duration `name:"timeout" default:"30s"`
}

func (c Config) Validate() error { return nil }

func main() {
	cfg, err := configulator.New(ConfigSchema()).
		WithFile(&configulator.FileOptions{Search: []string{"config.json"}}).
		WithEnvironmentVariables(&configulator.EnvironmentVariableOptions{Prefix: "APP_"}).
		Load()
	if err != nil {
		panic(err)
	}
	fmt.Printf("listen=%s timeout=%s\n", cfg.Listen, cfg.Timeout)
}
```
<!-- /docgen:code -->
