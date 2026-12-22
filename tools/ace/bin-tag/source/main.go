package main

import (
	"bytes"
	"context"
	"crypto/rand"
	"crypto/subtle"
	_ "embed"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net"
	"net/http"
	"net/netip"
	"os"
	"path/filepath"
	"strings"
	"sync"
	"time"
)

//go:embed index.html
var html string

type settings struct {
	IP      string          `json:"ip"`
	Profile json.RawMessage `json:"profile,omitempty"`
}
type printRequest struct {
	IP     string `json:"ip"`
	Width  int    `json:"width"`
	Height int    `json:"height"`
	Copies int    `json:"copies"`
	Hex    string `json:"hex"`
}
type app struct {
	origin, host, token, configPath string
	dial                            func(context.Context, string, string) (net.Conn, error)
	mu                              sync.Mutex
	jobs                            sync.Mutex
	activity                        activityState
}

func validIP(s string) (string, error) {
	a, e := netip.ParseAddr(strings.TrimSpace(s))
	if e != nil || !a.Is4() || !a.IsGlobalUnicast() && !a.IsLinkLocalUnicast() || a.IsLoopback() {
		return "", errors.New("Enter a valid network IPv4 address, such as 192.168.1.45.")
	}
	return a.String(), nil
}
func makeZPL(p printRequest) ([]byte, error) {
	// 8 dots/mm, supported media limits and bounded batch size.
	if p.Width < 102 || p.Width > 576 || p.Height < 102 || p.Height > 1220 || p.Copies < 1 || p.Copies > 500 {
		return nil, errors.New("Invalid label size or copy count.")
	}
	row := (p.Width + 7) / 8
	count := row * p.Height
	if len(p.Hex) != 2*count {
		return nil, errors.New("Raster length does not match label dimensions.")
	}
	raw, e := hex.DecodeString(p.Hex)
	if e != nil {
		return nil, errors.New("Invalid raster data.")
	}
	// Pad bits beyond the declared print width must be white.
	if rem := p.Width % 8; rem != 0 {
		mask := byte((1 << (8 - rem)) - 1)
		for i := row - 1; i < len(raw); i += row {
			raw[i] &= ^mask
		}
	}
	return []byte(fmt.Sprintf("^XA\n^PW%d\n^LL%d\n^LH0,0\n^FO0,0^GFA,%d,%d,%d,%s^FS\n^PQ%d\n^XZ\n", p.Width, p.Height, count, count, row, strings.ToUpper(hex.EncodeToString(raw)), p.Copies)), nil
}
func respond(w http.ResponseWriter, code int, v any) {
	w.Header().Set("Content-Type", "application/json; charset=utf-8")
	w.WriteHeader(code)
	_ = json.NewEncoder(w).Encode(v)
}
func fail(w http.ResponseWriter, code int, e error) {
	respond(w, code, map[string]string{"error": e.Error()})
}
func decode(w http.ResponseWriter, r *http.Request, dst any) error {
	if !strings.HasPrefix(r.Header.Get("Content-Type"), "application/json") {
		return errors.New("Expected JSON request.")
	}
	r.Body = http.MaxBytesReader(w, r.Body, 250000)
	dec := json.NewDecoder(r.Body)
	dec.DisallowUnknownFields()
	if err := dec.Decode(dst); err != nil {
		return errors.New("Invalid request: " + err.Error())
	}
	if err := dec.Decode(new(any)); err != io.EOF {
		return errors.New("Unexpected data after JSON request.")
	}
	return nil
}
func (a *app) load() (settings, error) {
	a.mu.Lock()
	defer a.mu.Unlock()
	var s settings
	b, e := os.ReadFile(a.configPath)
	if os.IsNotExist(e) {
		return s, nil
	}
	if e != nil {
		return s, e
	}
	if len(b) > 250000 {
		return s, errors.New("Saved settings file is too large.")
	}
	e = json.Unmarshal(b, &s)
	return s, e
}
func (a *app) save(s settings) error {
	a.mu.Lock()
	defer a.mu.Unlock()
	if s.IP != "" {
		ip, e := validIP(s.IP)
		if e != nil {
			return e
		}
		s.IP = ip
	}
	if len(s.Profile) > 150000 {
		return errors.New("Layout profile is too large.")
	}
	if len(s.Profile) > 0 && !json.Valid(s.Profile) {
		return errors.New("Invalid layout profile.")
	}
	b, e := json.MarshalIndent(s, "", "  ")
	if e != nil {
		return e
	}
	if e = os.MkdirAll(filepath.Dir(a.configPath), 0700); e != nil {
		return e
	}
	f, e := os.CreateTemp(filepath.Dir(a.configPath), "settings-*.tmp")
	if e != nil {
		return e
	}
	name := f.Name()
	defer os.Remove(name)
	if _, e = f.Write(b); e != nil {
		f.Close()
		return e
	}
	if e = f.Close(); e != nil {
		return e
	}
	return os.Rename(name, a.configPath)
}
func (a *app) connect(ctx context.Context, ip string) (net.Conn, error) {
	ip, e := validIP(ip)
	if e != nil {
		return nil, e
	}
	ctx, cancel := context.WithTimeout(ctx, 4*time.Second)
	defer cancel()
	conn, e := a.dial(ctx, "tcp", net.JoinHostPort(ip, "9100"))
	if e != nil {
		return nil, fmt.Errorf("Cannot connect to %s:9100. Verify the IP, printer power, and network access: %w", ip, e)
	}
	return conn, nil
}

// The port is a non-secret, per-instance window marker, not the authentication token.
func (a *app) windowID() string {
	_, port, _ := net.SplitHostPort(a.host)
	return port
}

func (a *app) handle(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Cache-Control", "no-store")
	w.Header().Set("X-Content-Type-Options", "nosniff")
	w.Header().Set("Referrer-Policy", "no-referrer")
	w.Header().Set("X-Frame-Options", "DENY")
	w.Header().Set("Content-Security-Policy", "default-src 'none'; script-src 'unsafe-inline'; style-src 'unsafe-inline'; font-src data:; img-src data: blob:; connect-src 'self'; base-uri 'none'; frame-ancestors 'none'; form-action 'none'")
	if r.Host != a.host {
		http.Error(w, "Invalid host.", http.StatusForbidden)
		return
	}
	if r.URL.Path == "/"+a.token+"/" && r.Method == "GET" {
		w.Header().Set("Content-Type", "text/html; charset=utf-8")
		_, _ = io.WriteString(w, strings.NewReplacer("__BIN_TAG_TOKEN__", a.token, "__BIN_TAG_WINDOW__", a.windowID()).Replace(html))
		return
	}
	if !strings.HasPrefix(r.URL.Path, "/api/") {
		http.NotFound(w, r)
		return
	}
	if subtle.ConstantTimeCompare([]byte(r.Header.Get("X-BinTag-Token")), []byte(a.token)) != 1 {
		fail(w, 403, errors.New("Unauthorized session."))
		return
	}
	if origin := r.Header.Get("Origin"); origin != "" && origin != a.origin {
		fail(w, 403, errors.New("Untrusted origin."))
		return
	}
	if r.Method == "POST" && r.Header.Get("Origin") != a.origin {
		fail(w, 403, errors.New("Origin required."))
		return
	}
	if r.URL.Path == "/api/closing" {
		if r.Method != "POST" {
			fail(w, 405, errors.New("Method not allowed."))
			return
		}
		var empty struct{}
		if e := decode(w, r, &empty); e != nil {
			fail(w, 400, e)
			return
		}
		a.activity.closeHint(time.Now())
		respond(w, 200, map[string]bool{"ok": true})
		return
	}
	// Only requests with the correct token and origin can extend UI lifetime.
	a.activity.touch(time.Now())
	switch r.URL.Path {
	case "/api/heartbeat":
		if r.Method != "GET" {
			break
		}
		respond(w, 200, map[string]bool{"ok": true})
		return
	case "/api/settings":
		if r.Method == "GET" {
			s, e := a.load()
			if e != nil {
				fail(w, 500, e)
				return
			}
			respond(w, 200, s)
			return
		}
		if r.Method != "POST" {
			break
		}
		var s settings
		if e := decode(w, r, &s); e != nil {
			fail(w, 400, e)
			return
		}
		if e := a.save(s); e != nil {
			fail(w, 400, e)
			return
		}
		respond(w, 200, map[string]bool{"ok": true})
		return
	case "/api/test":
		if r.Method != "POST" {
			break
		}
		var p struct {
			IP string `json:"ip"`
		}
		if e := decode(w, r, &p); e != nil {
			fail(w, 400, e)
			return
		}
		conn, e := a.connect(r.Context(), p.IP)
		if e != nil {
			fail(w, 502, e)
			return
		}
		_ = conn.Close()
		respond(w, 200, map[string]bool{"ok": true})
		return
	case "/api/print":
		if r.Method != "POST" {
			break
		}
		var p printRequest
		if e := decode(w, r, &p); e != nil {
			fail(w, 400, e)
			return
		}
		b, e := makeZPL(p)
		if e != nil {
			fail(w, 400, e)
			return
		}
		if !a.jobs.TryLock() {
			fail(w, 409, errors.New("A print job is already in progress."))
			return
		}
		defer a.jobs.Unlock()
		conn, e := a.connect(r.Context(), p.IP)
		if e != nil {
			fail(w, 502, e)
			return
		}
		defer conn.Close()
		_ = conn.SetWriteDeadline(time.Now().Add(8 * time.Second))
		n, e := io.Copy(conn, bytes.NewReader(b))
		if e != nil || n != int64(len(b)) {
			fail(w, 502, errors.New("The print transmission was interrupted. Check the printer before retrying to avoid duplicates."))
			return
		}
		if tcp, ok := conn.(*net.TCPConn); ok {
			_ = tcp.CloseWrite()
		}
		respond(w, 200, map[string]any{"ok": true, "bytes": n})
		return
	default:
		http.NotFound(w, r)
		return
	}
	fail(w, 405, errors.New("Method not allowed."))
}
func start(configPath string) (*app, *http.Server, net.Listener, error) {
	l, e := net.Listen("tcp4", "127.0.0.1:0")
	if e != nil {
		return nil, nil, nil, e
	}
	token := make([]byte, 24)
	if _, e = rand.Read(token); e != nil {
		l.Close()
		return nil, nil, nil, e
	}
	host := l.Addr().String()
	a := &app{origin: "http://" + host, host: host, token: hex.EncodeToString(token), configPath: configPath, dial: (&net.Dialer{}).DialContext}
	srv := &http.Server{Handler: http.HandlerFunc(a.handle), ReadHeaderTimeout: 5 * time.Second, ReadTimeout: 10 * time.Second, WriteTimeout: 20 * time.Second, IdleTimeout: 30 * time.Second, MaxHeaderBytes: 8192}
	return a, srv, l, nil
}
