package main

import (
	"encoding/json"
	"os"
	"path/filepath"
	"reflect"
	"strings"
	"testing"
	"time"
)

func fixture(value string) observation {
	return observation{"app": observation{"name": "Example", "frontmost": true}, "elements": []any{observation{"ref": "0.3", "value": value, "enabled": true}}}
}
func TestStabilityRestartsOnEveryChange(t *testing.T) {
	var c changeTracker
	start := time.Now()
	a, b := fixture("a"), fixture("b")
	if len(c.update(a, start)) != 0 || c.changed {
		t.Fatal("initial sample treated as a change")
	}
	if len(c.update(fixture("a"), start.Add(time.Second))) != 0 || !c.since.Equal(start) {
		t.Fatal("identical view reset timer")
	}
	delta := c.update(b, start.Add(2*time.Second))
	if !c.changed || len(delta) != 1 || delta[0]["ref"] != "0.3" || delta[0]["event"] != "element.changed" {
		t.Fatal(delta)
	}
	c.update(a, start.Add(3*time.Second))
	if !c.since.Equal(start.Add(3*time.Second)) || !c.changed {
		t.Fatal("missed return to initial value")
	}
}
func TestWaitConditions(t *testing.T) {
	v := fixture("ready")
	if !matchesView(v, options{"element": "0.3", "enabled": "true", "value": "ready", "focus": "true", "dialog": "false"}) {
		t.Fatal(v)
	}
	for _, f := range []options{{"element": "0.3", "value": "loading"}, {"element": "0.4"}, {"focus": "false"}, {"dialog": "true"}, {"element": "0.3", "enabled": "false"}} {
		if matchesView(v, f) {
			t.Fatal(f)
		}
	}
	for _, f := range []options{{"region": "select"}, {"region": "0,0,0,1"}, {"region": "0,0,1,1", "app": "App"}, {"region": "0,0,1,1", "source": "ax"}} {
		if _, e := observationTarget("mac", f); e == nil {
			t.Fatal(f)
		}
	}
	if extraWait(options{"text": "hello", "role": "Button", "app": "App"}) {
		t.Fatal("standard waits must use the native provider")
	}
}
func TestChangesFeedback(t *testing.T) {
	t.Setenv("AUX4_COMPUTER_DRY_RUN", "")
	count := 0
	feedback := renderFeedback("fake", options{"app": "Demo"}, "changes", 0, func(target, time.Duration) (observation, error) {
		count++
		if count == 1 {
			return fixture("old"), nil
		}
		return fixture("new"), nil
	})
	out, e := feedback([]byte(`{"clicked":"0.3","id":9007199254740993}`))
	if e != nil || count != 2 || !strings.Contains(out, "9007199254740993") {
		t.Fatal(out, e)
	}
	var v observation
	if json.Unmarshal([]byte(out), &v) != nil || v["state"] != nil || v["changed"] != true || v["clicked"] != "0.3" {
		t.Fatal(out)
	}
}

type mockDevice struct {
	events      []string
	positionNow xy
	onDown      func()
}

func (d *mockDevice) close()                     {}
func (d *mockDevice) position() (xy, error)      { return d.positionNow, nil }
func (d *mockDevice) move(p xy, drag bool) error { d.positionNow = p; return nil }
func (d *mockDevice) edge(key string, down bool) error {
	if down {
		key += " down"
		if d.onDown != nil {
			d.onDown()
		}
	} else {
		key += " up"
	}
	d.events = append(d.events, key)
	return nil
}
func TestInputRelease(t *testing.T) {
	t.Setenv("AUX4_COMPUTER_STATE_DIR", t.TempDir())
	t.Setenv("AUX4_COMPUTER_STOP", "")
	for _, drag := range []bool{false, true} {
		d := new(mockDevice)
		cancel := make(chan os.Signal, 1)
		if !drag {
			cancel <- os.Interrupt
		} else {
			d.onDown = func() { cancel <- os.Interrupt }
		}
		var err error
		key := "shift"
		if drag {
			key = "mouse-left"
			err = travel(d, []xy{{1, 1}, {20, 30}}, true, time.Second, cancel)
		} else {
			err = hold(d, key, time.Second, "", cancel)
		}
		if err == nil || !reflect.DeepEqual(d.events, []string{key + " down", key + " up"}) {
			t.Fatal(err, d.events)
		}
	}
}
func TestInputPath(t *testing.T) {
	t.Setenv("AUX4_COMPUTER_STATE_DIR", t.TempDir())
	t.Setenv("AUX4_COMPUTER_STOP", "")
	path := filepath.Join(t.TempDir(), "path.json")
	for _, bad := range []string{`[]`, `[{"x":1},{"x":2,"y":3}]`, `{"x":1}`} {
		os.WriteFile(path, []byte(bad), 0600)
		if _, e := getPath(options{"path": path}, true); e == nil {
			t.Fatal(bad)
		}
	}
	os.WriteFile(path, []byte(`[{"x":-1,"y":10},{"x":7,"y":8},{"x":12,"y":15}]`), 0600)
	points, e := getPath(options{"path": path}, true)
	if e != nil {
		t.Fatal(e)
	}
	d := new(mockDevice)
	if e = travel(d, points, true, time.Millisecond, nil); e != nil || d.positionNow != (xy{12, 15}) {
		t.Fatal(d, e)
	}
}
func TestSessionName(t *testing.T) {
	for _, s := range []string{"../test", "/root", "x/y", "a.b", ""} {
		if validSession.MatchString(s) {
			t.Fatal(s)
		}
	}
}
