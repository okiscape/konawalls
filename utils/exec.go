package utils

import "io"

// RunAfter executes the post-download command with KONAWALL_PATH in the environment.
func RunAfter(command string, stdout, stderr io.Writer, env []string) error {
	return runShell(command, stdout, stderr, env)
}
