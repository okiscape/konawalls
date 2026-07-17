package main

import (
	"fmt"
	"okiscape/konawalls/utils/entrypoint"
	"os"
)

func main() {
	args := os.Args[1:]
	if len(args) == 0 {
		fmt.Println("konawalls! - quick new wallpaper changer\nkonawalls get - get new wallpapers\n\nSources: https://github.com/okiscape/konawalls")
		return
	}

	switch args[0] {
	case "get":
		entrypoint.Get(args[1:])
	case "version":
		entrypoint.Version()
	default:
		fmt.Println("konawalls! - quick new wallpaper changer\nkonawalls get - get new wallpapers\n\nSources: https://github.com/okiscape/konawalls")
	}
}
