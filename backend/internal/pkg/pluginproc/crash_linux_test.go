package pluginproc

import (
	"bufio"
	"fmt"
	"os"
	"os/exec"
	"strconv"
	"testing"
	"time"

	"golang.org/x/sys/unix"
)

// Simulate a hard-killed host, with no opportunity to run Pool.Close.
func TestParentDeath(t *testing.T) {
	if os.Getenv("XH_POOL_PARENT") == "yes" {
		var p Pool
		child, _, err := p.Open(helper())
		if err != nil {
			t.Fatal(err)
		}
		fmt.Println(child.process.Pid)
		time.Sleep(30 * time.Second)
		return
	}
	// Reap the grandchild here, including in containers whose PID 1 does not wait.
	if err := unix.Prctl(unix.PR_SET_CHILD_SUBREAPER, 1, 0, 0, 0); err != nil {
		t.Skip(err)
	}
	defer unix.Prctl(unix.PR_SET_CHILD_SUBREAPER, 0, 0, 0, 0)
	parent := exec.Command(os.Args[0], "-test.run=^TestParentDeath$")
	parent.Env = append(os.Environ(), "XH_POOL_PARENT=yes")
	pipe, e := parent.StdoutPipe()
	if e != nil {
		t.Fatal(e)
	}
	if e = parent.Start(); e != nil {
		t.Fatal(e)
	}
	defer func() {
		if parent.ProcessState == nil {
			_ = parent.Process.Kill()
			_ = parent.Wait()
		}
	}()
	line := bufio.NewScanner(pipe)
	if !line.Scan() {
		t.Fatal("parent failed to start plugin")
	}
	pid, e := strconv.Atoi(line.Text())
	if e != nil {
		t.Fatal(e)
	}
	if e = parent.Process.Kill(); e != nil {
		t.Fatal(e)
	}
	_ = parent.Wait()
	deadline := time.Now().Add(4 * time.Second)
	for {
		var status unix.WaitStatus
		reaped, err := unix.Wait4(pid, &status, unix.WNOHANG, nil)
		if err == unix.EINTR {
			continue
		}
		if err != nil {
			t.Fatal(err)
		}
		if reaped == pid {
			return
		}
		if time.Now().After(deadline) {
			_ = unix.Kill(pid, unix.SIGKILL)
			_, _ = unix.Wait4(pid, &status, 0, nil)
			t.Fatal("child survived parent")
		}
		time.Sleep(10 * time.Millisecond)
	}
}
