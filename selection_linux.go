package main

import (
	"github.com/jezek/xgb"
	"github.com/jezek/xgb/xproto"
)

func clearSelection() ([]byte, error) {
	c, e := xgb.NewConn()
	if e != nil {
		return nil, e
	}
	defer c.Close()
	a, e := xproto.InternAtom(c, false, 9, "CLIPBOARD").Reply()
	if e != nil {
		return nil, e
	}
	return nil, xproto.SetSelectionOwnerChecked(c, 0, a.Atom, xproto.TimeCurrentTime).Check()
}
