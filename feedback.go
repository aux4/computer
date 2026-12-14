package main

import (
	"bytes"
	"encoding/json"
	"time"
)

func formattedAction(command string) bool {
	// Do not inspect another window when the user closes or hides a target.
	return (stateChanging[command] && command != "app quit" && command != "app hide" && command != "window close")
}

// Keep the provider receipt at the top level for callers that verify an edit
// or a click. A failed inspection cannot turn a successful write into a retry.
func withState(data []byte, app string, inspect func(string) ([]byte, bool)) (string, error) {
	var receipt map[string]json.RawMessage
	if json.Unmarshal(data, &receipt) != nil || receipt == nil || receipt["error"] != nil || receipt["state"] != nil || string(receipt["dryRun"]) == "true" {
		return string(bytes.TrimSuffix(data, []byte("\n"))), nil
	}
	if app == "" {
		_ = json.Unmarshal(receipt["app"], &app)
	}
	var state []byte
	var ok bool
	if app != "" {
		state, ok = inspect(app)
	}
	var view map[string]json.RawMessage
	if ok && json.Unmarshal(state, &view) == nil && view["error"] == nil && view["elements"] != nil && view["commands"] != nil {
		receipt["state"] = state
	} else {
		receipt["state"] = json.RawMessage("null")
		receipt["stateNote"] = json.RawMessage(`"Action returned successfully. No updated view is available. Inspect the target before acting again."`)
	}
	// Preserve exact numeric IDs and avoid escaping the templates' angle brackets.
	var buf bytes.Buffer
	enc := json.NewEncoder(&buf)
	enc.SetEscapeHTML(false)
	if err := enc.Encode(receipt); err != nil {
		return "", err
	}
	return string(bytes.TrimSuffix(buf.Bytes(), []byte("\n"))), nil
}

func inspectAfter(provider, app string) ([]byte, bool) {
	result, _, code := runAux4(8*time.Second, "computer", "state", "--provider="+provider, "--app="+app, "--format=interactive")
	return []byte(result), code == 0
}
