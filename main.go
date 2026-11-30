package main

import (
	"okiscape/konawalls/utils/entrypoint"
	"os"
)

func main() {
	os.Exit(run())
}

func run() int {
	args := os.Args[1:]
	if len(args) == 0 {
		entrypoint.Help()
		return 0
	}

	switch args[0] {
	case "get":
		return entrypoint.Get(args[1:])
	case "version":
		entrypoint.Version()
		return 0
	default:
		entrypoint.Help()
		return 0
	}
}
