package main

import (
	"bytes"
	"encoding/json"
	"os"
	"strings"
	"time"
)

func formattedAction(command string) bool {
	// Do not inspect another window when the user closes or hides a target.
	return (stateChanging[command] && command != "app quit" && command != "app hide" && command != "window close")
}

// Capture the baseline before dispatch. The returned formatter is invoked
// exactly once, only after the provider has accepted the action.
func prepareFeedback(provider string, f options, mode string, stable time.Duration) func([]byte) (string, error) {
	return renderFeedback(provider, f, mode, stable, func(t target, d time.Duration) (observation, error) { return t.read(d) })
}
func renderFeedback(provider string, f options, mode string, stable time.Duration, read func(target, time.Duration) (observation, error)) func([]byte) (string, error) {
	app := f["app"]
	t := target{Provider: provider, App: app}
	var before observation
	dry := os.Getenv("AUX4_COMPUTER_DRY_RUN") == "1" || os.Getenv("AUX4_COMPUTER_"+strings.ToUpper(provider)+"_DRY_RUN") == "1"
	if !dry && (mode == "changes" || mode == "auto" && (app != "" || f["feedback"] == "auto")) {
		before, _ = read(t, 2*time.Second)
	}
	return func(data []byte) (string, error) {
		var r map[string]json.RawMessage
		if json.Unmarshal(data, &r) != nil || r == nil || r["error"] != nil || string(r["dryRun"]) == "true" || dry {
			return string(bytes.TrimSpace(data)), nil
		}
		put := func(k string, v any) { r[k] = marshal(v) }
		if t.App == "" {
			_ = json.Unmarshal(r["app"], &t.App)
		}
		if mode == "screen" {
			args := []string{"computer", provider, "screen", "capture"}
			if t.App != "" {
				args = append(args, "--app="+t.App)
			}
			out, _, code := runAux4(8*time.Second, args...)
			if code == 0 && json.Valid([]byte(out)) {
				r["screen"] = json.RawMessage(out)
			} else {
				put("stateNote", "Action succeeded. Screenshot unavailable.")
			}
		} else {
			var after observation
			var err error
			if t.App != "" || mode != "auto" || f["feedback"] == "auto" || stable > 0 {
				after, err = read(t, 8*time.Second)
			}
			if after == nil || err != nil {
				put("state", nil)
				put("stateNote", "Action succeeded. No updated view is available. Inspect before acting again.")
			} else {
				if stable > 0 {
					var tracker changeTracker
					tracker.update(after, time.Now())
					deadline := time.Now().Add(stable + 3*time.Second)
					settled := false
					for time.Until(deadline) > 0 {
						time.Sleep(min(100*time.Millisecond, stable))
						if time.Until(deadline) <= 0 {
							break
						}
						next, e := read(t, time.Until(deadline))
						if e != nil {
							break
						}
						after = next
						tracker.update(after, time.Now())
						if time.Since(tracker.since) >= stable {
							settled = true
							break
						}
					}
					put("stable", settled)
				}
				if mode != "changes" {
					put("state", after)
				}
				if before != nil {
					delta := differences(before, after)
					put("changes", delta)
					put("changed", len(delta) > 0)
				} else if mode == "changes" {
					put("changed", nil)
					put("stateNote", "Baseline unavailable. Inspect state before acting again.")
				}
			}
		}
		return string(marshal(r)), nil
	}
}
