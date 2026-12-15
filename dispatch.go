package main

import (
	"fmt"
	"os"
	"os/exec"
	"os/signal"
	"strings"
	"time"
)

// Use complete paths so read-only group members remain available while stopped.
var stateChanging = map[string]bool{
	"element focus": true, "element expand": true, "element collapse": true, "element invoke": true, "element scroll": true, "element hover": true,
	"clipboard clear": true, "clipboard write": true, "overlay highlight": true, "overlay rectangle": true, "overlay text": true, "overlay arrow": true, "overlay circle": true, "overlay draw": true,
	"mouse down": true, "mouse up": true, "mouse hover": true,
	"keyboard down": true, "keyboard up": true, "keyboard hold": true, "keyboard press": true,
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

	if command == "watch" || command == "screen watch" || command == "wait" && extraWait(flags) {
		if command == "screen watch" {
			flags["source"] = "screen"
		}
		if e := observe(provider, flags, command != "wait"); e != nil {
			fail(observation{"error": e.Error(), "command": command})
		}
		return 0
	}
	action := formattedAction(command)
	feedback := flags["feedback"]
	stable, err := duration(flags, "stable", 0)
	if err != nil || stable > 30*time.Second {
		fail(observation{"error": "use a positive --stable duration up to 30s"})
	}
	if action {
		switch feedback {
		case "", "none", "auto", "changes", "state", "screen":
		default:
			fail(observation{"error": "unknown --feedback mode"})
		}
		if stable > 0 && (feedback == "none" || feedback == "screen") {
			fail(observation{"error": "--stable requires state, changes or auto feedback"})
		}
		flagArgv = removeFlagPair(removeFlagPair(flagArgv, "feedback"), "stable")
	}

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
		if reason := stopReason(); reason != "" && !releasingHeld(command, flags) {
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

	verify := action && flags["expect-text"]+flags["expect-role"]+flags["expect-dialog"] != ""
	if action {
		flagArgv = removeFlagPair(flagArgv, "timeout")
	}
	if verify {
		for _, key := range []string{"expect-text", "expect-role", "expect-dialog", "timeout"} {
			flagArgv = removeFlagPair(flagArgv, key)
		}
		if feedback == "" {
			feedback = "changes"
		}
	}
	if sharedInput(command, flags) || extension(command, flags) {
		var render func([]byte) (string, error)
		if feedback != "" && feedback != "none" || stable > 0 {
			if feedback == "" {
				feedback = "state"
			}
			render = prepareFeedback(provider, flags, feedback, stable)
		}
		if verify {
			render = verification(provider, flags, render)
		}
		result, e := extendedAction(provider, command, flags)
		if !isStateChanging(command, flags) {
			if e != nil {
				fail(observation{"error": e.Error()})
			}
			if result != nil {
				printJSON(result)
			}
			return 0
		}
		entry := observation{"command": command, "provider": provider, "source": "core", "ts": nowTS(), "result": "ok"}
		if e != nil {
			entry["error"] = e.Error()
			entry["result"] = "error"
			appendActionLog(entry)
			fail(entry)
		}
		if result["dryRun"] != true {
			appendActionLog(entry)
		}
		if render != nil {
			out, _ := render(marshal(result))
			fmt.Println(out)
		} else {
			printJSON(result)
		}
		return 0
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
	if action && (feedback != "" || stable > 0 || format == "interactive" && !pointerOnly && !(command == "clipboard copy" && flags["text"] != "")) {
		if feedback == "" {
			feedback = "auto"
		}
		var render func([]byte) (string, error)
		if feedback != "none" {
			render = prepareFeedback(provider, flags, feedback, stable)
		}
		if verify {
			render = verification(provider, flags, render)
		}
		if render != nil {
			return execObservation(argv, render)
		}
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
