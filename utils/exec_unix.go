//go:build !windows

package utils

import (
	"io"
	"os"
	"os/exec"
)

// ShellCommand returns the interpreter used by execute-after on Unix.
func ShellCommand(command string) (string, []string) {
	return "bash", []string{"-c", command}
}

func runShell(command string, stdout, stderr io.Writer, env []string) error {
	name, args := ShellCommand(command)
	cmd := exec.Command(name, args...)
	cmd.Stdout = stdout
	cmd.Stderr = stderr
	cmd.Env = append(os.Environ(), env...)
	return cmd.Run()
}
