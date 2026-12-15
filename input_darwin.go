package main

import (
	"fmt"
	"github.com/ebitengine/purego"
)

type point struct{ X, Y float64 }
type quartz struct {
	create   func(uintptr) uintptr
	location func(uintptr) point
	mouse    func(uintptr, uint32, point, uint32) uintptr
	key      func(uintptr, uint16, bool) uintptr
	post     func(uint32, uintptr)
	release  func(uintptr)
	button   func(int32, uint32) bool
}

func openDevice() (inputDevice, error) {
	h, err := purego.Dlopen("/System/Library/Frameworks/CoreGraphics.framework/CoreGraphics", purego.RTLD_NOW)
	if err != nil {
		return nil, err
	}
	var allowed func() bool
	purego.RegisterLibFunc(&allowed, h, "CGPreflightPostEventAccess")
	if !allowed() {
		return nil, fmt.Errorf("Accessibility permission required to post input")
	}
	var q quartz
	purego.RegisterLibFunc(&q.create, h, "CGEventCreate")
	purego.RegisterLibFunc(&q.location, h, "CGEventGetLocation")
	purego.RegisterLibFunc(&q.mouse, h, "CGEventCreateMouseEvent")
	purego.RegisterLibFunc(&q.key, h, "CGEventCreateKeyboardEvent")
	purego.RegisterLibFunc(&q.post, h, "CGEventPost")
	purego.RegisterLibFunc(&q.button, h, "CGEventSourceButtonState")
	purego.RegisterLibFunc(&q.release, h, "CFRelease")
	return q, nil
}
func (q quartz) close() {}
func (q quartz) position() (xy, error) {
	e := q.create(0)
	if e == 0 {
		return xy{}, fmt.Errorf("cannot read cursor")
	}
	defer q.release(e)
	p := q.location(e)
	return xy{int(p.X), int(p.Y)}, nil
}
func (q quartz) send(e uintptr) error {
	if e == 0 {
		return fmt.Errorf("cannot create input event")
	}
	q.post(0, e)
	q.release(e)
	return nil
}
func (q quartz) move(p xy, drag bool) error {
	kind, b := uint32(5), uint32(0)
	if drag || q.button(0, 0) {
		kind = 6
	} else if q.button(0, 1) {
		kind, b = 7, 1
	} else if q.button(0, 2) {
		kind, b = 27, 2
	}
	return q.send(q.mouse(0, kind, point{float64(p.X), float64(p.Y)}, b))
}
func (q quartz) edge(key string, down bool) error {
	if code, ok := keyCodes[key]; ok {
		return q.send(q.key(0, code[0], down))
	}
	p, e := q.position()
	if e != nil {
		return e
	}
	b := map[string]uint32{"mouse-left": 0, "mouse-right": 1, "mouse-middle": 2}[key]
	kind := []uint32{1, 3, 25}[b]
	if !down {
		kind++
	}
	return q.send(q.mouse(0, kind, point{float64(p.X), float64(p.Y)}, b))
}
