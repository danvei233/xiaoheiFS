//go:build !linux && !freebsd && !windows

package pluginproc

import (
	"os"
	"os/exec"
)

func protect(*exec.Cmd)                  {}
func attach(*os.Process) (func(), error) { return nil, nil }
