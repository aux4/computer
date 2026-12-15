package main

import (
	"crypto/sha256"
	"encoding/json"
	"fmt"
	"image"
	"os"
	"path/filepath"
	"reflect"
	"sort"
	"strconv"
	"strings"
	"time"
)

type options = map[string]string

type target struct {
	Provider string `json:"provider"`
	App      string `json:"app,omitempty"`
	Region   string `json:"region,omitempty"`
	Screen   bool   `json:"screen"`
}

func observationTarget(provider string, f options) (target, error) {
	t := target{provider, f["app"], f["region"], f["region"] != "" || f["source"] == "screen"}
	if t.Region != "" {
		parts := strings.Split(t.Region, ",")
		if len(parts) != 4 {
			return t, fmt.Errorf("expected --region x,y,width,height")
		}
		for i, item := range parts {
			n, e := strconv.Atoi(strings.TrimSpace(item))
			if e != nil || n < 0 || i >= 2 && n == 0 {
				return t, fmt.Errorf("invalid screen region")
			}
		}
	}
	if t.Region != "" && t.App != "" {
		return t, fmt.Errorf("use a fixed --region x,y,width,height without --app")
	}
	if f["source"] != "" && f["source"] != "auto" && f["source"] != "ax" && f["source"] != "screen" {
		return t, fmt.Errorf("use --source ax or screen for change detection")
	}
	if f["source"] == "ax" && t.Screen {
		return t, fmt.Errorf("--region requires screen observation")
	}
	return t, nil
}

// Providers expose the compact, password-redacted accessibility view through
// the core. Pixel checks use a private temporary PNG, never an action log.
func (t target) read(budget time.Duration) (observation, error) {
	return t.readFrame(budget, nil)
}
func (t target) readFrame(budget time.Duration, previous **image.NRGBA) (observation, error) {
	// The caller has already checked the provider contract. Do not probe it
	// again for each sample in a long running watch.
	args := []string{"computer", t.Provider, "state"}
	switch t.Provider {
	case "linux":
		args = append(args, "--format=interactive")
	case "mac", "win":
		args = append(args, "--format=json")
	}
	var path string
	if t.Screen {
		dir, e := os.MkdirTemp("", "aux4-observe-")
		if e != nil {
			return nil, e
		}
		defer os.RemoveAll(dir)
		path = filepath.Join(dir, "frame.png")
		args = []string{"computer", t.Provider, "screen", "capture", "--output=" + path}
		if t.Region != "" {
			args = append(args, "--region="+t.Region)
		}
	}
	if t.App != "" {
		args = append(args, "--app="+t.App)
	}
	s, msg, code := runAux4(budget, args...)
	if code != 0 {
		return nil, fmt.Errorf("observation failed: %s", firstNonEmpty(msg, s))
	}
	if !t.Screen && t.Provider != "linux" {
		compact, err := interactiveState([]byte(s))
		if err != nil {
			return nil, err
		}
		s = compact
	}
	var view observation
	if json.Unmarshal([]byte(s), &view) != nil || view == nil {
		return nil, fmt.Errorf("invalid observation")
	}
	if t.Screen {
		data, e := os.ReadFile(path)
		if e != nil {
			return nil, e
		}
		result := observation{"screen": fmt.Sprintf("%x", sha256.Sum256(data)), "width": view["width"], "height": view["height"]}
		if previous != nil {
			if m, e := frameImage(data); e == nil {
				if *previous != nil {
					result["diff"] = changedPixels(*previous, m)
				}
				*previous = m
			}
		}
		return result, nil
	}
	if _, ok := view["elements"].([]any); !ok {
		return nil, fmt.Errorf("missing accessibility elements")
	}
	return view, nil
}

func byRef(view observation) map[string]observation {
	result := map[string]observation{}
	entries, _ := view["elements"].([]any)
	for _, entry := range entries {
		el, _ := entry.(observation)
		ref, _ := el["ref"].(string)
		if ref != "" {
			result[ref] = el
		}
	}
	return result
}

func differences(a, b observation) []observation {
	out := []observation{}
	for _, key := range []string{"app", "windows", "dialog", "focused", "screen", "truncated"} {
		if reflect.DeepEqual(a[key], b[key]) {
			continue
		}
		kind := key + ".changed"
		if key == "dialog" {
			if a[key] == nil {
				kind = "dialog.opened"
			} else if b[key] == nil {
				kind = "dialog.closed"
			}
		}
		out = append(out, observation{"event": kind, "before": a[key], "after": b[key]})
	}
	old, next := byRef(a), byRef(b)
	keys := make([]string, 0, len(next)+len(old))
	for k := range old {
		keys = append(keys, k)
	}
	for k := range next {
		if old[k] == nil {
			keys = append(keys, k)
		}
	}
	sort.Strings(keys)
	for _, k := range keys {
		x, y := old[k], next[k]
		if reflect.DeepEqual(x, y) {
			continue
		}
		kind := "element.changed"
		if x == nil {
			kind = "element.added"
		} else if y == nil {
			kind = "element.removed"
		}
		out = append(out, observation{"event": kind, "ref": k, "before": x, "after": y})
	}
	if len(out) == 0 && !reflect.DeepEqual(a, b) {
		out = append(out, observation{"event": "state.changed"})
	}
	return out
}

func duration(f options, name string, fallback time.Duration) (time.Duration, error) {
	if f[name] == "" {
		return fallback, nil
	}
	d, e := time.ParseDuration(f[name])
	if e != nil || d <= 0 {
		return 0, fmt.Errorf("invalid --%s, use a positive duration such as 500ms", name)
	}
	return d, nil
}

func extraWait(f options) bool {
	for _, k := range []string{"stable", "change", "region", "session", "focus", "dialog", "element", "enabled", "value"} {
		if f[k] != "" {
			return true
		}
	}
	return f["source"] == "screen"
}

func matchesView(v observation, f options) bool {
	if f["dialog"] != "" && (v["dialog"] != nil) != (f["dialog"] == "true") {
		return false
	}
	if f["focus"] != "" {
		app, _ := v["app"].(observation)
		focused, ok := app["frontmost"].(bool)
		if !ok {
			focused, ok = app["active"].(bool)
		}
		if !ok || focused != (f["focus"] == "true") {
			return false
		}
	}
	if ref := f["element"]; ref != "" {
		el := byRef(v)[ref]
		if el == nil {
			return false
		}
		if f["enabled"] != "" && (el["enabled"] != false && el["disabled"] != true) != (f["enabled"] == "true") {
			return false
		}
		if f["value"] != "" && (el["value"] == nil || fmt.Sprint(el["value"]) != f["value"]) {
			return false
		}
	}
	return true
}

func observe(provider string, f options, watch bool) error {
	t, err := observationTarget(provider, f)
	if err != nil {
		return err
	}
	if f["session"] != "" {
		if f["app"] != "" || f["region"] != "" || f["source"] != "" && f["source"] != "auto" {
			return fmt.Errorf("--session already defines the observation target")
		}
		info, e := sessionCall(f["session"], "info")
		if e != nil {
			return e
		}
		t = info.Target
		if t.Provider != provider {
			return fmt.Errorf("session provider mismatch")
		}
	}
	if !watch {
		if f["change"] == "false" {
			return fmt.Errorf("use --change true to require a change or --stable for a quiet view")
		}
		if f["role"] != "" || f["text"] != "" || f["gone"] != "" && f["gone"] != "false" {
			return fmt.Errorf("use a separate wait for --text, --role or --gone")
		}
		for _, key := range []string{"change", "focus", "dialog", "enabled"} {
			if f[key] != "" && f[key] != "true" && f[key] != "false" {
				return fmt.Errorf("--%s requires true or false", key)
			}
		}
		if f["enabled"]+f["value"] != "" && f["element"] == "" {
			return fmt.Errorf("--enabled and --value require --element")
		}
		if f["focus"] != "" && t.App == "" {
			return fmt.Errorf("--focus requires --app")
		}
		if t.Screen && f["focus"]+f["dialog"]+f["element"] != "" {
			return fmt.Errorf("control conditions require accessibility")
		}
	}
	stable, err := duration(f, "stable", 0)
	if err != nil {
		return err
	}
	interval, err := duration(f, "interval", 250*time.Millisecond)
	if err != nil {
		return err
	}
	timeout, err := duration(f, "timeout", 10*time.Second)
	if err != nil {
		return err
	}
	if watch && f["timeout"] == "" {
		timeout = 0
	}
	limit := 0
	if f["limit"] != "" {
		limit, err = strconv.Atoi(f["limit"])
		if err != nil || limit < 1 {
			return fmt.Errorf("--limit must be positive")
		}
	}
	needChange := f["change"] == "true" || stable == 0 && f["focus"]+f["dialog"]+f["element"] == ""
	start := time.Now()
	var baseline observation
	var tracker changeTracker
	var seq int64
	var previous *image.NRGBA
	for {
		budget := 8 * time.Second
		if timeout > 0 {
			budget = min(budget, timeout-time.Since(start))
			if budget <= 0 {
				if watch {
					return nil
				}
				return fmt.Errorf("timed out waiting for observation after %s", timeout)
			}
		}
		var current observation
		if f["session"] == "" {
			current, err = t.readFrame(budget, &previous)
		} else {
			var reply sessionReply
			reply, err = sessionCall(f["session"], "snapshot")
			if err == nil && reply.Sequence > seq {
				current = reply.View
				seq = reply.Sequence
			}
		}
		if timeout > 0 && time.Since(start) >= timeout {
			if watch {
				return nil
			}
			return fmt.Errorf("timed out waiting for observation after %s", timeout)
		}
		if err != nil {
			return err
		}
		if current != nil {
			now := time.Now()
			pixelDiff := current["diff"]
			delete(current, "diff")
			delta := tracker.update(current, now)
			if watch {
				for _, event := range delta {
					event["ts"] = nowTS()
					if event["event"] == "screen.changed" && pixelDiff != nil {
						event["diff"] = pixelDiff
					}
					if err := json.NewEncoder(os.Stdout).Encode(event); err != nil {
						return err
					}
					if limit > 0 {
						limit--
						if limit == 0 {
							return nil
						}
					}
				}
			} else if (!needChange || tracker.changed) && now.Sub(tracker.since) >= stable && matchesView(current, f) {
				result := observation{"changed": tracker.changed, "waited": time.Since(start).Seconds(), "state": current, "changes": delta}
				if stable > 0 {
					result["stable"] = true
					result["changes"] = differences(baseline, current)
				}
				printJSON(result)
				return nil
			}
			if baseline == nil {
				baseline = current
			}
		}
		delay := interval
		if timeout > 0 {
			delay = min(delay, timeout-time.Since(start))
		}
		time.Sleep(delay)
	}
}

type changeTracker struct {
	last    observation
	since   time.Time
	changed bool
}

func (c *changeTracker) update(view observation, now time.Time) []observation {
	delta := []observation{}
	if c.last == nil {
		c.since = now
	} else {
		delta = differences(c.last, view)
		if len(delta) > 0 {
			c.changed = true
			c.since = now
		}
	}
	c.last = view
	return delta
}
