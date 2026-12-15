package main

import (
	"encoding/json"
	"fmt"
	"image"
	"os"
	"path/filepath"
	"strings"
	"time"
)

type controlRequest struct {
	Action string
	Args   options
}

func controlArgs(f options) (controlRequest, error) {
	r := controlRequest{Action: f["action"], Args: options{}}
	if f["args"] != "" && json.Unmarshal([]byte(f["args"]), &r.Args) != nil {
		return r, fmt.Errorf("--args must be a JSON object with string values")
	}
	return r, r.validate()
}
func (r controlRequest) validate() error {
	allowed := map[string]string{
		"mouse click": "x y button", "mouse drag": "x y toX toY duration",
		"mouse move": "x y duration", "mouse hover": "x y duration",
		"keyboard hold": "key duration", "keyboard press": "key",
	}
	keys, ok := allowed[r.Action]
	if !ok {
		return fmt.Errorf("unsupported control action %q", r.Action)
	}
	for k := range r.Args {
		if k == "" || strings.ContainsAny(k, " \t\n") || !strings.Contains(" "+keys+" ", " "+k+" ") {
			return fmt.Errorf("unsupported input option %s", k)
		}
	}
	return nil
}

func controlInput(d inputDevice, t target, r controlRequest, cancel <-chan os.Signal) (observation, error) {
	if e := r.validate(); e != nil {
		return nil, e
	}
	if t.App != "" {
		view, e := rawState(t.Provider, t.App)
		if e != nil || !matchesView(view, options{"focus": "true"}) {
			return nil, fmt.Errorf("target app is not frontmost")
		}
		if strings.HasPrefix(r.Action, "mouse ") {
			var points []xy
			if r.Action == "mouse click" && r.Args["x"]+r.Args["y"] == "" {
				pos, err := d.position()
				if err != nil {
					return nil, err
				}
				points = []xy{pos}
			} else {
				points, e = getPath(r.Args, r.Action == "mouse drag")
				if e != nil {
					return nil, e
				}
			}
			if !insideWindow(view, points) {
				return nil, fmt.Errorf("pointer target must be inside one visible window of the scoped app")
			}
		}
	}
	select {
	case <-cancel:
		return nil, fmt.Errorf("interrupted")
	default:
	}
	if reason := stopReason(); reason != "" {
		return nil, fmt.Errorf("stopped: %s", reason)
	}
	if r.Action == "mouse click" {
		key, e := inputKey(r.Args, true)
		if e != nil {
			return nil, e
		}
		if r.Args["x"]+r.Args["y"] != "" {
			pts, e := getPath(r.Args, false)
			if e != nil {
				return nil, e
			}
			if e = travel(d, pts, false, 0, cancel); e != nil {
				return nil, e
			}
		}
		return observation{"action": r.Action}, hold(d, key, 40*time.Millisecond, "", cancel)
	}
	return inputWithDevice(t.Provider, r.Action, r.Args, d, cancel)
}
func emergencyStop() error {
	for _, file := range stopFiles() {
		if e := os.MkdirAll(filepath.Dir(file), 0700); e != nil {
			return e
		}
		if e := os.WriteFile(file, []byte("Emergency stop at "+nowTS()+"\n"), 0600); e != nil {
			return e
		}
	}
	return nil
}

// A scoped drag must stay inside one window, including both endpoints.
func insideWindow(view observation, points []xy) bool {
	windows, _ := view["windows"].([]any)
	for _, entry := range windows {
		w, _ := entry.(observation)
		if w["minimized"] == true || w["hidden"] == true {
			continue
		}
		bounds := rectOf(w)
		inside := len(points) > 0
		for _, p := range points {
			if !image.Pt(p.X, p.Y).In(bounds) {
				inside = false
				break
			}
		}
		if inside {
			return true
		}
	}
	return false
}
