package main

import (
	"context"
	"golang.org/x/sys/windows"
	"runtime"
	"time"
	"unsafe"
)

func (m monitor) listen(ctx context.Context) {
	runtime.LockOSThread()
	defer runtime.UnlockOSThread()
	hook := user32.NewProc("SetWindowsHookExW")
	next := user32.NewProc("CallNextHookEx")
	for _, kind := range []uintptr{13, 14} {
		cb := windows.NewCallback(func(code, w uintptr, data *[4]uint32) uintptr {
			if code == 0 {

				if kind == 13 {
					if data[2]&16 == 0 && (w == 256 || w == 260) {
						m.send("keyboard.input", data[0] == 27)
					}
				} else if data[3]&1 == 0 {
					if w == 512 {
						m.send("mouse.move", false)
					} else {
						m.send("mouse.button", false)
					}
				}
			}
			r, _, _ := next.Call(0, code, w, uintptr(unsafe.Pointer(data)))
			return r
		})
		h, _, e := hook.Call(kind, cb, 0, 0)
		if h == 0 {
			m.ready <- e
			return
		}
		defer user32.NewProc("UnhookWindowsHookEx").Call(h)
	}
	focus := windows.NewCallback(func(_, _, _, _, _, _, _ uintptr) uintptr { m.send("window.focus", false); return 0 })
	h, _, _ := user32.NewProc("SetWinEventHook").Call(3, 3, 0, focus, 0, 0, 0)
	if h != 0 {
		defer user32.NewProc("UnhookWinEvent").Call(h)
	}
	var msg [8]uint64
	peek := user32.NewProc("PeekMessageW")
	m.ready <- nil
	for ctx.Err() == nil {
		peek.Call(uintptr(unsafe.Pointer(&msg[0])), 0, 0, 0, 1)
		time.Sleep(5 * time.Millisecond)
	}
}
