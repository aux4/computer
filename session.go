package main

import (
	"context"
	"crypto/rand"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net"
	"os"
	"os/exec"
	"path/filepath"
	"regexp"
	"strings"
	"syscall"
	"time"
)

var validSession = regexp.MustCompile("^[a-zA-Z0-9_-]{1,48}$")

type sessionReply struct {
	Control  bool        `json:"control,omitempty"`
	Reason   string      `json:"reason,omitempty"`
	Receipt  observation `json:"receipt,omitempty"`
	Name     string      `json:"name"`
	Target   target      `json:"target"`
	Sequence int64       `json:"sequence"`
	Paused   bool        `json:"paused"`
	View     observation `json:"state,omitempty"`
	Error    string      `json:"error,omitempty"`
	Sampled  *time.Time  `json:"sampled,omitempty"`
}
type endpoint struct {
	Port  int
	Token string
}

func sessionPath(name string) string { return filepath.Join(stateDir(), "sessions", name+".json") }
func sessionCall(name, op string) (sessionReply, error) {
	return sessionRequest(name, op, nil)
}
func sessionRequest(name, op string, input *controlRequest) (sessionReply, error) {
	var result sessionReply
	if !validSession.MatchString(name) {
		return result, fmt.Errorf("invalid session name")
	}
	data, e := os.ReadFile(sessionPath(name))
	if e != nil {
		return result, fmt.Errorf("session %s unavailable: %w", name, e)
	}
	var ep endpoint
	if json.Unmarshal(data, &ep) != nil || len(ep.Token) != 64 {
		return result, fmt.Errorf("invalid session descriptor")
	}
	c, e := net.DialTimeout("tcp", fmt.Sprintf("127.0.0.1:%d", ep.Port), time.Second)
	if e != nil {
		return result, e
	}
	defer c.Close()
	if input != nil {
		c.SetDeadline(time.Now().Add(70 * time.Second))
	} else {
		c.SetDeadline(time.Now().Add(2 * time.Second))
	}
	if e = json.NewEncoder(c).Encode([]any{ep.Token, op, input}); e != nil {
		return result, e
	}
	if e = json.NewDecoder(c).Decode(&result); e != nil {
		return result, e
	}
	if result.Error != "" {
		return result, fmt.Errorf("%s", result.Error)
	}
	return result, nil
}

func sessionCommand(op, provider string, f options) error {
	name := f["name"]
	if name == "" {
		name = "default"
	}
	if !validSession.MatchString(name) {
		return fmt.Errorf("use letters, numbers, _ or - in the session name")
	}
	switch op {
	case "list":
		entries, e := os.ReadDir(filepath.Dir(sessionPath(name)))
		if e != nil && !os.IsNotExist(e) {
			return e
		}
		sessions := []sessionReply{}
		for _, ent := range entries {
			if n, ok := strings.CutSuffix(ent.Name(), ".json"); ok {
				if s, e := sessionCall(n, "info"); e == nil && s.Target.Provider == provider {
					sessions = append(sessions, s)
				}
			}
		}
		printJSON(observation{"sessions": sessions})
		return nil
	case "start":
		t, e := observationTarget(provider, f)
		if e != nil {
			return e
		}
		interval, e := duration(f, "interval", 500*time.Millisecond)
		if e != nil {
			return e
		}
		if interval < 50*time.Millisecond {
			return fmt.Errorf("minimum session interval is 50ms")
		}
		ttl, e := duration(f, "timeout", 30*time.Minute)
		if e != nil {
			return e
		}
		if _, e = sessionCall(name, "info"); e == nil {
			return fmt.Errorf("session already running")
		}
		requireProvider(provider, true)
		dir := filepath.Dir(sessionPath(name))
		if e = os.MkdirAll(dir, 0700); e != nil {
			return e
		}
		// Stale descriptors are safe to reclaim only on a refused local connection.
		if _, e = os.Stat(sessionPath(name)); e == nil {
			if _, e = sessionCall(name, "info"); e == nil || !errors.Is(e, syscall.ECONNREFUSED) {
				return fmt.Errorf("session name in use")
			}
			if e = os.Remove(sessionPath(name)); e != nil {
				return e
			}
		}
		exe, e := os.Executable()
		if e != nil {
			return e
		}
		if f["control"] != "" && f["control"] != "true" && f["control"] != "false" {
			return fmt.Errorf("use --control true or false")
		}
		if f["control"] == "true" && (provider != defaultProvider() || t.Screen && t.App != "" || dryInput(provider)) {
			return fmt.Errorf("control requires the live local provider and an accessibility view for app scope")
		}
		cmd := exec.Command(exe, "observe-session", name, string(marshal(t)), interval.String(), ttl.String(), f["control"])
		detachProcess(cmd)
		if e = cmd.Start(); e != nil {
			return e
		}
		defer cmd.Process.Release()
		for i := 0; i < 200; i++ {
			s, e := sessionCall(name, "info")
			if e == nil {
				printJSON(s)
				return nil
			}
			if msg, err := os.ReadFile(sessionPath(name) + ".error"); err == nil {
				os.Remove(sessionPath(name) + ".error")
				return fmt.Errorf("%s", msg)
			}
			time.Sleep(25 * time.Millisecond)
		}
		cmd.Process.Kill()
		return fmt.Errorf("session failed to start")
	case "execute", "info", "snapshot", "pause", "resume", "stop":
		s, e := sessionCall(name, "info")
		if e != nil {
			return e
		}
		if s.Target.Provider != provider {
			return fmt.Errorf("session provider mismatch")
		}
		if op == "execute" {
			r, err := controlArgs(f)
			if err != nil {
				return err
			}
			s, e = sessionRequest(name, op, &r)
			if e != nil {
				return e
			}
		} else if op != "info" {
			s, e = sessionCall(name, op)
			if op == "snapshot" && e == nil && s.View == nil {
				return fmt.Errorf("session has no completed sample yet")
			}
			if e != nil {
				return e
			}
		}
		printJSON(s)
		return nil
	}
	return fmt.Errorf("unknown session operation %q", op)
}

// Control requests are opt-in, authenticated and serialized. The
// session descriptor contains a random capability, never desktop content.
func serveSession(args []string) error {
	if len(args) != 5 || !validSession.MatchString(args[0]) {
		return fmt.Errorf("invalid session arguments")
	}
	s := sessionReply{Name: args[0], Control: args[4] == "true"}
	if e := json.Unmarshal([]byte(args[1]), &s.Target); e != nil {
		return e
	}
	interval, e := time.ParseDuration(args[2])
	if e != nil || interval <= 0 {
		return fmt.Errorf("invalid interval")
	}
	ttl, e := time.ParseDuration(args[3])
	if e != nil {
		return e
	}
	ctx, shutdown := context.WithCancel(context.Background())
	defer shutdown()
	var events <-chan desktopEvent
	var device inputDevice
	if s.Control {
		device, e = openDevice()
		if e == nil {
			defer device.close()
			events, e = subscribe(ctx)
		}
		if e != nil {
			os.WriteFile(sessionPath(s.Name)+".error", []byte(e.Error()), 0600)
			return e
		}
	}
	if events != nil {
		defer func(ch <-chan desktopEvent) {
			shutdown()
			for range ch {
			}
		}(events)
	}
	listener, e := net.Listen("tcp", "127.0.0.1:0")
	if e != nil {
		return e
	}
	defer listener.Close()
	key := make([]byte, 32)
	if _, e = rand.Read(key); e != nil {
		return e
	}
	ep := endpoint{listener.Addr().(*net.TCPAddr).Port, hex.EncodeToString(key)}
	path := sessionPath(s.Name)
	file, e := os.OpenFile(path, os.O_WRONLY|os.O_CREATE|os.O_EXCL, 0600)
	if e != nil {
		return e
	}
	defer os.Remove(path)
	e = json.NewEncoder(file).Encode(ep)
	file.Close()
	if e != nil {
		return e
	}
	requests := make(chan net.Conn)
	go func() {
		for {
			c, err := listener.Accept()
			if err != nil {
				return
			}
			requests <- c
		}
	}()
	type sample struct {
		view       observation
		err        error
		generation int
	}
	samples := make(chan sample, 1)
	generation := 0
	next := time.NewTimer(0)
	end := time.NewTimer(ttl)
	var lastError string
	var lastEscape time.Time
	var cancel chan os.Signal
	var pending net.Conn
	type completed struct {
		result observation
		err    error
	}
	finished := make(chan completed, 1)
	pause := func(reason string) {
		generation++
		s.Paused = true
		s.Reason = reason
		s.View = nil
		s.Sampled = nil
		lastError = ""
		next.Stop()
		if cancel != nil {
			close(cancel)
			cancel = nil
		}
	}
	defer func() {
		if pending != nil {
			pause("stopping")
			<-finished
			pending.Close()
		}
	}()
	sampling := false
	// Let an in-flight private capture finish and remove its PNG before exit.
	defer func() {
		if sampling {
			<-samples
		}
	}()
	for {
		select {
		case ev, ok := <-events:
			if !ok || ev.kind == "monitor.lost" {
				pause("monitor disconnected")
				events = nil
				continue
			}
			if strings.HasPrefix(ev.kind, "mouse.") || ev.kind == "keyboard.input" {
				if !s.Paused {
					pause("physical input")
				}
				if ev.escape {
					if time.Since(lastEscape) < 600*time.Millisecond {
						s.Reason = "emergency stop"
						if err := emergencyStop(); err != nil {
							s.Reason = err.Error()
						}
					}
					lastEscape = time.Now()
				}
			} else if !s.Paused && !sampling {
				next.Reset(0)
			}
		case done := <-finished:
			reply := s
			reply.View = nil
			reply.Receipt = done.result
			if done.err != nil {
				reply.Error = done.err.Error()
			}
			entry := observation{"ts": nowTS(), "provider": s.Target.Provider, "command": "session execute", "session": s.Name, "result": "ok"}
			if done.err != nil {
				entry["result"] = "error"
			}
			appendActionLog(entry)
			json.NewEncoder(pending).Encode(reply)
			pending.Close()
			pending = nil
			cancel = nil
			if !s.Paused {
				next.Reset(0)
			}
		case <-end.C:
			pause("expired")
			return nil
		case <-next.C:
			if !s.Paused && !sampling && pending == nil {
				sampling = true
				go func(t target, g int) { v, e := t.read(8 * time.Second); samples <- sample{v, e, g} }(s.Target, generation)
			}
		case res := <-samples:
			sampling = false
			if res.generation == generation {
				s.View = res.view
				lastError = ""
				if res.err != nil {
					lastError = res.err.Error()
				} else {
					s.Sequence++
					now := time.Now().UTC()
					s.Sampled = &now
				}
			}
			if !s.Paused && pending == nil {
				// A sample started before an action or pause cannot satisfy the freshness requirement.
				if res.generation != generation {
					next.Reset(0)
				} else {
					next.Reset(interval)
				}
			}
		case c := <-requests:
			c.SetDeadline(time.Now().Add(time.Second))
			var req []json.RawMessage
			var token, op string
			if json.NewDecoder(io.LimitReader(c, 8192)).Decode(&req) != nil || len(req) != 3 || json.Unmarshal(req[0], &token) != nil || token != ep.Token || json.Unmarshal(req[1], &op) != nil {
				c.Close()
				continue
			}
			var problem string
			switch op {
			case "pause", "stop":
				pause(op)
			case "resume":
				if s.Control && (events == nil || stopReason() != "") {
					problem = "restore monitoring and clear the stop switch before resuming"
				} else if s.Paused {
					s.Paused = false
					s.Reason = ""
					next.Reset(0)
				}
			case "execute":
				var r controlRequest
				switch {
				case !s.Control:
					problem = "session started without --control true"
				case pending != nil:
					problem = "session busy"
				case s.Paused || s.View == nil:
					problem = "session paused or awaiting a fresh observation"
				case json.Unmarshal(req[2], &r) != nil || r.validate() != nil:
					problem = "invalid control request"
				default:
					generation++
					s.View = nil
					s.Sampled = nil
					pending = c
					cancel = make(chan os.Signal)
					c.SetDeadline(time.Now().Add(68 * time.Second))
					go func(t target, ch <-chan os.Signal) {
						v, err := controlInput(device, t, r, ch)
						finished <- completed{v, err}
					}(s.Target, cancel)
					continue
				}
			}
			reply := s
			reply.Error = problem
			if op != "snapshot" {
				reply.View = nil
			} else if s.Paused {
				reply.Error = "session paused"
			} else {
				reply.Error = lastError
			}
			json.NewEncoder(c).Encode(reply)
			c.Close()
			if op == "stop" {
				return nil
			}
		}
	}
}
