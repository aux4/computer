package main

import (
	"errors"
	"golang.org/x/sys/unix"
	"os"
)

func describeProcess(k unix.KinfoProc) processInfo {
	p := k.Proc
	return processInfo{PID: int(p.P_pid), Parent: int(k.Eproc.Ppid), Name: unix.ByteSliceToString(p.P_comm[:]),
		State: map[int8]string{1: "starting", 2: "running", 3: "sleeping", 4: "suspended", 5: "zombie"}[p.P_stat],
		owned: k.Eproc.Ucred.Uid == uint32(os.Geteuid()) && k.Eproc.Pcred.P_ruid == uint32(os.Getuid()), started: p.P_starttime.Nano()}
}
func processTable() (map[int]processInfo, error) {
	items, err := unix.SysctlKinfoProcSlice("kern.proc.all")
	if err != nil {
		return nil, err
	}
	table := map[int]processInfo{}
	for _, k := range items {
		p := describeProcess(k)
		if p.PID > 0 {
			table[p.PID] = p
		}
	}
	return table, nil
}
func lookupProcess(pid int) (processInfo, bool, error) {
	k, err := unix.SysctlKinfoProc("kern.proc.pid", pid)
	if errors.Is(err, unix.ESRCH) || errors.Is(err, unix.ENOENT) || errors.Is(err, unix.EIO) {
		return processInfo{}, false, nil
	}
	if err != nil {
		return processInfo{}, false, err
	}
	if k == nil || int(k.Proc.P_pid) != pid {
		return processInfo{}, false, nil
	}
	return describeProcess(*k), true, nil
}
