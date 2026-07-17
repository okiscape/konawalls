package main

import (
	"okiscape/konawalls/utils/entrypoint"
	"os"
)

func main() {
	args := os.Args[1:]
	if len(args) == 0 {
		entrypoint.Help()
		return
	}

	switch args[0] {
	case "get":
		entrypoint.Get(args[1:])
	case "version":
		entrypoint.Version()
	default:
		entrypoint.Help()
	}
}
