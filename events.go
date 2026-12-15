package main

import (
	"context"
	"fmt"
	"strconv"
	"time"
)

// Only event classes leave the native monitor. No character data is recorded.
type desktopEvent struct {
	kind   string
	escape bool
}
type monitor struct {
	events chan desktopEvent
	ready  chan error
}

func (m monitor) send(kind string, escape bool) {
	select {
	case m.events <- desktopEvent{kind, escape}:
	default:
	}
}
func subscribe(ctx context.Context) (<-chan desktopEvent, error) {
	m := monitor{make(chan desktopEvent, 64), make(chan error, 1)}
	go func() { defer close(m.events); m.listen(ctx) }()
	select {
	case e := <-m.ready:
		return m.events, e
	case <-time.After(4 * time.Second):
		return nil, fmt.Errorf("native monitor startup timeout")
	}
}
func watchEvents(f options) error {
	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()
	timeout, e := duration(f, "timeout", 0)
	if e != nil {
		return e
	}
	count := 0
	if f["limit"] != "" {
		count, e = strconv.Atoi(f["limit"])
		if e != nil || count <= 0 {
			return fmt.Errorf("invalid limit")
		}
	}
	events, e := subscribe(ctx)
	if e != nil {
		return e
	}
	defer func() {
		cancel()
		for range events {
		}
	}()
	var done <-chan time.Time
	if timeout > 0 {
		done = time.After(timeout)
	}
	for {
		select {
		case <-done:
			return nil
		case event, ok := <-events:
			if !ok {
				return fmt.Errorf("native monitor disconnected")
			}
			printJSON(observation{"event": event.kind, "ts": nowTS()})
			count--
			if count == 0 {
				return nil
			}
		}
	}
}
