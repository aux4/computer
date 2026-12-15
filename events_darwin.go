package main

import (
	"context"
	"fmt"
	"github.com/ebitengine/purego"
	"runtime"
)

func (m monitor) listen(ctx context.Context) {
	runtime.LockOSThread()
	defer runtime.UnlockOSThread()
	h, e := purego.Dlopen("/System/Library/Frameworks/CoreGraphics.framework/CoreGraphics", purego.RTLD_NOW)
	if e != nil {
		m.ready <- e
		return
	}
	var tap func(uint32, uint32, uint32, uint64, uintptr, uintptr) uintptr
	var field func(uintptr, uint32) int64
	var source func(uintptr, uintptr, int) uintptr
	var current func() uintptr
	var add func(uintptr, uintptr, uintptr)
	var run func(uintptr, float64, bool) int32
	var release func(uintptr)
	var str func(uintptr, string, uint32) uintptr
	var invalidate func(uintptr)
	purego.RegisterLibFunc(&tap, h, "CGEventTapCreate")
	purego.RegisterLibFunc(&field, h, "CGEventGetIntegerValueField")
	purego.RegisterLibFunc(&source, h, "CFMachPortCreateRunLoopSource")
	purego.RegisterLibFunc(&current, h, "CFRunLoopGetCurrent")
	purego.RegisterLibFunc(&add, h, "CFRunLoopAddSource")
	purego.RegisterLibFunc(&run, h, "CFRunLoopRunInMode")
	purego.RegisterLibFunc(&release, h, "CFRelease")
	purego.RegisterLibFunc(&str, h, "CFStringCreateWithCString")
	purego.RegisterLibFunc(&invalidate, h, "CFMachPortInvalidate")
	cb := purego.NewCallback(func(_ uintptr, kind uint32, event, info uintptr) uintptr {
		if kind >= 0xfffffffe {
			m.send("monitor.lost", false)
			return event
		}
		if event != 0 && field(event, 41) == 0 {
			switch kind {
			case 10, 12:
				m.send("keyboard.input", kind == 10 && field(event, 9) == 53)
			case 5, 6, 7, 27:
				m.send("mouse.move", false)
			default:
				m.send("mouse.button", false)
			}
		}
		return event
	})
	var mask uint64
	for _, k := range []int{1, 3, 5, 6, 7, 10, 12, 22, 25, 27} {
		mask |= 1 << k
	}
	port := tap(0, 0, 1, mask, cb, 0)
	if port == 0 {
		m.ready <- fmt.Errorf("Input Monitoring permission required")
		return
	}
	defer release(port)
	defer invalidate(port)
	src := source(0, port, 0)
	defer release(src)
	mode := str(0, "kCFRunLoopDefaultMode", 0x08000100)
	defer release(mode)
	add(current(), src, mode)
	m.ready <- nil
	for ctx.Err() == nil {
		run(mode, 0.1, false)
	}
}
