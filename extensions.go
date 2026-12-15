package main

import (
	"encoding/json"
	"fmt"
	"os"
	"runtime"
	"strings"
	"time"
)

func dryInput(p string) bool {
	return os.Getenv("AUX4_COMPUTER_DRY_RUN") == "1" || os.Getenv("AUX4_COMPUTER_"+strings.ToUpper(p)+"_DRY_RUN") == "1"
}
func extension(cmd string, f options) bool {
	switch cmd {
	case "screen find", "screen inspect", "screen pixel", "screen diff", "screen stream", "inspect", "element inspect", "element hover", "element scroll", "clipboard clear", "clipboard write", "clipboard formats", "clipboard watch", "event watch":
		return true
	case "clipboard read":
		return f["output"] != ""
	}
	return strings.HasPrefix(cmd, "overlay ")
}
func elementInfo(p string, f options) (observation, error) {
	if f["element"] == "" {
		return nil, fmt.Errorf("--element is required")
	}
	state, e := rawState(p, f["app"])
	if e != nil {
		return nil, e
	}
	el := byRef(state)[f["element"]]
	if el == nil {
		return nil, fmt.Errorf("element unavailable, refresh state")
	}
	return el, nil
}
func extendedAction(p, cmd string, f options) (observation, error) {
	if sharedInput(cmd, f) {
		return performInput(p, cmd, f)
	}
	if dryInput(p) && stateChanging[cmd] {
		return observation{"dryRun": true, "action": cmd}, nil
	}
	switch {
	case cmd == "inspect" || strings.HasPrefix(cmd, "screen "):
		return visual(p, cmd, f)
	case strings.HasPrefix(cmd, "element "):
		el, e := elementInfo(p, f)
		if e != nil || cmd == "element inspect" {
			return el, e
		}
		r := rectOf(el)
		if r.Empty() {
			return nil, fmt.Errorf("element has no screen bounds")
		}
		if reason := stopReason(); reason != "" {
			return nil, fmt.Errorf("stopped: %s", reason)
		}
		x, y := fmt.Sprint(r.Min.X+r.Dx()/2), fmt.Sprint(r.Min.Y+r.Dy()/2)
		if cmd == "element hover" {
			return performInput(p, "mouse hover", options{"x": x, "y": y, "duration": f["duration"]})
		}
		args := []string{"mouse", "scroll", "--x=" + x, "--y=" + y, "--mode=foreground", "--format=json"}
		for _, k := range []string{"direction", "dx", "dy"} {
			if f[k] != "" {
				args = append(args, "--"+k+"="+f[k])
			}
		}
		return native(p, args...)
	}
	if p != map[string]string{"darwin": "mac", "linux": "linux", "windows": "win"}[runtime.GOOS] {
		return nil, fmt.Errorf("requires local provider")
	}
	if cmd == "event watch" {
		return nil, watchEvents(f)
	}
	if strings.HasPrefix(cmd, "overlay ") {
		return overlay(p, strings.TrimPrefix(cmd, "overlay "), f)
	}
	return clipboard(strings.TrimPrefix(cmd, "clipboard "), f)
}

func verification(p string, f options, render func([]byte) (string, error)) func([]byte) (string, error) {
	timeout, e := duration(f, "timeout", 5*time.Second)
	dialog := f["expect-dialog"]
	if e != nil || dialog != "" && (dialog != "true" && dialog != "false" || f["expect-text"]+f["expect-role"] != "") {
		fail(observation{"error": "use a positive timeout and either --expect-dialog true|false or text/role"})
	}
	start := time.Now()
	return func(data []byte) (string, error) {
		var r observation
		if json.Unmarshal(data, &r) != nil || r == nil {
			fail(observation{"error": "invalid action receipt", "executed": true, "verified": false})
		}
		if r["dryRun"] == true || dryInput(p) {
			r["executed"] = false
			r["verified"] = false
			return string(marshal(r)), nil
		}
		verified := false
		if dialog != "" {
			deadline := time.Now().Add(timeout)
			for time.Until(deadline) > 0 {
				v, e := (target{Provider: p, App: f["app"]}).read(time.Until(deadline))
				if _, present := v["dialog"]; e == nil && present && matchesView(v, options{"dialog": dialog}) {
					verified = true
					break
				}
				time.Sleep(min(100*time.Millisecond, time.Until(deadline)))
			}
		} else {
			args := []string{"computer", p, "wait", fmt.Sprintf("--timeout=%.6fs", timeout.Seconds())}
			for _, k := range []string{"text", "role"} {
				if f["expect-"+k] != "" {
					args = append(args, "--"+k+"="+f["expect-"+k])
				}
			}
			if f["app"] != "" {
				args = append(args, "--app="+f["app"])
			}
			out, _, code := runAux4(timeout+time.Second, args...)
			var wait observation
			verified = code == 0 && json.Unmarshal([]byte(out), &wait) == nil && wait != nil && wait["found"] != false && wait["matched"] != false && wait["error"] == nil
		}
		if render != nil {
			if s, e := render(data); e == nil {
				_ = json.Unmarshal([]byte(s), &r)
			}
		}
		if _, ok := r["changed"]; !ok {
			r["changed"] = nil
		}
		r["executed"] = true
		r["verified"] = verified
		r["elapsed"] = time.Since(start).Seconds()
		if !verified {
			r["error"] = "Action executed but expectation was not verified. Inspect before retrying."
			fail(r)
		}
		return string(marshal(r)), nil
	}
}
