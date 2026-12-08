//go:build !windows

package unblock

import "os/exec"

func configureHelperProcess(_ *exec.Cmd) {}
