package entrypoint

import (
	"fmt"
	"okiscape/konawalls/utils"
)

func Version() {
	fmt.Printf("Version: %s\n", utils.Version)
	fmt.Printf("Build: %s\n", utils.BuildTime)
	fmt.Printf("Commit: \"%s\" (%s)\n", utils.GitCommitMessage, utils.GitCommit)
}
