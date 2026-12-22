//go:build windows

package main

import (
	"context"
	"errors"
	"fmt"
	"log"
	"net/http"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"syscall"
	"time"
	"unsafe"
)

func message(text string) {
	title, _ := syscall.UTF16PtrFromString("Bin Tag")
	msg, _ := syscall.UTF16PtrFromString(text)
	_, _, _ = syscall.NewLazyDLL("user32.dll").NewProc("MessageBoxW").Call(0, uintptr(unsafe.Pointer(msg)), uintptr(unsafe.Pointer(title)), 0x10)
}
func findEdge() string {
	for _, base := range []string{os.Getenv("ProgramFiles(x86)"), os.Getenv("ProgramFiles"), os.Getenv("LOCALAPPDATA")} {
		if base == "" {
			continue
		}
		p := filepath.Join(base, "Microsoft", "Edge", "Application", "msedge.exe")
		if f, e := os.Stat(p); e == nil && !f.IsDir() {
			return p
		}
	}
	if p, e := exec.LookPath("msedge.exe"); e == nil {
		return p
	}
	return ""
}

// Locate only this session's Edge app window, even after browser process
// handoff. The marker is the local port, and never the session token.
// EnumWindows calls the callback synchronously; this search runs on the
// launcher goroutine only.
var (
	user32               = syscall.NewLazyDLL("user32.dll")
	enumWindows          = user32.NewProc("EnumWindows")
	getWindowText        = user32.NewProc("GetWindowTextW")
	getWindowPID         = user32.NewProc("GetWindowThreadProcessId")
	isWindowVisible      = user32.NewProc("IsWindowVisible")
	isWindow             = user32.NewProc("IsWindow")
	windowSearchTitle    string
	windowSearchResult   uintptr
	windowSearchCallback = syscall.NewCallback(func(hwnd, _ uintptr) uintptr {
		visible, _, _ := isWindowVisible.Call(hwnd)
		if visible == 0 {
			return 1
		}
		var title [512]uint16
		n, _, _ := getWindowText.Call(hwnd, uintptr(unsafe.Pointer(&title[0])), uintptr(len(title)))
		if n != 0 && (syscall.UTF16ToString(title[:]) == windowSearchTitle || strings.HasPrefix(syscall.UTF16ToString(title[:]), windowSearchTitle+" ")) {
			windowSearchResult = hwnd
			return 0
		}
		return 1
	})
)

func windowPID(hwnd uintptr) uint32 {
	var pid uint32
	_, _, _ = getWindowPID.Call(hwnd, uintptr(unsafe.Pointer(&pid)))
	return pid
}

type nativeWindow struct {
	hwnd uintptr
	pid  uint32
}

func (w *nativeWindow) present(marker string) bool {
	if w.hwnd != 0 {
		exists, _, _ := isWindow.Call(w.hwnd)
		visible, _, _ := isWindowVisible.Call(w.hwnd)
		if exists != 0 && visible != 0 && windowPID(w.hwnd) == w.pid {
			return true
		}
	}
	windowSearchTitle = "Bin Tag · Store Tools · " + marker
	windowSearchResult = 0
	_, _, _ = enumWindows.Call(windowSearchCallback, 0)
	w.hwnd = windowSearchResult
	w.pid = windowPID(w.hwnd)
	return w.hwnd != 0 && w.pid != 0
}
func main() {
	local := os.Getenv("LOCALAPPDATA")
	if local == "" {
		message("LOCALAPPDATA is unavailable.")
		return
	}
	root := filepath.Join(local, "StoreTools", "BinTag")
	if e := os.MkdirAll(root, 0700); e != nil {
		message(e.Error())
		return
	}
	logPath := filepath.Join(root, "launch.log")
	// Log only lifecycle and errors, never the session URL/token, IP, or label data.
	logger := log.New(os.Stderr, "", log.LstdFlags)
	if info, e := os.Stat(logPath); e == nil && info.Size() > 1024*1024 {
		_ = os.Rename(logPath, logPath+".old")
	}
	if f, e := os.OpenFile(logPath, os.O_WRONLY|os.O_CREATE|os.O_APPEND, 0600); e == nil {
		defer f.Close()
		logger.SetOutput(f)
	}
	logger.Printf("v1.9.1 start PID %d", os.Getpid())
	report := func(text string) { logger.Print(text); message(text + "\n\nDiagnostics: " + logPath) }
	edge := findEdge()
	if edge == "" {
		report("Microsoft Edge is required for the application window. Install or repair Edge and try again.")
		return
	}
	a, srv, l, e := start(filepath.Join(root, "settings.json"))
	if e != nil {
		report("Unable to open local backend: " + e.Error())
		return
	}
	defer func() {
		ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
		defer cancel()
		_ = srv.Shutdown(ctx)
		_ = srv.Close()
		logger.Print("Local backend stopped")
	}()
	serveDone := make(chan error, 1)
	go func() { serveDone <- srv.Serve(l) }()
	ctx, cancel := context.WithTimeout(context.Background(), 8*time.Second)
	e = waitReady(ctx, a)
	cancel()
	if e != nil {
		report("Local backend readiness check failed: " + e.Error())
		return
	}
	logger.Print("Local backend ready")
	profile, e := os.MkdirTemp(root, "window-")
	if e != nil {
		report("Unable to create application window profile: " + e.Error())
		return
	}
	defer func() {
		for i := 0; i < 3; i++ {
			if os.RemoveAll(profile) == nil {
				return
			}
			time.Sleep(300 * time.Millisecond)
		}
	}()
	// Edge may hand the window to another process and exit. Never close the
	// backend based on cmd.Wait() alone. An authenticated page controls its lease.
	cmd := exec.Command(edge, "--app="+a.origin+"/"+a.token+"/", "--user-data-dir="+profile, "--no-first-run", "--no-default-browser-check", "--disable-background-mode", "--window-size=1180,820")
	if e = cmd.Start(); e != nil {
		report("Unable to start the application window: " + e.Error())
		return
	}
	logger.Printf("Edge launcher started PID %d", cmd.Process.Pid)
	edgeDone := make(chan error, 1)
	go func() { edgeDone <- cmd.Wait() }()
	started := time.Now()
	tick := time.NewTicker(time.Second)
	defer tick.Stop()
	announced := false
	var window nativeWindow
	var lease windowLease
	for {
		select {
		case e := <-edgeDone:
			// Document handoff, but continue accepting browser requests.
			if e != nil {
				logger.Printf("Edge launcher exited: %v; waiting for UI lease", e)
			} else {
				logger.Print("Edge launcher exited normally; waiting for UI lease")
			}
			edgeDone = nil
		case e := <-serveDone:
			if !errors.Is(e, http.ErrServerClosed) {
				report(fmt.Sprintf("The local backend stopped unexpectedly: %v", e))
			}
			return
		case now := <-tick.C:
			connected, reason := a.activity.check(started, now)
			if connected && !announced {
				logger.Print("Authenticated UI connected")
				announced = true
			}
			// A visible (including minimized) native window overrides page
			// inactivity and pagehide, including during reloads.
			if connected {
				tracked, closed := lease.observe(now, window.present(a.windowID()))
				if closed {
					reason = "native app window closed"
				} else if tracked {
					reason = ""
				}
			}
			if reason != "" {
				logger.Print("Shutdown: " + reason)
				if !connected {
					report("The app window did not connect to the local backend within two minutes. Close the error window and relaunch Bin Tag.")
				}
				return
			}
		}
	}
}
