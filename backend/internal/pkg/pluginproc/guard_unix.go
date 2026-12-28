//go:build linux || freebsd

package pluginproc

import (
	"os"
	"os/exec"
	"syscall"
)

// Also stop a plugin if the server is killed before it can run deferred cleanup.
func protect(cmd *exec.Cmd) {
	if cmd.SysProcAttr == nil {
		cmd.SysProcAttr = &syscall.SysProcAttr{}
	}
	cmd.SysProcAttr.Pdeathsig = syscall.SIGKILL
}
func attach(*os.Process) (func(), error) { return nil, nil }
