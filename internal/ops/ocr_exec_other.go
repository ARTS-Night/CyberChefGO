//go:build !windows && !js

package ops

import "os/exec"

func hideWindow(*exec.Cmd) {}
