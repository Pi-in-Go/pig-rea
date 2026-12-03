//go:build unix

package readashboard

import (
	"os/exec"
	"syscall"
)

// configureProcessGroup puts cmd in its own process group and configures Cancel
// to kill the entire group so grandchild probes are not orphaned on timeout or cap.
func configureProcessGroup(cmd *exec.Cmd) {
	cmd.SysProcAttr = &syscall.SysProcAttr{Setpgid: true}
	cmd.Cancel = func() error {
		if cmd.Process == nil {
			return nil
		}
		err := syscall.Kill(-cmd.Process.Pid, syscall.SIGKILL)
		if err == syscall.ESRCH {
			return nil
		}
		return err
	}
}
