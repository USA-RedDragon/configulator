// Package emptydefault has a config with an empty default tag.
package emptydefault

// Config has a default tag with no value.
type Config struct {
	Name string `name:"name" default:"" description:"name"`
}

// Validate accepts every config.
func (c Config) Validate() error { return nil }
