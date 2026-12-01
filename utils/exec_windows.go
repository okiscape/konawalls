//go:build windows

package utils

import (
	"io"
	"os"
	"os/exec"
	"strings"
	"syscall"
)

// ShellCommand returns the interpreter used by execute-after on Windows.
func ShellCommand(command string) (string, []string) {
	comspec := os.Getenv("ComSpec")
	if comspec == "" {
		comspec = "cmd.exe"
	}
	return comspec, []string{"/C", command}
}

func runShell(command string, stdout, stderr io.Writer, env []string) error {
	name, args := ShellCommand(command)
	cmd := exec.Command(name, args...)
	// Let cmd.exe receive the command line as written, including inner quotes.
	cmd.SysProcAttr = &syscall.SysProcAttr{CmdLine: strings.Join(args, " ")}
	cmd.Stdout = stdout
	cmd.Stderr = stderr
	cmd.Env = append(os.Environ(), env...)
	return cmd.Run()
}
