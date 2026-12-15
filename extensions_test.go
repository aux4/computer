package main

import (
	"image"
	"image/color"
	"image/png"
	"os"
	"path/filepath"
	"reflect"
	"testing"
	"time"
)

func TestTemplateAndDamage(t *testing.T) {
	scene := image.NewNRGBA(image.Rect(0, 0, 20, 18))
	icon := image.NewNRGBA(image.Rect(0, 0, 3, 3))
	red := color.NRGBA{255, 0, 0, 255}
	icon.SetNRGBA(1, 1, red)
	scene.SetNRGBA(8, 7, red)
	v, e := matchImage(scene, icon, 1)
	if e != nil || v["center"] != (xy{8, 7}) || v["confidence"] != 1.0 {
		t.Fatal(v, e)
	}
	red.R--
	scene.SetNRGBA(8, 7, red)
	if v, _ = matchImage(scene, icon, 1); v["found"] != false {
		t.Fatal(v)
	}
	if v, _ = matchImage(scene, icon, .99); v["found"] != true {
		t.Fatal(v)
	}
	blank := image.NewNRGBA(scene.Bounds())
	if v = changedPixels(blank, blank); v["changed"] != false {
		t.Fatal(v)
	}
	scene.SetNRGBA(4, 10, red)
	v = changedPixels(blank, scene)
	if v["pixels"] != 2 || !reflect.DeepEqual(v["region"], box(image.Rect(4, 7, 9, 11))) {
		t.Fatal(v)
	}
	if _, e = matchImage(icon, blank, 1); e == nil {
		t.Fatal("oversize accepted")
	}
	if _, e = matchImage(scene, blank, 1); e == nil {
		t.Fatal("empty template accepted")
	}
}
func TestPointInspection(t *testing.T) {
	frame := image.NewNRGBA(image.Rect(0, 0, 5, 4))
	frame.SetNRGBA(3, 2, color.NRGBA{12, 34, 56, 255})
	name := filepath.Join(t.TempDir(), "input.png")
	file, e := os.Create(name)
	if e != nil {
		t.Fatal(e)
	}
	if e = png.Encode(file, frame); e != nil {
		t.Fatal(e)
	}
	file.Close()
	f := options{"x": "3", "y": "2", "input": name}
	v, e := visual("fake", "screen pixel", f)
	if e != nil || v["color"] != "#0C2238" {
		t.Fatal(v, e)
	}
	f["x"] = "5"
	if _, e = visual("fake", "screen pixel", f); e == nil {
		t.Fatal("outside pixel accepted")
	}
	controls := observation{"elements": []any{observation{"frame": box(frame.Bounds())}, observation{"ref": "inner", "frame": box(image.Rect(2, 2, 4, 3))}}}
	if hit(controls, "elements", image.Pt(3, 2))["ref"] != "inner" {
		t.Fatal("wrong hit")
	}
}
func TestControlBoundaries(t *testing.T) {
	t.Setenv("AUX4_COMPUTER_STATE_DIR", t.TempDir())
	t.Setenv("AUX4_COMPUTER_STOP", "")
	for _, f := range []options{{"action": "process start"}, {"action": "mouse drag", "args": `{"path":"file"}`}, {"action": "keyboard press", "args": "not json"}} {
		if _, e := controlArgs(f); e == nil {
			t.Fatal(f)
		}
	}
	d := new(mockDevice)
	req := controlRequest{"mouse click", options{"button": "right"}}
	cancel := make(chan os.Signal)
	close(cancel)
	if _, e := controlInput(d, target{}, req, cancel); e == nil || len(d.events) != 0 {
		t.Fatal(e, d.events)
	}
	if _, e := controlInput(d, target{}, req, nil); e != nil || !reflect.DeepEqual(d.events, []string{"mouse-right down", "mouse-right up"}) {
		t.Fatal(e, d.events)
	}
	if e := emergencyStop(); e != nil {
		t.Fatal(e)
	}
	if _, e := controlInput(d, target{}, req, nil); e == nil || len(d.events) != 2 {
		t.Fatal(e, d.events)
	}
}
func TestOverlayShapes(t *testing.T) {
	for _, op := range []string{"arrow", "rectangle", "circle", "text", "highlight"} {
		m, _, e := annotation(op, options{"x": "-10", "y": "2", "width": "20", "height": "4", "radius": "10", "text": "Here", "toX": "16", "toY": "5"})
		if e != nil {
			t.Fatal(op, e)
		}
		ink := 0
		for i := 3; i < len(m.Pix); i += 4 {
			if m.Pix[i] > 0 {
				ink++
			}
		}
		if ink == 0 || ink >= len(m.Pix)/4 {
			t.Fatal(op, ink)
		}
	}
}
func TestIdleStreamDeadline(t *testing.T) {
	start := time.Now()
	if e := repeatEvents(options{"timeout": "30ms", "interval": "1s"}, func() (observation, error) { return nil, nil }); e != nil || time.Since(start) > 800*time.Millisecond {
		t.Fatal(e)
	}
}

func TestScopedPointer(t *testing.T) {
	view := observation{"windows": []any{observation{"frame": box(image.Rect(0, 0, 20, 20))}, observation{"frame": box(image.Rect(30, 0, 50, 20))}, observation{"frame": box(image.Rect(0, 0, 60, 60)), "minimized": true}}}
	if !insideWindow(view, []xy{{1, 2}, {3, 4}}) || insideWindow(view, []xy{{1, 2}, {33, 4}}) || insideWindow(view, []xy{{20, 1}}) {
		t.Fatal("incorrect window bounds")
	}
}
