package main

import (
	"errors"
	"fmt"
	"os"
	"strconv"
	"strings"
	"syscall"
)

func lookupProcess(pid int) (processInfo, bool, error) {
	dir := "/proc/" + strconv.Itoa(pid)
	fi, err := os.Stat(dir)
	if errors.Is(err, os.ErrNotExist) {
		return processInfo{}, false, nil
	}
	if err != nil {
		return processInfo{}, false, err
	}
	b, err := os.ReadFile(dir + "/stat")
	if errors.Is(err, os.ErrNotExist) {
		return processInfo{}, false, nil
	}
	if err != nil {
		return processInfo{}, false, err
	}
	// comm may contain spaces and closing parentheses. Field 22 is the start tick.
	s := string(b)
	l, r := strings.IndexByte(s, '('), strings.LastIndexByte(s, ')')
	if l < 0 || r <= l {
		return processInfo{}, false, fmt.Errorf("invalid process stat for %d", pid)
	}
	f := strings.Fields(s[r+1:])
	if len(f) < 20 {
		return processInfo{}, false, fmt.Errorf("incomplete process stat for %d", pid)
	}
	parent, err := strconv.Atoi(f[1])
	if err != nil {
		return processInfo{}, false, err
	}
	// Linux PF_KTHREAD marks kernel threads even in a PID namespace.
	flags, err := strconv.ParseUint(f[6], 10, 64)
	if err != nil {
		return processInfo{}, false, err
	}
	start, err := strconv.ParseInt(f[19], 10, 64)
	if err != nil {
		return processInfo{}, false, err
	}
	state := map[string]string{"R": "running", "S": "sleeping", "D": "waiting", "T": "suspended", "t": "traced", "Z": "zombie", "I": "idle"}[f[0]]
	return processInfo{PID: pid, Parent: parent, Name: s[l+1 : r], State: state, owned: fi.Sys().(*syscall.Stat_t).Uid == uint32(os.Geteuid()) && flags&0x00200000 == 0, started: start}, true, nil
}
func processTable() (map[int]processInfo, error) {
	dirs, err := os.ReadDir("/proc")
	if err != nil {
		return nil, err
	}
	table := map[int]processInfo{}
	for _, dir := range dirs {
		pid, err := strconv.Atoi(dir.Name())
		if err != nil {
			continue
		}
		p, ok, err := lookupProcess(pid)
		if err != nil && !errors.Is(err, os.ErrPermission) {
			return nil, err
		}
		if ok {
			table[pid] = p
		}
	}
	return table, nil
}
