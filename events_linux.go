package main

import (
	"bufio"
	"context"
	"fmt"
	"github.com/jezek/xgb"
	"github.com/jezek/xgb/xproto"
	"os/exec"
	"regexp"
	"strings"
	"syscall"
	"time"
)

func (m monitor) listen(ctx context.Context) {
	c, e := xgb.NewConn()
	if e != nil {
		m.ready <- e
		return
	}
	defer c.Close()
	root := xproto.Setup(c).DefaultScreen(c).Root
	if e = xproto.ChangeWindowAttributesChecked(c, root, xproto.CwEventMask, []uint32{xproto.EventMaskSubstructureNotify | xproto.EventMaskPropertyChange}).Check(); e != nil {
		m.ready <- e
		return
	}
	ids, e := exec.CommandContext(ctx, "xinput", "list", "--short").Output()
	if e != nil {
		m.ready <- fmt.Errorf("X11 takeover requires xinput: %w", e)
		return
	}
	ignore := map[string]bool{}
	for _, id := range regexp.MustCompile("XTEST[^\n]*id=([0-9]+)").FindAllStringSubmatch(string(ids), -1) {
		ignore[id[1]] = true
	}
	if len(ignore) == 0 {
		m.ready <- fmt.Errorf("cannot identify virtual XTEST devices")
		return
	}
	cmd := exec.CommandContext(ctx, "stdbuf", "-oL", "xinput", "test-xi2", "--root")
	cmd.SysProcAttr = &syscall.SysProcAttr{Pdeathsig: syscall.SIGKILL}
	pipe, e := cmd.StdoutPipe()
	if e == nil {
		e = cmd.Start()
	}
	if e != nil {
		m.ready <- e
		return
	}
	defer cmd.Wait()
	defer cmd.Process.Kill()
	go func() { <-ctx.Done(); c.Close() }()
	// Deliver root changes through a separate channel so the input scanner owns
	// neither the X connection nor the public event queue.
	windows := make(chan string, 8)
	go func() {
		for {
			ev, _ := c.WaitForEvent()
			if ev == nil {
				return
			}
			kind := ""
			switch ev.(type) {
			case xproto.MapNotifyEvent:
				kind = "window.opened"
			case xproto.UnmapNotifyEvent:
				kind = "window.closed"
			case xproto.ConfigureNotifyEvent:
				kind = "window.changed"
			case xproto.PropertyNotifyEvent:
				kind = "desktop.changed"
			}
			if kind != "" {
				select {
				case windows <- kind:
				default:
				}
			}
		}
	}()
	inputs := make(chan desktopEvent, 32)
	go func() {
		defer close(inputs)
		scan := bufio.NewScanner(pipe)
		var kind string
		source := regexp.MustCompile(`\(([0-9]+)\)`)
		for scan.Scan() {
			line := strings.TrimSpace(scan.Text())
			if strings.HasPrefix(line, "EVENT type") {
				kind = ""
				switch {
				case strings.Contains(line, "(RawKeyPress)"):
					kind = "keyboard.input"
				case strings.Contains(line, "(RawButtonPress)"):
					kind = "mouse.button"
				case strings.Contains(line, "(RawMotion)"):
					kind = "mouse.move"
				}
				continue
			}
			if kind == "" {
				continue
			}
			if strings.HasPrefix(line, "device:") {
				id := source.FindStringSubmatch(line)
				if len(id) != 2 || ignore[id[1]] {
					kind = ""
				}
			}
			if strings.HasPrefix(line, "detail:") && kind != "" {
				select {
				case inputs <- desktopEvent{kind, kind == "keyboard.input" && strings.TrimSpace(strings.TrimPrefix(line, "detail:")) == "9"}:
				case <-ctx.Done():
					return
				}
				kind = ""
			}
		}
	}()
	select {
	case first, ok := <-inputs:
		if !ok {
			m.ready <- fmt.Errorf("XInput2 unavailable or in use")
			return
		}
		m.send(first.kind, first.escape)
	case <-time.After(100 * time.Millisecond):
	}
	m.ready <- nil
	for {
		select {
		case <-ctx.Done():
			return
		case kind := <-windows:
			m.send(kind, false)
		case v, ok := <-inputs:
			if !ok {
				return
			}
			m.send(v.kind, v.escape)
		}
	}
}
