package main

import (
	"fmt"
	"golang.org/x/image/font"
	"golang.org/x/image/font/basicfont"
	"golang.org/x/image/math/fixed"
	"image"
	"image/color"
	"image/png"
	"math"
	"os"
	"os/exec"
	"path/filepath"
	"strconv"
	"time"
)

func annotation(op string, f options) (*image.NRGBA, image.Point, error) {
	pts, e := getPath(f, op == "draw" || op == "arrow")
	if e != nil {
		return nil, image.Point{}, e
	}
	a := image.Pt(pts[0].X, pts[0].Y)
	bounds := image.Rectangle{}
	for _, p := range pts {
		bounds = bounds.Union(image.Rect(p.X, p.Y, p.X+1, p.Y+1))
	}
	radius := 0
	switch op {
	case "rectangle", "highlight":
		w, h := number(f["width"]), number(f["height"])
		if w <= 0 || h <= 0 || w > 16384 || h > 16384 {
			return nil, a, fmt.Errorf("invalid dimensions")
		}
		bounds = image.Rectangle{Min: a, Max: a.Add(image.Pt(w, h))}
	case "circle":
		radius, e = strconv.Atoi(f["radius"])
		if e != nil || radius < 1 || radius > 4096 {
			return nil, a, fmt.Errorf("invalid radius")
		}
		bounds = bounds.Inset(-radius)
	case "text":
		if len(f["text"]) == 0 || len(f["text"]) > 512 {
			return nil, a, fmt.Errorf("expected 1 to 512 bytes of text")
		}
		bounds = image.Rectangle{Min: a, Max: a.Add(image.Pt(len(f["text"])*7+12, 24))}
	}
	r := bounds.Inset(-16)
	if int64(r.Dx())*int64(r.Dy()) > 32000000 {
		return nil, a, fmt.Errorf("overlay too large")
	}
	m := image.NewNRGBA(r)
	ink := color.NRGBA{255, 65, 35, 255}
	dot := func(x, y int) {
		for i := -2; i <= 2; i++ {
			for j := -2; j <= 2; j++ {
				if i*i+j*j <= 5 {
					m.SetNRGBA(x+i, y+j, ink)
				}
			}
		}
	}
	line := func(a, b image.Point) {
		d := b.Sub(a)
		n := max(d.X, -d.X, d.Y, -d.Y, 1)
		for i := 0; i <= n; i++ {
			dot(a.X+d.X*i/n, a.Y+d.Y*i/n)
		}
	}
	switch op {
	case "circle":
		for i := 0; i < radius*8; i++ {
			u := float64(i) / float64(radius*8) * 2 * math.Pi
			dot(a.X+int(math.Cos(u)*float64(radius)), a.Y+int(math.Sin(u)*float64(radius)))
		}
	case "text":
		for y := bounds.Min.Y; y < bounds.Max.Y; y++ {
			for x := bounds.Min.X; x < bounds.Max.X; x++ {
				m.SetNRGBA(x, y, color.NRGBA{25, 34, 58, 255})
			}
		}
		d := font.Drawer{Dst: m, Src: image.White, Face: basicfont.Face7x13, Dot: fixed.P(a.X+6, a.Y+16)}
		d.DrawString(f["text"])
	case "rectangle", "highlight":
		b := bounds.Max
		c, d := image.Pt(a.X, b.Y), image.Pt(b.X, a.Y)
		line(a, c)
		line(c, b)
		line(b, d)
		line(d, a)
	default:
		for _, p := range pts[1:] {
			b := image.Pt(p.X, p.Y)
			line(a, b)
			if op == "arrow" {
				theta := math.Atan2(float64(a.Y-b.Y), float64(a.X-b.X))
				for _, t := range []float64{theta - .55, theta + .55} {
					line(b, b.Add(image.Pt(int(14*math.Cos(t)), int(14*math.Sin(t)))))
				}
			}
			a = b
		}
	}
	return m, r.Min, nil
}
func overlayMarker() string { return filepath.Join(stateDir(), "overlay") }
func overlay(p, op string, f options) (observation, error) {
	marker := overlayMarker()
	if op == "clear" {
		e := os.Remove(marker)
		if os.IsNotExist(e) {
			e = nil
		}
		return observation{"cleared": true}, e
	}
	dur, e := duration(f, "duration", 3*time.Second)
	if e != nil || dur > time.Minute {
		return nil, fmt.Errorf("invalid duration, maximum 1m")
	}
	if op == "highlight" {
		el, e := elementInfo(p, f)
		if e != nil {
			return nil, e
		}
		for k, v := range box(rectOf(el)) {
			f[k] = fmt.Sprint(v)
		}
	}
	m, origin, e := annotation(op, f)
	if e != nil {
		return nil, e
	}
	if e = os.MkdirAll(stateDir(), 0700); e != nil {
		return nil, e
	}
	dir, e := os.MkdirTemp(stateDir(), "annotation-")
	if e != nil {
		return nil, e
	}
	started := false
	defer func() {
		if !started {
			os.RemoveAll(dir)
		}
	}()
	file, e := os.Create(filepath.Join(dir, "overlay.png"))
	if e != nil {
		return nil, e
	}
	e = png.Encode(file, m)
	file.Close()
	if e != nil {
		return nil, e
	}
	exe, e := os.Executable()
	if e != nil {
		return nil, e
	}
	cmd := exec.Command(exe, "show-overlay", dir, fmt.Sprint(origin.X), fmt.Sprint(origin.Y), dur.String())
	detachProcess(cmd)
	if e = os.WriteFile(marker, []byte(dir), 0600); e != nil {
		return nil, e
	}
	if e = cmd.Start(); e != nil {
		return nil, e
	}
	started = true
	defer cmd.Process.Release()
	for i := 0; i < 160; i++ {
		if _, e = os.Stat(filepath.Join(dir, "ready")); e == nil {
			return observation{"overlay": op, "duration": dur.String()}, nil
		}
		if msg, err := os.ReadFile(filepath.Join(dir, "error")); err == nil {
			os.RemoveAll(dir)
			return nil, fmt.Errorf("%s", msg)
		}
		time.Sleep(25 * time.Millisecond)
	}
	return nil, fmt.Errorf("overlay did not start")
}
func showOverlay(args []string) {
	if len(args) != 4 {
		return
	}
	dir := args[0]
	dur, e := time.ParseDuration(args[3])
	if e != nil || dur <= 0 || dur > time.Minute || filepath.Dir(dir) != stateDir() || !validOverlayDir(dir) {
		return
	}
	if err := displayOverlay(dir, number(args[1]), number(args[2]), dur); err != nil {
		os.WriteFile(filepath.Join(dir, "error"), []byte(err.Error()), 0600)
		time.Sleep(time.Second)
	}
	for _, name := range []string{"overlay.png", "ready", "error"} {
		os.Remove(filepath.Join(dir, name))
	}
	os.Remove(dir)
}
func validOverlayDir(dir string) bool {
	ok, _ := filepath.Match("annotation-*", filepath.Base(dir))
	return ok
}
func visible(dir string) bool {
	b, e := os.ReadFile(overlayMarker())
	return e == nil && string(b) == dir && stopReason() == ""
}
