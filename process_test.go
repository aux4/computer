package main

import (
	"os"
	"os/exec"
	"runtime"
	"strconv"
	"strings"
	"testing"
	"time"
)

func TestProcessValidation(t *testing.T) {
	for _, args := range []string{"null", "[1]", "[null]", "{}", "--foo"} {
		if runProcess("start", map[string]string{"command": "demo", "args": args}, true, map[string]any{}) == nil {
			t.Errorf("accepted args %q", args)
		}
	}
	for _, pid := range []string{"", "0", "-1", "+1", "2147483648", "1.5"} {
		if runProcess("info", map[string]string{"pid": pid}, true, map[string]any{}) == nil {
			t.Errorf("accepted PID %q", pid)
		}
	}
	self := os.Getpid()
	parent := self + 1
	table := map[int]processInfo{self: {PID: self, Parent: parent, owned: true}, parent: {PID: parent, owned: true}}
	for _, target := range []processInfo{table[self], table[parent], {PID: 1, owned: true}, {PID: self + 2}, {PID: self + 2, owned: true, Name: "EXPLORER.EXE"}, {PID: self + 2, owned: true, State: "zombie"}} {
		if checkTarget(table, target) == nil {
			t.Errorf("accepted protected target %+v", target)
		}
	}
}

func TestProcessLifecycle(t *testing.T) {
	if os.Getenv("AUX4_TEST_CHILD") == "1" {
		time.Sleep(20 * time.Second)
		return
	}
	child := exec.Command(os.Args[0], "-test.run=^TestProcessLifecycle$")
	child.Env = append(os.Environ(), "AUX4_TEST_CHILD=1")
	if err := child.Start(); err != nil {
		t.Fatal(err)
	}
	defer func() { child.Process.Kill(); child.Wait() }()
	pid := child.Process.Pid
	flags := map[string]string{"pid": strconv.Itoa(pid)}
	run := func(op string) map[string]any {
		t.Helper()
		out := map[string]any{}
		if err := runProcess(op, flags, false, out); err != nil {
			t.Fatal(op, err)
		}
		return out
	}
	p := run("info")["process"].(processInfo)
	flags["name"] = strings.ToUpper(p.Name)
	found := false
	for _, m := range run("find")["processes"].([]processInfo) {
		if m.PID == pid {
			found = true
		}
	}
	if !found {
		t.Fatal("child missing from name search")
	}
	if err := waitProcess(pid, time.Millisecond, map[string]any{}); err == nil || !strings.Contains(err.Error(), "timed out") {
		t.Fatalf("wait: %v", err)
	}
	run("suspend")
	if runtime.GOOS != "windows" {
		until := time.Now().Add(2 * time.Second)
		for {
			current, ok, err := lookupProcess(pid)
			if err != nil || !ok {
				t.Fatalf("lookup: %v", err)
			}
			if current.State == "suspended" {
				break
			}
			if time.Now().After(until) {
				t.Fatal("child did not suspend")
			}
			time.Sleep(time.Millisecond * 10)
		}
	}
	run("resume")
	if runtime.GOOS == "windows" {
		run("kill")
	} else {
		run("terminate")
	}
	flags["timeout"] = "3s"
	if run("wait")["exited"] != true {
		t.Fatal("child still running")
	}
}
