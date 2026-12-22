package main

import (
	"context"
	"net/http"
	"path/filepath"
	"testing"
	"time"
)

func TestLeaseStartupAndHandoff(t *testing.T) {
	var a activityState
	start := time.Now()
	// Edge may exit immediately; its PID is deliberately not part of the lease.
	if connected, reason := a.check(start, start.Add(15*time.Second)); connected || reason != "" {
		t.Fatal("premature shutdown during launch")
	}
	if _, reason := a.check(start, start.Add(startupGrace)); reason != "startup timeout" {
		t.Fatalf("unexpected startup timeout: %q", reason)
	}
	a.touch(start.Add(40 * time.Second))
	if connected, reason := a.check(start, start.Add(2*time.Minute)); !connected || reason != "" {
		t.Fatal("server stopped despite authenticated UI")
	}
	a.closeHint(start.Add(3 * time.Minute))
	if _, reason := a.check(start, start.Add(3*time.Minute+closeGrace/2)); reason != "" {
		t.Fatal("no reload grace")
	}
	a.touch(start.Add(3*time.Minute + closeGrace/2))
	if _, reason := a.check(start, start.Add(4*time.Minute)); reason != "" {
		t.Fatal("reloaded UI did not cancel shutdown")
	}
	a.closeHint(start.Add(5 * time.Minute))
	if _, reason := a.check(start, start.Add(5*time.Minute+closeGrace)); reason != "window closed" {
		t.Fatal("close hint didn't expire")
	}
	a.touch(start.Add(6 * time.Minute))
	if _, reason := a.check(start, start.Add(6*time.Minute+idleGrace)); reason != "no UI activity" {
		t.Fatal("inactive session didn't expire")
	}
}
func TestReadinessAndHeartbeat(t *testing.T) {
	a, s, l, e := start(filepath.Join(t.TempDir(), "settings.json"))
	if e != nil {
		t.Fatal(e)
	}
	defer s.Close()
	go s.Serve(l)
	ctx, cancel := context.WithTimeout(context.Background(), 3*time.Second)
	defer cancel()
	if e = waitReady(ctx, a); e != nil {
		t.Fatal(e)
	}
	if connected, _ := a.activity.check(time.Now(), time.Now()); connected {
		t.Fatal("readiness probe falsely opened lease")
	}
	req, _ := http.NewRequest(http.MethodGet, a.origin+"/api/heartbeat", nil)
	resp, e := http.DefaultClient.Do(req)
	if e != nil {
		t.Fatal(e)
	}
	resp.Body.Close()
	if resp.StatusCode != 403 {
		t.Fatal("unauthenticated heartbeat accepted")
	}
	if connected, _ := a.activity.check(time.Now(), time.Now()); connected {
		t.Fatal("unauthorized request extended lease")
	}
	req, _ = http.NewRequest(http.MethodGet, a.origin+"/api/heartbeat", nil)
	req.Header.Set("X-BinTag-Token", a.token)
	resp, e = http.DefaultClient.Do(req)
	if e != nil {
		t.Fatal(e)
	}
	resp.Body.Close()
	if resp.StatusCode != 200 {
		t.Fatalf("heartbeat returned %d", resp.StatusCode)
	}
	if connected, _ := a.activity.check(time.Now(), time.Now()); !connected {
		t.Fatal("authenticated heartbeat did not open lease")
	}
}

func TestNativeWindowLease(t *testing.T) {
	var lease windowLease
	now := time.Now()
	if tracked, closed := lease.observe(now, false); tracked || closed {
		t.Fatal("tracked before window appeared")
	}
	if tracked, closed := lease.observe(now, true); !tracked || closed {
		t.Fatal("window not tracked")
	}
	if _, closed := lease.observe(now.Add(time.Second), false); closed {
		t.Fatal("closed without grace")
	}
	if _, closed := lease.observe(now.Add(2*time.Second), true); closed {
		t.Fatal("window recreation treated as closure")
	}
	if _, closed := lease.observe(now.Add(3*time.Second), false); closed {
		t.Fatal("shutdown before grace")
	}
	if _, closed := lease.observe(now.Add(3*time.Second+windowCloseGrace), false); !closed {
		t.Fatal("window close not detected")
	}
}
