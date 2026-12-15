package main

import (
	"encoding/json"
	"fmt"
	"os"
	"os/exec"
	"os/signal"
	"path/filepath"
	"runtime"
	"strconv"
	"strings"
	"syscall"
	"time"
)

type xy struct {
	X int `json:"x"`
	Y int `json:"y"`
}
type inputDevice interface {
	edge(string, bool) error
	position() (xy, error)
	move(xy, bool) error
	close()
}

func inputKey(f options, mouse bool) (string, error) {
	if mouse {
		switch f["button"] {
		case "", "left":
			return "mouse-left", nil
		case "right", "middle":
			return "mouse-" + f["button"], nil
		}
		return "", fmt.Errorf("use --button left, middle or right")
	}
	k := strings.ToLower(f["key"])
	switch k {
	case "control":
		k = "ctrl"
	case "return":
		k = "enter"
	case "option":
		k = "alt"
	case "cmd", "command", "win", "meta":
		k = "super"
	case "esc":
		k = "escape"
	}
	if _, ok := keyCodes[k]; !ok {
		return "", fmt.Errorf("unknown key %q", k)
	}
	return k, nil
}

// The same key names are accepted on every host. Columns are macOS virtual
// key code, X11 keysym and Windows virtual key code.
var keyCodes = map[string][3]uint16{
	"shift": {56, 0xffe1, 0x10}, "ctrl": {59, 0xffe3, 0x11}, "alt": {58, 0xffe9, 0x12}, "super": {55, 0xffeb, 0x5b},
	"space": {49, 32, 32}, "enter": {36, 0xff0d, 13}, "escape": {53, 0xff1b, 27}, "tab": {48, 0xff09, 9},
	"backspace": {51, 0xff08, 8}, "delete": {117, 0xffff, 46}, "home": {115, 0xff50, 36}, "end": {119, 0xff57, 35},
	"left": {123, 0xff51, 37}, "up": {126, 0xff52, 38}, "right": {124, 0xff53, 39}, "down": {125, 0xff54, 40},
	"pageup": {116, 0xff55, 33}, "pagedown": {121, 0xff56, 34},
}

func init() {
	for i, c := range "abcdefghijklmnopqrstuvwxyz0123456789" {
		mac := []uint16{0, 11, 8, 2, 14, 3, 5, 4, 34, 38, 40, 37, 46, 45, 31, 35, 12, 15, 1, 17, 32, 9, 13, 7, 16, 6, 29, 18, 19, 20, 21, 23, 22, 26, 28, 25}
		keyCodes[string(c)] = [3]uint16{mac[i], uint16(c), uint16(strings.ToUpper(string(c))[0])}
	}
	for i, code := range []uint16{122, 120, 99, 118, 96, 97, 98, 100, 101, 109, 103, 111} {
		keyCodes[fmt.Sprintf("f%d", i+1)] = [3]uint16{code, 0xffbe + uint16(i), 112 + uint16(i)}
	}
}

func getPath(f options, drag bool) ([]xy, error) {
	var points []xy
	if f["path"] != "" {
		if !drag || f["x"]+f["y"]+f["toX"]+f["toY"] != "" {
			return nil, fmt.Errorf("use --path alone for a drag")
		}
		data, err := os.ReadFile(f["path"])
		if err != nil {
			return nil, err
		}
		var raw []struct{ X, Y *int }
		if json.Unmarshal(data, &raw) != nil || len(raw) < 2 || len(raw) > 4096 {
			return nil, fmt.Errorf("--path needs a JSON array of 2 to 4096 {x,y} points")
		}
		for _, p := range raw {
			if p.X == nil || p.Y == nil {
				return nil, fmt.Errorf("missing path coordinate")
			}
			points = append(points, xy{*p.X, *p.Y})
		}
	} else {
		pairs := [][2]string{{"x", "y"}}
		if drag {
			pairs = append(pairs, [2]string{"toX", "toY"})
		}
		for _, pair := range pairs {
			x, e := strconv.Atoi(f[pair[0]])
			y, err := strconv.Atoi(f[pair[1]])
			if e != nil || err != nil {
				return nil, fmt.Errorf("provide integer --%s and --%s", pair[0], pair[1])
			}
			points = append(points, xy{x, y})
		}
	}
	for _, p := range points {
		if p.X < -32768 || p.X > 32767 || p.Y < -32768 || p.Y > 32767 {
			return nil, fmt.Errorf("coordinate outside supported range")
		}
	}
	return points, nil
}

func travel(d inputDevice, points []xy, drag bool, total time.Duration, cancel <-chan os.Signal) (err error) {
	if cancel != nil {
		select {
		case <-cancel:
			return fmt.Errorf("interrupted")
		default:
		}
	}
	if stopReason() != "" {
		return fmt.Errorf("stopped")
	}
	if drag {
		if err = d.move(points[0], false); err != nil {
			return err
		}
		if err = d.edge("mouse-left", true); err != nil {
			return err
		}
		defer func() {
			if e := d.edge("mouse-left", false); err == nil {
				err = e
			}
		}()
	} else {
		start, e := d.position()
		if e != nil {
			return e
		}
		points = append([]xy{start}, points...)
	}
	steps := max(1, int(total/(16*time.Millisecond))/(len(points)-1))
	start := time.Now()
	for i, b := range points[1:] {
		a := points[i]
		for j := 1; j <= steps; j++ {
			due := total * time.Duration(i*steps+j) / time.Duration((len(points)-1)*steps)
			select {
			case <-cancel:
				return fmt.Errorf("interrupted")
			case <-time.After(due - time.Since(start)):
			}
			if stopReason() != "" {
				return fmt.Errorf("stopped during pointer movement")
			}
			if err = d.move(xy{a.X + (b.X-a.X)*j/steps, a.Y + (b.Y-a.Y)*j/steps}, drag); err != nil {
				return err
			}
		}
	}
	return nil
}

func performInput(provider, command string, f options) (observation, error) {
	cancel := make(chan os.Signal, 1)
	signal.Notify(cancel, os.Interrupt, syscall.SIGTERM)
	defer signal.Stop(cancel)
	return inputWithDevice(provider, command, f, nil, cancel)
}
func inputWithDevice(provider, command string, f options, d inputDevice, cancel <-chan os.Signal) (observation, error) {
	mouse := strings.HasPrefix(command, "mouse ")
	op := strings.Split(command, " ")[1]
	out := observation{"mode": "foreground", "action": command}
	dur, e := duration(f, "duration", 0)
	if e != nil || dur > time.Minute {
		return nil, fmt.Errorf("use a positive --duration up to 1m")
	}
	var key string
	var points []xy
	switch op {
	case "down", "up", "press", "hold":
		key, e = inputKey(f, mouse)
		if op == "hold" && dur == 0 {
			dur = 500 * time.Millisecond
		}
		if op == "down" && dur != 0 && dur < 100*time.Millisecond {
			return nil, fmt.Errorf("use hold or a down duration of at least 100ms")
		}
		if op == "down" && dur == 0 {
			dur = 15 * time.Second
		}
		if mouse {
			out["button"] = strings.TrimPrefix(key, "mouse-")
		} else {
			out["key"] = key
		}
	case "hover", "move", "drag":
		points, e = getPath(f, op == "drag")
		if e == nil {
			out["to"] = points[len(points)-1]
		}
		if op == "drag" && dur == 0 {
			dur = 250 * time.Millisecond
		}
	default:
		return nil, fmt.Errorf("unknown input action")
	}
	if e != nil {
		return nil, e
	}
	if dur > 0 {
		out["duration"] = dur.String()
	}
	if os.Getenv("AUX4_COMPUTER_DRY_RUN") == "1" || os.Getenv("AUX4_COMPUTER_"+strings.ToUpper(provider)+"_DRY_RUN") == "1" {
		out["dryRun"] = true
		return out, nil
	}
	if provider != map[string]string{"darwin": "mac", "linux": "linux", "windows": "win"}[runtime.GOOS] {
		return nil, fmt.Errorf("foreground input requires the local provider")
	}
	if op == "press" || op == "hold" || op == "drag" {
		held := key
		if op == "drag" {
			held = "mouse-left"
		}
		if _, err := os.Stat(holdPath(held)); err == nil {
			return nil, fmt.Errorf("release %s before starting another gesture", held)
		}
	}
	if op == "down" {
		return out, startHold(key, dur)
	}
	if op == "up" {
		if released, err := endHold(key); released || err != nil {
			return out, err
		}
	}
	if d == nil {
		d, e = openDevice()
		if e != nil {
			return nil, e
		}
		defer d.close()
	}
	if len(points) > 0 {
		return out, travel(d, points, op == "drag", dur, cancel)
	}
	if op == "up" {
		if stopReason() != "" {
			return nil, fmt.Errorf("stopped")
		}
		return out, d.edge(key, false)
	}
	return out, hold(d, key, dur, "", cancel)
}

// A detached owner sends both edges, even when a caller exits without up.
// One directory per held input serializes requests. Files contain no text.
func holdPath(key string) string { return filepath.Join(stateDir(), "held", key) }
func startHold(key string, dur time.Duration) error {
	path := holdPath(key)
	if err := os.MkdirAll(filepath.Dir(path), 0700); err != nil {
		return err
	}
	if err := os.Mkdir(path, 0700); err != nil {
		return fmt.Errorf("already held or unavailable: %s", key)
	}
	deferOnError := true
	defer func() {
		if deferOnError {
			os.RemoveAll(path)
		}
	}()
	exe, err := os.Executable()
	if err != nil {
		return err
	}
	cmd := exec.Command(exe, "hold-input", key, dur.String())
	detachProcess(cmd)
	if err = cmd.Start(); err != nil {
		return err
	}
	defer cmd.Process.Release()
	for i := 0; i < 200; i++ {
		if _, e := os.Stat(filepath.Join(path, "ready")); e == nil {
			deferOnError = false
			return nil
		}
		if b, e := os.ReadFile(filepath.Join(path, "error")); e == nil {
			return fmt.Errorf("%s", b)
		}
		time.Sleep(10 * time.Millisecond)
	}
	return fmt.Errorf("input owner failed to start")
}
func endHold(key string) (bool, error) {
	path := holdPath(key)
	if _, e := os.Stat(path); os.IsNotExist(e) {
		return false, nil
	}
	if e := os.WriteFile(filepath.Join(path, "release"), nil, 0600); e != nil {
		return false, e
	}
	for i := 0; i < 100; i++ {
		if b, e := os.ReadFile(filepath.Join(path, "error")); e == nil {
			return false, fmt.Errorf("%s", b)
		}
		if _, e := os.Stat(path); os.IsNotExist(e) {
			return true, nil
		}
		time.Sleep(10 * time.Millisecond)
	}
	return false, fmt.Errorf("input release not confirmed")
}
func hold(d inputDevice, key string, dur time.Duration, path string, cancel <-chan os.Signal) (err error) {
	if stopReason() != "" {
		return fmt.Errorf("stopped")
	}
	if err = d.edge(key, true); err != nil {
		return err
	}
	defer func() {
		if e := d.edge(key, false); err == nil {
			err = e
		}
	}()
	if path != "" {
		if e := os.WriteFile(filepath.Join(path, "ready"), nil, 0600); e != nil {
			return e
		}
	}
	deadline := time.NewTimer(dur)
	defer deadline.Stop()
	ticker := time.NewTicker(25 * time.Millisecond)
	defer ticker.Stop()
	for {
		select {
		case <-cancel:
			return fmt.Errorf("interrupted")
		case <-deadline.C:
			return nil
		case <-ticker.C:
			if stopReason() != "" {
				return fmt.Errorf("stopped")
			}
			if path != "" {
				if _, e := os.Stat(filepath.Join(path, "ready")); e != nil {
					return nil
				}
				if _, e := os.Stat(filepath.Join(path, "release")); e == nil {
					return nil
				}
			}
		}
	}
}
func ownHold(args []string) {
	if len(args) != 2 {
		return
	}
	k := args[0]
	if _, ok := keyCodes[k]; !ok && k != "mouse-left" && k != "mouse-right" && k != "mouse-middle" {
		return
	}
	dur, e := time.ParseDuration(args[1])
	if e != nil || dur <= 0 || dur > time.Minute {
		return
	}
	path := holdPath(k)
	if _, e = os.Stat(path); e != nil {
		return
	}
	d, e := openDevice()
	if e == nil {
		defer d.close()
		cancel := make(chan os.Signal, 1)
		signal.Notify(cancel, os.Interrupt, syscall.SIGTERM)
		defer signal.Stop(cancel)
		e = hold(d, k, dur, path, cancel)
	}
	if e != nil {
		os.WriteFile(filepath.Join(path, "error"), []byte(e.Error()), 0600)
		time.Sleep(100 * time.Millisecond)
	}
	os.RemoveAll(path)
}

func releasingHeld(command string, f options) bool {
	if command != "mouse up" && command != "keyboard up" {
		return false
	}
	key, err := inputKey(f, command == "mouse up")
	if err != nil {
		return false
	}
	_, err = os.Stat(filepath.Join(holdPath(key), "ready"))
	return err == nil
}
func sharedInput(command string, f options) bool {
	switch command {
	case "mouse down", "mouse up", "mouse hover", "keyboard down", "keyboard up", "keyboard press", "keyboard hold":
		return true
	case "mouse drag":
		return f["duration"] != "" || f["path"] != ""
	case "mouse move":
		for _, button := range []string{"left", "right", "middle"} {
			if releasingHeld("mouse up", options{"button": button}) {
				return true
			}
		}
		return f["duration"] != ""
	}
	return false
}
