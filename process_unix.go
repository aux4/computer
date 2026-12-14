//go:build linux || darwin

package main

import (
	"fmt"
	"os/exec"
	"syscall"
)

func detachProcess(cmd *exec.Cmd) { cmd.SysProcAttr = &syscall.SysProcAttr{Setsid: true} }

func signalProcess(p processInfo, op string, dry bool) error {
	sig := map[string]syscall.Signal{"suspend": syscall.SIGSTOP, "resume": syscall.SIGCONT, "terminate": syscall.SIGTERM, "kill": syscall.SIGKILL}[op]
	current, ok, err := lookupProcess(p.PID)
	if err != nil {
		return err
	}
	if !ok || !current.owned || current.started != p.started || current.Name != p.Name {
		return fmt.Errorf("process %d changed before %s", p.PID, op)
	}
	if dry {
		return nil
	}
	return syscall.Kill(p.PID, sig)
}
