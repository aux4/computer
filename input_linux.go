package main

import (
	"fmt"
	"github.com/jezek/xgb"
	"github.com/jezek/xgb/xproto"
	"github.com/jezek/xgb/xtest"
)

type xDevice struct {
	c    *xgb.Conn
	root xproto.Window
}

func openDevice() (inputDevice, error) {
	c, e := xgb.NewConn()
	if e != nil {
		return nil, e
	}
	if e = xtest.Init(c); e != nil {
		c.Close()
		return nil, e
	}
	return xDevice{c, xproto.Setup(c).DefaultScreen(c).Root}, nil
}
func (d xDevice) close() { d.c.Close() }
func (d xDevice) position() (xy, error) {
	r, e := xproto.QueryPointer(d.c, d.root).Reply()
	if e != nil {
		return xy{}, e
	}
	return xy{int(r.RootX), int(r.RootY)}, nil
}
func (d xDevice) move(p xy, drag bool) error {
	return xtest.FakeInputChecked(d.c, xproto.MotionNotify, 0, 0, d.root, int16(p.X), int16(p.Y), 0).Check()
}
func (d xDevice) edge(key string, down bool) error {
	code := map[string]byte{"mouse-left": 1, "mouse-middle": 2, "mouse-right": 3}[key]
	kind := byte(xproto.ButtonPress)
	if code == 0 {
		kind = xproto.KeyPress
		setup := xproto.Setup(d.c)
		r, e := xproto.GetKeyboardMapping(d.c, setup.MinKeycode, byte(setup.MaxKeycode-setup.MinKeycode+1)).Reply()
		if e != nil {
			return e
		}
		for i, k := range r.Keysyms {
			if i%int(r.KeysymsPerKeycode) == 0 && k == xproto.Keysym(keyCodes[key][1]) {
				code = byte(setup.MinKeycode) + byte(i/int(r.KeysymsPerKeycode))
				break
			}
		}
		if code == 0 {
			return fmt.Errorf("key %s unavailable on this X11 layout", key)
		}
	}
	if !down {
		kind++
	}
	return xtest.FakeInputChecked(d.c, kind, code, 0, d.root, 0, 0, 0).Check()
}
