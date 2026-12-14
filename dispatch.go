package main

import (
	"fmt"
	"os"
	"os/exec"
	"os/signal"
	"strings"
)

// Use complete paths so read-only group members remain available while stopped.
var stateChanging = map[string]bool{
	"mouse click": true, "mouse move": true, "mouse drag": true, "mouse scroll": true,
	"keyboard type": true, "keyboard shortcut": true,
	"app open": true, "app focus": true, "app quit": true, "app hide": true, "app unhide": true,
	"element click": true, "element select": true, "element set": true, "menu click": true, "dialog click": true,
	"window move": true, "window resize": true, "window minimize": true, "window restore": true,
	"window close": true, "window fullscreen": true, "window raise": true,
	"clipboard copy": true, "clipboard paste": true,
	"process start": true, "process suspend": true, "process resume": true, "process terminate": true, "process kill": true,
}

func isStateChanging(command string, flags map[string]string) bool {
	if command == "screen capture" {
		switch strings.ToLower(strings.TrimSpace(flags["clipboard"])) {
		case "true", "1", "yes":
			return true
		}
	}
	return stateChanging[command]
}

// parseFlags reads the `--name value` pairs produced by params() (empty values are already dropped).
func parseFlags(argv []string) (map[string]string, error) {
	flags := map[string]string{}
	for i := 0; i < len(argv); i++ {
		a := argv[i]
		if !strings.HasPrefix(a, "--") || len(a) < 3 {
			return nil, fmt.Errorf("unexpected argument '%s'", a)
		}
		name := a[2:]
		if i+1 >= len(argv) {
			return nil, fmt.Errorf("flag --%s has no value", name)
		}
		flags[name] = argv[i+1]
		i++
	}
	return flags, nil
}

func logArgs(flags map[string]string) map[string]any {
	out := map[string]any{}
	for k, v := range flags {
		if k == "text" || k == "value" {
			out[k] = truncateForLog(v)
		} else {
			out[k] = v
		}
	}
	return out
}

// cmdDispatch: dispatch <command path, ':'-separated> <provider or ""> [--flag value ...]
func cmdDispatch(args []string) int {
	if len(args) < 2 {
		fail(map[string]any{"error": "Usage: aux4-computer dispatch <command> <provider> [--flag value ...]"})
	}
	path := strings.Split(args[0], ":")
	command := strings.Join(path, " ")
	flagArgv := args[2:]
	flags, err := parseFlags(flagArgv)
	if err != nil {
		fail(map[string]any{"error": fmt.Sprintf("Invalid arguments for '%s': %v", command, err)})
	}

	provider := resolveProvider(args[1])

	// info/notes are how the contract is discovered, so they only need the provider to be installed.
	needContract := command != "provider info" && command != "provider notes"
	requireProvider(provider, needContract)
	if command == "element click" && flags["label"] != "" && provider != "linux" {
		fail(map[string]any{"error": "Button labels require the Linux provider. Inspect state and use --element instead."})
	}

	action := formattedAction(command)
	format := flags["format"]
	if format == "" {
		format = "interactive"
	}
	if command == "state" || command == "screen ocr" || action {
		if format != "interactive" && format != "json" && !(command == "screen ocr" && format == "text") {
			fail(map[string]any{"error": "Unknown observation format for " + command})
		}
		flagArgv = removeFlagPair(flagArgv, "format")
		delete(flags, "format")
	}
	if isStateChanging(command, flags) {
		if reason := stopReason(); reason != "" {
			entry := map[string]any{
				"ts": nowTS(), "provider": provider, "command": command, "args": logArgs(flags),
				"result": "error", "error": "stopped: " + reason, "stopped": true, "source": "core",
			}
			if flags["app"] != "" {
				entry["app"] = flags["app"]
			}
			if flags["mode"] != "" {
				entry["mode"] = flags["mode"]
			}
			appendActionLog(entry)
			fail(map[string]any{
				"error":    fmt.Sprintf("Stopped: aux4 computer is not sending input or changing state (%s). Run 'aux4 computer resume' to allow it again.", reason),
				"stopped":  true,
				"command":  command,
				"provider": provider,
			})
		}
	}

	if command == "state" || command == "screen ocr" || action {
		// Native packages expose a raw JSON branch. Select it explicitly so
		// their public default can use the same formatter without recursion.
		if provider == "linux" || provider == "mac" || provider == "win" {
			raw := "json"
			if command == "state" && provider == "linux" && format == "interactive" {
				// Linux checks editability and actions on the live AT-SPI objects.
				raw = "interactive"
			}
			flagArgv = append(flagArgv, "--format", raw)
		}
	}

	argv := append([]string{"computer", provider}, path...)
	// --name=value keeps values that start with '-' (negative coordinates, "--text") from being read as flags.
	for i := 0; i+1 < len(flagArgv); i += 2 {
		argv = append(argv, flagArgv[i]+"="+flagArgv[i+1])
	}

	if command == "screen ocr" && format == "text" {
		return execObservation(argv, ocrJSONToText)
	}
	// Pointer-only actions have no target app to inspect. Keep their receipt
	// intact instead of attaching a warning about a missing app view.
	pointerOnly := command == "mouse move" || command == "mouse drag" ||
		(command == "mouse scroll" && flags["app"] == "" && flags["x"] == "" && flags["y"] == "" && flags["mode"] != "background")
	if format == "interactive" && action && !pointerOnly && isStateChanging(command, flags) && !(command == "clipboard copy" && flags["text"] != "") {
		return execObservation(argv, func(data []byte) (string, error) {
			return withState(data, flags["app"], func(app string) ([]byte, bool) { return inspectAfter(provider, app) })
		})
	}
	if format == "interactive" && (command == "screen ocr" || command == "state") {
		if command == "screen ocr" {
			return execObservation(argv, interactiveOCR)
		}
		if provider != "linux" {
			return execObservation(argv, interactiveState)
		}
	}
	return execPassthrough(argv)
}

// removeFlagPair drops a "--name value" pair from a flat argv slice (as produced by params()), leaving
// everything else in order.
func removeFlagPair(argv []string, name string) []string {
	target := "--" + name
	out := make([]string, 0, len(argv))
	for i := 0; i < len(argv); i++ {
		if argv[i] == target && i+1 < len(argv) {
			i++
			continue
		}
		out = append(out, argv[i])
	}
	return out
}

// execPassthrough runs aux4 with an explicit argv (no shell parses it, so no value can break out), wires
// stdin/stdout/stderr straight through and returns the child's exit code.
func execPassthrough(argv []string) int {
	cmd := exec.Command(aux4Binary(), argv...)
	cmd.Stdin = os.Stdin
	cmd.Stdout = os.Stdout
	cmd.Stderr = os.Stderr
	// Let the child handle Ctrl-C itself; we only wait for it.
	signal.Ignore(os.Interrupt)
	if err := cmd.Run(); err != nil {
		if exitErr, ok := err.(*exec.ExitError); ok {
			if code := exitErr.ExitCode(); code >= 0 {
				return code
			}
			return 1
		}
		fail(map[string]any{"error": fmt.Sprintf("Could not run aux4: %v", err)})
	}
	return 0
}
