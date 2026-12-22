package main

import (
	"context"
	"errors"
	"fmt"
	"io"
	"net/http"
	neturl "net/url"
	"sync"
	"time"
)

// Browser launcher processes may exit or hand off to a different process while
// the UI is still opening. The authenticated page, not its launcher PID,
// determines the lifetime of the local backend.
const (
	startupGrace = 2 * time.Minute
	closeGrace   = 4 * time.Second
	idleGrace    = 2 * time.Minute
)

// A tracked native window is authoritative; its disappearance must be
// observed continuously to avoid exiting during a transient window recreation.
const windowCloseGrace = 2 * time.Second

type windowLease struct {
	seen         bool
	missingSince time.Time
}

func (w *windowLease) observe(now time.Time, present bool) (tracked, closed bool) {
	if present {
		w.seen = true
		w.missingSince = time.Time{}
	} else if w.seen && w.missingSince.IsZero() {
		w.missingSince = now
	}
	return w.seen, w.seen && !w.missingSince.IsZero() && now.Sub(w.missingSince) >= windowCloseGrace
}

type activityState struct {
	mu            sync.Mutex
	last, closing time.Time
}

func (a *activityState) touch(now time.Time) {
	a.mu.Lock()
	defer a.mu.Unlock()
	a.last = now
	a.closing = time.Time{}
}
func (a *activityState) closeHint(now time.Time) {
	a.mu.Lock()
	defer a.mu.Unlock()
	// A close hint alone is not proof the page ever successfully connected.
	if !a.last.IsZero() {
		a.closing = now
	}
}
func (a *activityState) check(started, now time.Time) (connected bool, reason string) {
	a.mu.Lock()
	defer a.mu.Unlock()
	if a.last.IsZero() {
		if now.Sub(started) >= startupGrace {
			return false, "startup timeout"
		}
		return false, ""
	}
	if !a.closing.IsZero() {
		if now.Sub(a.closing) >= closeGrace {
			return true, "window closed"
		}
		return true, ""
	}
	if now.Sub(a.last) >= idleGrace {
		return true, "no UI activity"
	}
	return true, ""
}
func waitReady(ctx context.Context, a *app) error {
	// Disable proxy use specifically for this in-process readiness request.
	transport := &http.Transport{Proxy: nil, DisableKeepAlives: true}
	defer transport.CloseIdleConnections()
	client := &http.Client{Transport: transport, Timeout: time.Second}
	url := a.origin + "/" + a.token + "/"
	var last error
	for {
		req, e := http.NewRequestWithContext(ctx, http.MethodGet, url, nil)
		if e != nil {
			return e
		}
		resp, e := client.Do(req)
		if e == nil {
			_, e = io.Copy(io.Discard, resp.Body)
			resp.Body.Close()
			if resp.StatusCode == 200 && e == nil {
				return nil
			}
			last = fmt.Errorf("local readiness HTTP status %d: %v", resp.StatusCode, e)
		} else {
			var ue *neturl.Error
			if errors.As(e, &ue) {
				last = ue.Err
			} else {
				last = e
			}
		}
		select {
		case <-ctx.Done():
			return fmt.Errorf("local backend did not become ready: %w", errors.Join(ctx.Err(), last))
		case <-time.After(100 * time.Millisecond):
		}
	}
}
