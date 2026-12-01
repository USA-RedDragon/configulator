// Package deps holds the imports that the guide packages share until each is used.
package deps

import (
	_ "github.com/pelletier/go-toml/v2"
	_ "github.com/spf13/cobra"
	_ "github.com/spf13/pflag"
)
