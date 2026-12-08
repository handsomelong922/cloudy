//go:build windows

package unblock

import (
	"os/exec"
	"syscall"
)

// CREATE_NO_WINDOW also hides packaged Node console applications.
const createNoWindow = 0x08000000

func configureHelperProcess(cmd *exec.Cmd) {
	cmd.SysProcAttr = &syscall.SysProcAttr{
		HideWindow:    true,
		CreationFlags: createNoWindow,
	}
}
