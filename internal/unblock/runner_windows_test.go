//go:build windows

package unblock

import (
 "os/exec"
 "syscall"
 "testing"
)

func TestCompanionStartsWithoutConsoleWindow(t *testing.T) {
 cmd := exec.Command("cmd.exe", "/c", "echo", "ok")
 configureHelperProcess(cmd)
 if cmd.SysProcAttr == nil || !cmd.SysProcAttr.HideWindow || cmd.SysProcAttr.CreationFlags&syscall.CREATE_NO_WINDOW == 0 {
  t.Fatalf("helper must be started hidden, got %+v", cmd.SysProcAttr)
 }
}
