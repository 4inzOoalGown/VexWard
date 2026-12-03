//go:build !windows

package service

import "os/exec"

// hideConsole: only Windows opens a console window for the CLI.
func hideConsole(cmd *exec.Cmd) {}
