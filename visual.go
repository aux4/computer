package main

import (
	"bytes"
	"crypto/sha256"
	"encoding/json"
	"fmt"
	"image"
	"image/draw"
	_ "image/jpeg"
	_ "image/png"
	"math"
	"os"
	"path/filepath"
	"strconv"
	"time"
)

func native(p string, args ...string) (observation, error) {
	out, msg, code := runAux4(15*time.Second, append([]string{"computer", p}, args...)...)
	var v observation
	if code != 0 {
		return nil, fmt.Errorf("%s", firstNonEmpty(msg, out, "provider failed"))
	}
	if json.Unmarshal([]byte(out), &v) != nil || v == nil {
		return nil, fmt.Errorf("invalid provider response")
	}
	return v, nil
}
func frameImage(data []byte) (*image.NRGBA, error) {
	cfg, _, e := image.DecodeConfig(bytes.NewReader(data))
	if e != nil {
		return nil, e
	}
	if int64(cfg.Width)*int64(cfg.Height) > 64000000 {
		return nil, fmt.Errorf("image exceeds 64 megapixels")
	}
	m, _, e := image.Decode(bytes.NewReader(data))
	if e != nil {
		return nil, e
	}
	if n, ok := m.(*image.NRGBA); ok {
		return n, nil
	}
	n := image.NewNRGBA(m.Bounds())
	draw.Draw(n, n.Bounds(), m, image.Point{}, draw.Src)
	return n, nil
}
func loadFrame(file string) (*image.NRGBA, error) {
	data, e := os.ReadFile(file)
	if e != nil {
		return nil, e
	}
	return frameImage(data)
}
func box(r image.Rectangle) observation {
	return observation{"x": r.Min.X, "y": r.Min.Y, "width": r.Dx(), "height": r.Dy()}
}
func changedPixels(a, b *image.NRGBA) observation {
	r := a.Bounds().Union(b.Bounds())
	var bounds image.Rectangle
	count := 0
	both := a.Bounds().Intersect(b.Bounds())
	for y := 0; y < r.Max.Y; y++ {
		width := 0
		if y < a.Rect.Dy() {
			width = a.Rect.Dx()
		}
		if y < b.Rect.Dy() {
			width = max(width, b.Rect.Dx())
		}
		for x := 0; x < width; x++ {
			if !image.Pt(x, y).In(both) || a.NRGBAAt(x, y) != b.NRGBAAt(x, y) {
				count++
				bounds = bounds.Union(image.Rect(x, y, x+1, y+1))
			}
		}
	}
	return observation{"changed": count > 0, "pixels": count, "region": box(bounds)}
}

// Rank candidates by mean absolute RGB difference. Ignore transparent padding.
// Use an evenly spaced prefilter on large templates, then score all visible pixels.
func matchImage(scene, icon *image.NRGBA, threshold float64) (observation, error) {
	w, h := icon.Rect.Dx(), icon.Rect.Dy()
	if w > scene.Rect.Dx() || h > scene.Rect.Dy() {
		return nil, fmt.Errorf("template larger than screen")
	}
	if int64(w)*int64(h) > 4000000 {
		return nil, fmt.Errorf("template exceeds four megapixels")
	}
	type sample struct {
		offset int
		rgb    [3]byte
	}
	var pixels []sample
	for y := 0; y < h; y++ {
		for x := 0; x < w; x++ {
			p := icon.NRGBAAt(x, y)
			if p.A != 0 {
				pixels = append(pixels, sample{y*scene.Stride + x*4, [3]byte{p.R, p.G, p.B}})
			}
		}
	}
	if len(pixels) == 0 {
		return nil, fmt.Errorf("empty template")
	}
	best := math.Inf(1)
	var at image.Point
	score := func(i, step int, limit float64) float64 {
		n := (len(pixels) + step - 1) / step
		den := float64(n) * 765
		sum := int64(0)
		for j := 0; j < len(pixels); j += step {
			p := pixels[j]
			for k, c := range p.rgb {
				d := int(scene.Pix[i+p.offset+k]) - int(c)
				sum += int64(max(d, -d))
			}
			if float64(sum) > limit*den {
				return math.Inf(1)
			}
		}
		return float64(sum) / den
	}
search:
	for y := 0; y <= scene.Rect.Dy()-h; y++ {
		for x := 0; x <= scene.Rect.Dx()-w; x++ {
			i := y*scene.Stride + x*4
			if len(pixels) > 64 && score(i, len(pixels)/32, min(1, 2*(1-threshold)+0.02)) > 1 {
				continue
			}
			if d := score(i, 1, min(best, 1-threshold+1e-12)); d < best {
				best = d
				at = image.Pt(x, y)
				if best == 0 {
					break search
				}
			}
		}
	}
	if math.IsInf(best, 1) {
		return observation{"found": false}, nil
	}
	return observation{"found": true, "confidence": 1 - best, "frame": box(image.Rectangle{Min: at, Max: at.Add(image.Pt(w, h))}), "center": xy{at.X + w/2, at.Y + h/2}}, nil
}
func number(v any) int { d, _ := strconv.ParseFloat(fmt.Sprint(v), 64); return int(math.Round(d)) }
func rectOf(v observation) image.Rectangle {
	f, _ := v["frame"].(observation)
	x, y := number(f["x"]), number(f["y"])
	return image.Rect(x, y, x+number(f["width"]), y+number(f["height"]))
}
func hit(view observation, key string, pt image.Point) observation {
	var found observation
	area := math.MaxInt
	list, _ := view[key].([]any)
	for _, item := range list {
		v, _ := item.(observation)
		r := rectOf(v)
		if pt.In(r) && r.Dx()*r.Dy() <= area {
			found = v
			area = r.Dx() * r.Dy()
		}
	}
	return found
}
func rawState(p, app string) (observation, error) {
	args := []string{"state", "--format=json", "--depth=15", "--limit=1500"}
	if app != "" {
		args = append(args, "--app="+app)
	}
	return native(p, args...)
}
func repeatEvents(f options, step func() (observation, error)) error {
	interval, e := duration(f, "interval", 250*time.Millisecond)
	if e != nil {
		return e
	}
	timeout, e := duration(f, "timeout", 0)
	if e != nil {
		return e
	}
	limit := 0
	if f["limit"] != "" {
		limit, e = strconv.Atoi(f["limit"])
		if e != nil || limit < 1 {
			return fmt.Errorf("invalid limit")
		}
	}
	start := time.Now()
	for timeout == 0 || time.Since(start) < timeout {
		v, e := step()
		if e != nil {
			return e
		}
		if v != nil {
			v["ts"] = nowTS()
			if e = json.NewEncoder(os.Stdout).Encode(v); e != nil {
				return e
			}
			limit--
			if limit == 0 {
				return nil
			}
		}
		delay := interval
		if timeout > 0 {
			delay = min(delay, timeout-time.Since(start))
		}
		time.Sleep(delay)
	}
	return nil
}
func visual(p, cmd string, f options) (observation, error) {
	if cmd == "screen diff" {
		a, e := loadFrame(f["before"])
		if e != nil {
			return nil, e
		}
		b, e := loadFrame(f["after"])
		if e != nil {
			return nil, e
		}
		return changedPixels(a, b), nil
	}
	if cmd == "screen find" && f["text"] != "" {
		if f["image"] != "" {
			return nil, fmt.Errorf("choose text or image")
		}
		args := []string{"screen", "ocr", "--format=json", "--text=" + f["text"]}
		if f["input"] != "" {
			args = append(args, "--image="+f["input"])
		}
		return native(p, args...)
	}
	dir, e := os.MkdirTemp("", "aux4-screen-")
	if e != nil {
		return nil, e
	}
	defer os.RemoveAll(dir)
	path := f["input"]
	if path == "" {
		path = filepath.Join(dir, "frame.png")
	}
	var prev [32]byte
	step := func() (observation, error) {
		if f["input"] == "" {
			args := []string{"screen", "capture", "--output=" + path}
			if f["region"] != "" {
				args = append(args, "--region="+f["region"])
			}
			if _, e := native(p, args...); e != nil {
				return nil, e
			}
		}
		if cmd == "screen stream" {
			data, e := os.ReadFile(path)
			if e != nil {
				return nil, e
			}
			hash := sha256.Sum256(data)
			if hash == prev {
				return nil, nil
			}
			prev = hash
			return observation{"png": data, "sha256": fmt.Sprintf("%x", hash)}, nil
		}
		m, e := loadFrame(path)
		if e != nil {
			return nil, e
		}
		if cmd == "screen find" {
			icon, e := loadFrame(f["image"])
			if e != nil {
				return nil, e
			}
			threshold := 0.98
			if f["threshold"] != "" {
				threshold, e = strconv.ParseFloat(f["threshold"], 64)
				if e != nil || !(threshold > 0 && threshold <= 1) {
					return nil, fmt.Errorf("invalid threshold")
				}
			}
			return matchImage(m, icon, threshold)
		}
		points, e := getPath(f, false)
		if e != nil {
			return nil, e
		}
		pt := image.Pt(points[0].X, points[0].Y)
		if !pt.In(m.Bounds()) {
			return nil, fmt.Errorf("point outside image")
		}
		c := m.NRGBAAt(pt.X, pt.Y)
		result := observation{"x": pt.X, "y": pt.Y, "color": fmt.Sprintf("#%02X%02X%02X", c.R, c.G, c.B), "alpha": c.A}
		if cmd == "screen pixel" {
			return result, nil
		}
		if cmd == "inspect" {
			state, e := rawState(p, f["app"])
			if e != nil {
				result["stateError"] = e.Error()
			} else {
				result["app"] = state["app"]
				result["window"] = hit(state, "windows", pt)
				el := hit(state, "elements", pt)
				result["element"] = el
				result["actions"] = el["actions"]
			}
		}
		ocr, e := native(p, "screen", "ocr", "--format=json", "--image="+path)
		if e != nil {
			result["ocrError"] = e.Error()
		} else {
			result["ocr"] = hit(ocr, "matches", pt)
		}
		return result, nil
	}
	if cmd == "screen stream" {
		return nil, repeatEvents(f, step)
	}
	return step()
}
