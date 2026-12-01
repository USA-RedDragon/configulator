package main

//go:generate go tool configulator -type Config -flags std

type Config struct {
	Name string `name:"name" short:"n" description:"display name"`
}

func (c Config) Validate() error { return nil }

func main() {}
