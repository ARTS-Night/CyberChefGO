package ops

import (
	"os/exec"
	"syscall"
)

// hideWindow keeps the console of the child from flashing over the GUI.
func hideWindow(cmd *exec.Cmd) { cmd.SysProcAttr = &syscall.SysProcAttr{HideWindow: true} }
