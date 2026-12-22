package main

import (
	"bytes"
	"context"
	"encoding/json"
	"io"
	"net"
	"net/http"
	"net/http/httptest"
	"path/filepath"
	"strings"
	"testing"
	"time"
)

func TestZPL(t *testing.T) {
	p := printRequest{Width: 400, Height: 232, Copies: 1, Hex: strings.Repeat("00", 11600)}
	b, e := makeZPL(p)
	if e != nil {
		t.Fatal(e)
	}
	for _, s := range []string{"^PW400", "^LL232", "^GFA,11600,11600,50,", "^PQ1", "^XZ"} {
		if !bytes.Contains(b, []byte(s)) {
			t.Fatal(s)
		}
	}
	p.Hex += "00"
	if _, e = makeZPL(p); e == nil {
		t.Fatal("invalid raster accepted")
	}
}
func TestNativeHTTP(t *testing.T) {
	a, s, l, e := start(filepath.Join(t.TempDir(), "settings.json"))
	if e != nil {
		t.Fatal(e)
	}
	defer s.Close()
	defer l.Close()
	h := http.HandlerFunc(a.handle)
	// Fake printer accepts real TCP and captures byte-for-byte ZPL.
	printer, e := net.Listen("tcp4", "127.0.0.1:0")
	if e != nil {
		t.Fatal(e)
	}
	defer printer.Close()
	got := make(chan []byte, 1)
	go func() {
		c, e := printer.Accept()
		if e != nil {
			return
		}
		defer c.Close()
		c.SetDeadline(time.Now().Add(5 * time.Second))
		b, _ := io.ReadAll(c)
		got <- b
	}()
	a.dial = func(ctx context.Context, network, address string) (net.Conn, error) {
		if address != "192.168.1.45:9100" {
			t.Errorf("wrong address: %s", address)
		}
		return (&net.Dialer{}).DialContext(ctx, network, printer.Addr().String())
	}
	request := func(method, path string, v any, auth bool, origin string) *httptest.ResponseRecorder {
		var body io.Reader
		if v != nil {
			b, _ := json.Marshal(v)
			body = bytes.NewReader(b)
		}
		r := httptest.NewRequest(method, a.origin+path, body)
		if auth {
			r.Header.Set("X-BinTag-Token", a.token)
		}
		if origin != "" {
			r.Header.Set("Origin", origin)
		}
		if method == "POST" {
			r.Header.Set("Content-Type", "application/json")
		}
		w := httptest.NewRecorder()
		h.ServeHTTP(w, r)
		return w
	}
	if w := request("GET", "/"+a.token+"/", nil, false, ""); w.Code != 200 || !strings.Contains(w.Body.String(), a.token) || strings.Contains(w.Body.String(), "__BIN_TAG_TOKEN__") {
		t.Fatal("page failed")
	}
	p := printRequest{IP: "192.168.1.45", Width: 400, Height: 232, Copies: 1, Hex: strings.Repeat("ff", 11600)}
	if w := request("POST", "/api/print", p, false, a.origin); w.Code != 403 {
		t.Fatal("unauthenticated print accepted")
	}
	if w := request("POST", "/api/print", p, true, "http://untrusted"); w.Code != 403 {
		t.Fatal("wrong origin accepted")
	}
	if w := request("POST", "/api/settings", settings{IP: p.IP, Profile: json.RawMessage(`{"version":2}`)}, true, a.origin); w.Code != 200 {
		t.Fatal(w.Body.String())
	}
	if w := request("GET", "/api/settings", nil, true, ""); w.Code != 200 || !strings.Contains(w.Body.String(), p.IP) {
		t.Fatal("settings not saved")
	}
	if w := request("POST", "/api/print", p, true, a.origin); w.Code != 200 {
		t.Fatal(w.Body.String())
	}
	want, _ := makeZPL(p)
	select {
	case b := <-got:
		if !bytes.Equal(b, want) {
			t.Fatal("transmitted bytes differ")
		}
	case <-time.After(5 * time.Second):
		t.Fatal("no printer data")
	}
}
