package main

import (
	"encoding/json"
	"fmt"
	"os"
	"os/exec"
	"runtime"
	"sort"
	"strconv"
	"strings"
	"time"
)

// Process operations run on the host in the shared binary, including when
// invoked through a platform profile. Never send a local PID to another OS.
type processInfo struct {
	PID      int    `json:"pid"`
	Parent   int    `json:"parentPid"`
	Name     string `json:"name"`
	State    string `json:"state,omitempty"`
	owned    bool
	started  int64
	snapshot int64 // Windows snapshot time, checked against creation time on the opened handle.
}

func cmdProcess(args []string) {
	if len(args) < 2 {
		fail(map[string]any{"error": "Expected process operation and provider"})
	}
	op, provider := args[0], resolveProvider(args[1])
	flags, err := parseFlags(args[2:])
	if err != nil {
		fail(map[string]any{"error": err.Error()})
	}
	cmd := "process " + op
	entry := map[string]any{"provider": provider, "command": cmd, "ts": nowTS(), "source": "core"}
	// Never log the command line or process arguments.
	if op == "start" {
		entry["args"] = map[string]string{"command": flags["command"]}
	} else {
		entry["args"] = map[string]string{"pid": flags["pid"]}
	}
	change := stateChanging[cmd]
	dry := os.Getenv("AUX4_COMPUTER_DRY_RUN") == "1" || os.Getenv("AUX4_COMPUTER_"+strings.ToUpper(provider)+"_DRY_RUN") == "1"
	out := map[string]any{}
	if provider != map[string]string{"darwin": "mac", "linux": "linux", "windows": "win"}[runtime.GOOS] {
		err = fmt.Errorf("process commands require the local provider for %s", runtime.GOOS)
	} else if reason := stopReason(); change && reason != "" {
		out["stopped"], entry["stopped"] = true, true
		err = fmt.Errorf("Stopped: %s. Run 'aux4 computer resume' to allow changes", reason)
	} else {
		err = runProcess(op, flags, dry, out)
	}
	if change && (!dry || err != nil) {
		entry["result"] = "ok"
		if err != nil {
			entry["result"] = "error"
			entry["error"] = err.Error()
		}
		if pid, ok := out["pid"]; ok {
			entry["pid"] = pid
		}
		appendActionLog(entry)
	}
	if err != nil {
		out["error"] = err.Error()
		out["command"] = cmd
		fail(out)
	}
	printJSON(out)
}

func runProcess(op string, flags map[string]string, dry bool, out map[string]any) error {
	switch op {
	case "start":
		command := flags["command"]
		if strings.TrimSpace(command) == "" {
			return fmt.Errorf("--command must be an executable name or path")
		}
		var argv []string
		if s := flags["args"]; s != "" {
			var values []any
			if json.Unmarshal([]byte(s), &values) != nil || values == nil {
				return fmt.Errorf("--args must be a JSON array of strings")
			}
			for _, v := range values {
				arg, ok := v.(string)
				if !ok {
					return fmt.Errorf("--args must be a JSON array of strings")
				}
				argv = append(argv, arg)
			}
		}
		if dry {
			out["dryRun"] = true
			out["command"] = command
			return nil
		}
		child := exec.Command(command, argv...)
		detachProcess(child)
		if err := child.Start(); err != nil {
			return err
		}
		out["pid"] = child.Process.Pid
		return child.Process.Release()
	case "list", "find":
		name := strings.ToLower(strings.TrimSpace(flags["name"]))
		if op == "find" && name == "" {
			return fmt.Errorf("--name is required")
		}
		table, err := processTable()
		if err != nil {
			return err
		}
		matches := []processInfo{}
		for _, p := range table {
			if strings.Contains(strings.ToLower(p.Name), name) {
				matches = append(matches, p)
			}
		}
		sort.Slice(matches, func(i, j int) bool { return matches[i].PID < matches[j].PID })
		out["processes"] = matches
		return nil
	case "info", "wait", "suspend", "resume", "terminate", "kill":
	default:
		return fmt.Errorf("unknown process operation %q", op)
	}
	n, err := strconv.ParseUint(flags["pid"], 10, 31)
	if err != nil || n == 0 {
		return fmt.Errorf("--pid must be a positive integer")
	}
	pid := int(n)
	if op == "wait" {
		timeout := 30 * time.Second
		if raw := flags["timeout"]; raw != "" {
			timeout, err = time.ParseDuration(raw)
			if err != nil || timeout <= 0 {
				return fmt.Errorf("invalid --timeout, use a duration such as 30s")
			}
		}
		return waitProcess(pid, timeout, out)
	}
	table, err := processTable()
	if err != nil {
		return err
	}
	p, ok := table[pid]
	if !ok {
		return fmt.Errorf("process %d not found", pid)
	}
	if op == "info" {
		out["process"] = p
		return nil
	}
	if err := checkTarget(table, p); err != nil {
		return err
	}
	out["pid"] = pid
	out["action"] = op
	if err := signalProcess(p, op, dry); err != nil {
		return err
	}
	if dry {
		out["dryRun"] = true
	}
	return nil
}

func checkTarget(table map[int]processInfo, p processInfo) error {
	if p.PID <= 1 || !p.owned || p.State == "zombie" {
		return fmt.Errorf("refusing to control protected or unavailable process %d", p.PID)
	}
	seen := map[int]bool{}
	for pid := os.Getpid(); pid > 0 && !seen[pid]; pid = table[pid].Parent {
		if pid == p.PID {
			return fmt.Errorf("refusing to control this command or its ancestors")
		}
		seen[pid] = true
	}
	switch strings.TrimSuffix(strings.ToLower(p.Name), ".exe") {
	case "system", "init", "systemd", "launchd", "kernel_task", "windowserver", "loginwindow", "finder", "dock", "explorer", "csrss", "lsass", "winlogon", "wininit", "smss", "services", "dwm", "aux4", "aux4-computer", "codex":
		return fmt.Errorf("refusing to control protected process %s", p.Name)
	}
	return nil
}

func waitProcess(pid int, timeout time.Duration, out map[string]any) error {
	deadline := time.Now().Add(timeout)
	var initial processInfo
	for {
		p, ok, err := lookupProcess(pid)
		if err != nil {
			return err
		}
		if !ok || p.State == "zombie" || (initial.PID != 0 && initial.started != p.started) {
			out["pid"], out["exited"] = pid, true
			return nil
		}
		initial = p
		left := time.Until(deadline)
		if left <= 0 {
			return fmt.Errorf("timed out waiting for process %d after %s", pid, timeout)
		}
		time.Sleep(min(left, 100*time.Millisecond))
	}
}
