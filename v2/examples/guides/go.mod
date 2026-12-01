module github.com/USA-RedDragon/configulator/v2/examples/guides

go 1.27

require (
	github.com/USA-RedDragon/configulator/v2 v2.0.0
	github.com/goccy/go-yaml v1.19.2
	github.com/pelletier/go-toml/v2 v2.4.3
	github.com/spf13/cobra v1.10.2
	github.com/spf13/pflag v1.1.0
)

require (
	github.com/dave/jennifer v1.7.1 // indirect
	github.com/inconshreveable/mousetrap v1.1.0 // indirect
	golang.org/x/mod v0.43.0 // indirect
	golang.org/x/sync v0.25.0 // indirect
	golang.org/x/tools v0.53.0 // indirect
)

replace github.com/USA-RedDragon/configulator/v2 => ../..

tool github.com/USA-RedDragon/configulator/v2/cmd/configulator
