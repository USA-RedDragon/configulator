package main

//go:generate go tool configulator -type Config -flags none

type Config struct {
	Name string `name:"name" default:"demo" description:"display name"`
}

func main() {}
