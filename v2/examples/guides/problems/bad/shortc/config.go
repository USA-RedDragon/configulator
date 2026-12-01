// Package shortc has a config whose shorthand collides with the config file flag.
package shortc

// Config has a short tag that uses the letter of the config file flag.
type Config struct {
	Count int `name:"count" short:"c" default:"1" description:"how many"`
}

// Validate accepts every config.
func (c Config) Validate() error { return nil }
