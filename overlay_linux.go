package main

import (
	"fmt"
	"github.com/jezek/xgb"
	"github.com/jezek/xgb/shape"
	"github.com/jezek/xgb/xproto"
	"os"
	"path/filepath"
	"time"
)

func displayOverlay(dir string, x, y int, dur time.Duration) error {
	m, e := loadFrame(filepath.Join(dir, "overlay.png"))
	if e != nil {
		return e
	}
	c, e := xgb.NewConn()
	if e != nil {
		return e
	}
	defer c.Close()
	if e = shape.Init(c); e != nil {
		return e
	}
	s := xproto.Setup(c).DefaultScreen(c)
	w, e := xproto.NewWindowId(c)
	if e != nil {
		return e
	}
	if e = xproto.CreateWindowChecked(c, s.RootDepth, w, s.Root, int16(x), int16(y), uint16(m.Rect.Dx()), uint16(m.Rect.Dy()), 0, xproto.WindowClassInputOutput, s.RootVisual, xproto.CwOverrideRedirect, []uint32{1}).Check(); e != nil {
		return e
	}
	var rects []xproto.Rectangle
	colors := map[uint32][]xproto.Rectangle{}
	for j := 0; j < m.Rect.Dy(); j++ {
		for i := 0; i < m.Rect.Dx(); {
			p := m.NRGBAAt(i, j)
			start := i
			i++
			for i < m.Rect.Dx() && m.NRGBAAt(i, j) == p {
				i++
			}
			if p.A == 0 {
				continue
			}
			r := xproto.Rectangle{X: int16(start), Y: int16(j), Width: uint16(i - start), Height: 1}
			rects = append(rects, r)
			rgb := uint32(p.R)<<16 | uint32(p.G)<<8 | uint32(p.B)
			colors[rgb] = append(colors[rgb], r)
		}
	}
	if len(rects) > 30000 {
		return fmt.Errorf("too many overlay segments")
	}
	if e = shape.RectanglesChecked(c, shape.SoSet, shape.SkBounding, 0, w, 0, 0, rects).Check(); e != nil {
		return e
	}
	if e = shape.RectanglesChecked(c, shape.SoSet, shape.SkInput, 0, w, 0, 0, nil).Check(); e != nil {
		return e
	}
	if e = xproto.MapWindowChecked(c, w).Check(); e != nil {
		return e
	}
	for rgb, r := range colors {
		gc, e := xproto.NewGcontextId(c)
		if e != nil {
			return e
		}
		if e = xproto.CreateGCChecked(c, gc, xproto.Drawable(w), xproto.GcForeground, []uint32{rgb}).Check(); e != nil {
			return e
		}
		if e = xproto.PolyFillRectangleChecked(c, xproto.Drawable(w), gc, r).Check(); e != nil {
			return e
		}
	}
	os.WriteFile(filepath.Join(dir, "ready"), nil, 0600)
	for end := time.Now().Add(dur); time.Now().Before(end) && visible(dir); {
		time.Sleep(40 * time.Millisecond)
	}
	return nil
}
