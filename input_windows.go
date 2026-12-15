package main

import (
	"golang.org/x/sys/windows"
	"unsafe"
)

var user32 = windows.NewLazySystemDLL("user32.dll")

type winDevice struct{}

func openDevice() (inputDevice, error) { return winDevice{}, nil }
func (winDevice) close()               {}
func (winDevice) position() (xy, error) {
	var p struct{ X, Y int32 }
	r, _, e := user32.NewProc("GetPhysicalCursorPos").Call(uintptr(unsafe.Pointer(&p)))
	if r == 0 {
		return xy{}, e
	}
	return xy{int(p.X), int(p.Y)}, nil
}

// Use injected absolute movement so the takeover hook can distinguish it
// from physical movement. INPUT has a pointer-aligned union on both ABIs.
type winInput struct {
	Kind uintptr
	Data struct {
		X, Y, MouseData, Flags, Time uint32
		Extra                        uintptr
	}
}

func (in *winInput) send() error {
	r, _, e := user32.NewProc("SendInput").Call(1, uintptr(unsafe.Pointer(in)), unsafe.Sizeof(*in))
	if r != 1 {
		return e
	}
	return nil
}
func (winDevice) move(p xy, drag bool) error {
	metric := func(n uintptr) int { v, _, _ := user32.NewProc("GetSystemMetrics").Call(n); return int(int32(v)) }
	absolute := func(v, origin, size int) uint32 {
		return uint32((int64(v-origin)*65536 + int64(size/2)) / int64(max(size, 1)))
	}
	var in winInput
	in.Data.X = absolute(p.X, metric(76), metric(78))
	in.Data.Y = absolute(p.Y, metric(77), metric(79))
	in.Data.Flags = 0x8000 | 0x4000 | 1
	return in.send()
}
func (winDevice) edge(key string, down bool) error {
	var in winInput
	if code, ok := keyCodes[key]; ok {
		in.Kind = 1
		in.Data.X = uint32(code[2])
		if !down {
			in.Data.Y = 2
		}
		if code[2] >= 33 && code[2] <= 46 || key == "super" {
			in.Data.Y |= 1
		}
	} else {
		in.Data.Flags = map[string]uint32{"mouse-left": 2, "mouse-right": 8, "mouse-middle": 32}[key]
		if !down {
			in.Data.Flags *= 2
		}
	}
	return in.send()
}
