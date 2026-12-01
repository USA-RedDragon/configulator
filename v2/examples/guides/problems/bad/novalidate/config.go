// Package novalidate has a config with no Validate method.
package novalidate

// Config has no Validate method.
type Config struct {
	Name string `name:"name" default:"alice" description:"name"`
}
