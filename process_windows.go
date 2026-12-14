package main

import (
	"errors"
	"fmt"
	"os/exec"
	"syscall"
	"time"
	"unsafe"

	"golang.org/x/sys/windows"
)

func detachProcess(cmd *exec.Cmd) {
	cmd.SysProcAttr = &syscall.SysProcAttr{CreationFlags: windows.CREATE_NEW_PROCESS_GROUP | windows.CREATE_NO_WINDOW}
}

func processTable() (map[int]processInfo, error) {
	snapshot := time.Now().UnixNano()
	h, err := windows.CreateToolhelp32Snapshot(windows.TH32CS_SNAPPROCESS, 0)
	if err != nil {
		return nil, err
	}
	defer windows.CloseHandle(h)
	table := map[int]processInfo{}
	var entry windows.ProcessEntry32
	entry.Size = uint32(unsafe.Sizeof(entry))
	for err = windows.Process32First(h, &entry); err == nil; err = windows.Process32Next(h, &entry) {
		if entry.ProcessID == 0 {
			continue
		}
		p := processInfo{PID: int(entry.ProcessID), Parent: int(entry.ParentProcessID), Name: windows.UTF16ToString(entry.ExeFile[:])}
		// Ownership and creation are checked on the opened handle before mutation.
		p.owned = p.PID > 4
		p.snapshot = snapshot
		table[p.PID] = p
	}
	if !errors.Is(err, windows.ERROR_NO_MORE_FILES) {
		return nil, err
	}
	return table, nil
}

func lookupProcess(pid int) (processInfo, bool, error) {
	h, err := windows.OpenProcess(windows.PROCESS_QUERY_LIMITED_INFORMATION|windows.SYNCHRONIZE, false, uint32(pid))
	if errors.Is(err, windows.ERROR_INVALID_PARAMETER) {
		return processInfo{}, false, nil
	}
	if err != nil {
		return processInfo{}, false, err
	}
	defer windows.CloseHandle(h)
	status, err := windows.WaitForSingleObject(h, 0)
	if err != nil || status == windows.WAIT_OBJECT_0 {
		return processInfo{}, false, err
	}
	var created, exited, kernel, user windows.Filetime
	if err := windows.GetProcessTimes(h, &created, &exited, &kernel, &user); err != nil {
		return processInfo{}, false, err
	}
	return processInfo{PID: pid, started: created.Nanoseconds()}, true, nil
}

func signalProcess(p processInfo, op string, dry bool) error {
	access := uint32(windows.PROCESS_QUERY_LIMITED_INFORMATION)
	switch op {
	case "kill":
		access |= windows.PROCESS_TERMINATE
	case "suspend", "resume":
		access |= windows.PROCESS_SUSPEND_RESUME
	}
	h, err := windows.OpenProcess(access, false, uint32(p.PID))
	if err != nil {
		return err
	}
	defer windows.CloseHandle(h)
	// The PID must still belong to the process in the toolhelp snapshot.
	var created, exited, kernel, user windows.Filetime
	if err := windows.GetProcessTimes(h, &created, &exited, &kernel, &user); err != nil {
		return err
	}
	if created.Nanoseconds() > p.snapshot {
		return fmt.Errorf("process %d changed before %s", p.PID, op)
	}
	var token windows.Token
	if err := windows.OpenProcessToken(h, windows.TOKEN_QUERY, &token); err != nil {
		return err
	}
	defer token.Close()
	owner, err := token.GetTokenUser()
	if err != nil {
		return err
	}
	me, err := windows.GetCurrentProcessToken().GetTokenUser()
	if err != nil {
		return err
	}
	if !owner.User.Sid.Equals(me.User.Sid) {
		return fmt.Errorf("process belongs to another user")
	}
	var critical int32
	ok, _, e := windows.NewLazySystemDLL("kernel32.dll").NewProc("IsProcessCritical").Call(uintptr(h), uintptr(unsafe.Pointer(&critical)))
	if ok == 0 {
		return e
	}
	if critical != 0 {
		return fmt.Errorf("cannot change a critical system process")
	}
	if dry {
		return nil
	}
	switch op {
	case "kill":
		return windows.TerminateProcess(h, 1)
	case "terminate":
		// WM_CLOSE requests normal shutdown. Never escalate a graceful request.
		post := windows.NewLazySystemDLL("user32.dll").NewProc("PostMessageW")
		sent := false
		cb := windows.NewCallback(func(hwnd windows.HWND, _ uintptr) uintptr {
			var pid uint32
			windows.GetWindowThreadProcessId(hwnd, &pid)
			if pid == uint32(p.PID) {
				ok, _, _ := post.Call(uintptr(hwnd), 0x0010, 0, 0)
				sent = sent || ok != 0
			}
			return 1
		})
		if err := windows.EnumWindows(cb, nil); err != nil {
			return err
		}
		if !sent {
			return fmt.Errorf("no window accepted a close request for PID %d", p.PID)
		}
		return nil
	case "suspend", "resume":
		fn := map[string]string{"suspend": "NtSuspendProcess", "resume": "NtResumeProcess"}[op]
		proc := windows.NewLazySystemDLL("ntdll.dll").NewProc(fn)
		if err := proc.Find(); err != nil {
			return err
		}
		status, _, _ := proc.Call(uintptr(h))
		if status != 0 {
			return fmt.Errorf("%s failed with status %#x", fn, status)
		}
		return nil
	}
	return fmt.Errorf("unknown process action %q", op)
}
