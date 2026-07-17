package entrypoint

import "fmt"

func Help() {
	fmt.Println(`konawalls - -booru site wallpaper setup
Available commands:
    get - get new wallpapers
    version - display current version(commit & build time)

Sources: https://github.com/okiscape/konawalls`)
}
