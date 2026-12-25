package main

import (
	"bytes"
	"context"
	"encoding/base64"
	"encoding/csv"
	"flag"
	"image"
	"image/png"
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"strconv"
	"strings"
	"syscall"
	"testing"
	"time"

	"github.com/wailsapp/wails/v2"
	wailsruntime "github.com/wailsapp/wails/v2/pkg/runtime"
	"golang.org/x/sys/windows"
	"golang.org/x/sys/windows/registry"
)

func TestWindowBounds(t *testing.T) {
	left := windows.Rect{Left: -1920, Top: -200, Right: 0, Bottom: 840}
	got := fitWindow(left, windows.Rect{}, 144, true, true)
	if got != (windows.Rect{Left: -1233, Top: -185, Right: -687, Bottom: -101}) {
		t.Fatal(got)
	}
	for _, dpi := range []int32{96, 120, 144, 168, 192} {
		for _, work := range []windows.Rect{left, {Left: 80, Top: 40, Right: 900, Bottom: 650}} {
			for _, compact := range []bool{true, false} {
				r := fitWindow(work, windows.Rect{Left: 1500, Top: 950, Right: 1930, Bottom: 1534}, dpi, compact, false)
				if r.Left < work.Left || r.Right > work.Right || r.Top < work.Top || r.Bottom > work.Bottom ||
					r.Right <= r.Left || r.Bottom <= r.Top || fitWindow(work, r, dpi, compact, false) != r {
					t.Fatal(r)
				}
			}
		}
	}
}

type fakeRun struct {
	value  string
	writes int
}

func (k *fakeRun) GetStringValue(name string) (string, uint32, error) {
	if k.value == "" || name != startupName {
		return "", 0, registry.ErrNotExist
	}
	return k.value, registry.SZ, nil
}
func (k *fakeRun) SetStringValue(name, value string) error {
	if name != startupName {
		return registry.ErrNotExist
	}
	k.value = value
	k.writes++
	return nil
}
func (k *fakeRun) DeleteValue(name string) error { return k.SetStringValue(name, "") }

func TestStartupOptInAndOwnership(t *testing.T) {
	key := &fakeRun{}
	cmd, err := startupCommand()
	check(t, err)
	if !strings.HasPrefix(cmd, `"`) || !strings.HasSuffix(cmd, `.exe"`) {
		t.Fatal("command not quoted")
	}
	check(t, updateStartup(key, cmd, false))
	check(t, updateStartup(key, cmd, true))
	check(t, updateStartup(key, cmd, true))
	if key.value != cmd || key.writes != 1 {
		t.Fatal("unexpected writes")
	}
	check(t, updateStartup(key, cmd, false))
	key.value = "another program"
	for _, enable := range []bool{true, false} {
		if updateStartup(key, cmd, enable) == nil || key.writes != 2 {
			t.Fatal("foreign entry changed")
		}
	}
}

func TestExportAndLiveSnapshot(t *testing.T) {
	tr, err := openTracker(":memory:")
	check(t, err)
	defer tr.close()
	now := time.Date(2026, 6, 2, 12, 0, 0, 0, time.Local)
	check(t, tr.setRunning(true, now))
	tr.tick(now.Add(time.Second), "private", "active")
	tr.tick(now.Add(2*time.Second), " =1,中文", "active")
	s := tr.settings
	s.Categories = map[string]string{"private": "ignore"}
	s.Hourly = 4567
	check(t, tr.save(s))
	live, err := tr.snapshot(now, "live")
	check(t, err)
	if len(live.Rows) != 0 || live.Current.Seconds != 1 {
		t.Fatal(live)
	}
	snap, err := tr.snapshot(now, "week")
	check(t, err)
	from, to, err := dateRange(now, "week")
	check(t, err)
	data := usageCSV(from, to, snap.Rows)
	if !bytes.HasPrefix(data, []byte("\xef\xbb\xbf")) || bytes.Contains(data, []byte("4567")) {
		t.Fatal("unexpected CSV")
	}
	rows, err := csv.NewReader(bytes.NewReader(data[3:])).ReadAll()
	check(t, err)
	if len(rows) != 2 || strings.Join(rows[1], "|") != "2026-06-01|2026-06-02|' =1,中文|other|1" {
		t.Fatal(rows)
	}
	dir := t.TempDir()
	if saveCSV(filepath.Join(dir, "activity.db"), data) == nil {
		t.Fatal("not a CSV")
	}
	path := filepath.Join(dir, "report.csv")
	check(t, saveCSV(path, data))
	check(t, saveCSV(path, data))
	read, err := os.ReadFile(path)
	check(t, err)
	if !bytes.Equal(read, data) {
		t.Fatal("incomplete CSV")
	}
}

func TestLegacyPreferences(t *testing.T) {
	path := filepath.Join(t.TempDir(), "legacy.db")
	tr, err := openTracker(path)
	check(t, err)
	_, err = tr.db.Exec(`INSERT INTO preferences VALUES(1,'{"hourly":27,"idleMinutes":3,"leave":"19:00","categories":{"chrome":"focus"}}')`)
	check(t, err)
	tr.close()
	tr, err = openTracker(path)
	check(t, err)
	defer tr.close()
	s := tr.settings
	if s.Language != "zh" || s.Hourly != 27 || s.category("chrome") != "focus" {
		t.Fatal(s)
	}
	s.Language = "en"
	check(t, tr.save(s))
	s.Language = "unknown"
	if tr.save(s) == nil {
		t.Fatal("unsupported language")
	}
}

func sharedWindowIcon(t *testing.T) string {
	t.Helper()
	const information = 32516
	h, _, _ := user.NewProc("LoadIconW").Call(0, information)
	if h == 0 {
		t.Fatal("could not load shared Windows icon")
	}
	return renderIcon(h)
}

func TestRenderSharedWindowIcon(t *testing.T) {
	data, err := base64.StdEncoding.DecodeString(strings.TrimPrefix(sharedWindowIcon(t), iconPrefix))
	check(t, err)
	img, err := png.Decode(bytes.NewReader(data))
	check(t, err)
	if img.Bounds().Dx() != 32 || img.Bounds().Dy() != 32 {
		t.Fatal(img.Bounds())
	}
}

func TestTrayIcons(t *testing.T) {
	if bytes.Equal(trayIcon(true), trayIcon(false)) {
		t.Fatal("identical tray states")
	}
	for _, on := range []bool{true, false} {
		icon := trayIcon(on)
		img, err := png.Decode(bytes.NewReader(icon[22:]))
		check(t, err)
		if img.Bounds().Dx() != 32 {
			t.Fatal(img.Bounds())
		}
	}
}

func TestPostcardValidation(t *testing.T) {
	if _, err := postcardPNG("not an image"); err == nil {
		t.Fatal("accepted garbage")
	}
	if _, err := postcardPNG(base64.StdEncoding.EncodeToString(trayIcon(true)[22:])); err == nil {
		t.Fatal("accepted wrong size")
	}
	var buf bytes.Buffer
	check(t, png.Encode(&buf, image.NewRGBA(image.Rect(0, 0, 864, 864))))
	buf.WriteString("private-metadata")
	data, err := postcardPNG(base64.StdEncoding.EncodeToString(buf.Bytes()))
	check(t, err)
	if bytes.Contains(data, []byte("private-metadata")) {
		t.Fatal("retained metadata")
	}
	path := filepath.Join(t.TempDir(), "card.png")
	check(t, writeExport(path, ".png", data, errCard))
	if writeExport(path+".exe", ".png", data, errCard) == nil {
		t.Fatal("non-image target")
	}
}

var smoke = flag.Duration("desktop-smoke", 0, "show an isolated desktop window before exercising the tray")
var profileSeconds = flag.Int("profile-seconds", 0, "sample each desktop state for this many seconds")
var hardware = flag.Bool("hardware", false, "compare hardware acceleration in the isolated desktop")
var cycles = flag.Int("restore-cycles", 0, "exercise additional compact, hide and restore cycles")
var missingShow = flag.Bool("missing-show", false, "simulate a loaded WebView whose native window was never shown")
var checkIcons = flag.Bool("check-icons", false, "verify a paused ranking with an isolated Windows icon fixture")

func measureDesktop(t *testing.T, state string) bool {
	cmd := exec.Command("powershell.exe", "-NoProfile", "-File", "scripts/measure.ps1",
		strconv.Itoa(os.Getpid()), strconv.Itoa(*profileSeconds))
	cmd.SysProcAttr = &syscall.SysProcAttr{HideWindow: true}
	out, err := cmd.CombinedOutput()
	t.Logf("%s: %s", state, out)
	if err != nil {
		t.Errorf("measurement failed: %v", err)
	}
	return err == nil
}

// Only the isolated test WebView receives these checks. Wait for Vue and the native resize.
func waitForPanel(t *testing.T, ctx context.Context, compact bool) bool {
	ready := make(chan bool, 1)
	cancel := wailsruntime.EventsOnce(ctx, "panel-ready", func(data ...interface{}) {
		t.Logf("panel check: %v", data)
		ready <- len(data) > 0 && data[0] == true
	})
	defer cancel()
	condition := `document.querySelector('.world canvas') && innerHeight > 200`
	if compact {
		wailsruntime.WindowExecJS(ctx, `window.dispatchEvent(new KeyboardEvent('keydown',{key:'Escape'}))`)
		condition = `document.querySelector('.pill') && innerHeight < 100`
	}
	wailsruntime.WindowExecJS(ctx, `(function check(until){
		const ok = !!(`+condition+`)
		if (ok || performance.now() >= until) {
			const view = document.querySelector('main > :is(.world,.empty,.range,form)')
			window.runtime.EventsEmit('panel-ready', ok, document.querySelector('main')?.className,
				innerWidth, innerHeight, document.visibilityState, view?.className || view?.tagName || 'none', !!document.querySelector('[role=alert]'))
		} else setTimeout(check, 100, until)
	})(performance.now()+3500)`)
	select {
	case ok := <-ready:
		return ok
	case <-time.After(5 * time.Second):
		t.Error("no response from the test WebView")
		return false
	}
}

// Sample only the isolated app's own pixel canvas, never the Windows desktop.
func checkIslandFrame(t *testing.T, ctx context.Context) bool {
	ready := make(chan bool, 1)
	cancel := wailsruntime.EventsOnce(ctx, "island-frame", func(data ...interface{}) {
		t.Logf("canvas check (ok, colors, changed, reduced motion): %v", data)
		ready <- len(data) > 0 && data[0] == true
	})
	defer cancel()
	wailsruntime.WindowExecJS(ctx, `(() => {
		const stage = document.querySelector('.land canvas')
		const first = stage.toDataURL()
		const pixels = stage.getContext('2d').getImageData(0,0,stage.width,stage.height)
		const colors = new Set(new Uint32Array(pixels.data.buffer)).size
		const reduced = matchMedia('(prefers-reduced-motion: reduce)').matches
		setTimeout(() => {
			const changed = first !== stage.toDataURL()
			window.runtime.EventsEmit('island-frame', colors > 90 && (changed || reduced), colors, changed, reduced)
		}, 850)
	})()`)
	select {
	case ok := <-ready:
		return ok
	case <-time.After(5 * time.Second):
		t.Error("no frame from the test WebView")
		return false
	}
}

func checkRankingIcon(t *testing.T, ctx context.Context) bool {
	ready := make(chan bool, 1)
	cancel := wailsruntime.EventsOnce(ctx, "ranking-icon", func(data ...interface{}) {
		ready <- len(data) > 0 && data[0] == true
	})
	defer cancel()
	wailsruntime.WindowExecJS(ctx, `document.querySelectorAll('.views button')[1].click();
		(function check(until){
			const img = document.querySelector('.ranking li img')
			if (img?.naturalWidth === 32 || performance.now() >= until)
				window.runtime.EventsEmit('ranking-icon', img?.naturalWidth === 32 && img?.naturalHeight === 32)
			else setTimeout(check, 50, until)
		})(performance.now()+3500)`)
	select {
	case ok := <-ready:
		t.Logf("paused ranking decoded a native 32px icon: %t", ok)
		return ok
	case <-time.After(5 * time.Second):
		return false
	}
}

func TestNativeDesktop(t *testing.T) {
	if *smoke <= 0 {
		t.Skip("requires interactive Windows desktop")
	}
	var startup windows.StartupInfo
	check(t, windows.GetStartupInfo(&startup))
	t.Logf("launcher: explicit show=%t mode=%d", startup.Flags&windows.STARTF_USESHOWWINDOW != 0, startup.ShowWindow)
	// Go tests do not run on the main thread initialized by WebView2.
	runtime.LockOSThread()
	defer runtime.UnlockOSThread()
	check(t, windows.CoInitializeEx(0, windows.COINIT_APARTMENTTHREADED))
	defer windows.CoUninitialize()
	enablePerMonitorDPI()
	dir, err := filepath.Abs("build/smoke")
	check(t, err)
	check(t, os.MkdirAll(dir, 0700))
	webview := filepath.Join(dir, "webview")
	if *checkIcons {
		// Use the normal startup path, but never seed the reusable smoke database.
		dir = t.TempDir()
		tr, err := openTracker(filepath.Join(dir, "activity.db"))
		check(t, err)
		now := time.Now()
		s := tr.settings
		s.RememberIcons = true
		check(t, tr.save(s))
		check(t, tr.setRunning(true, now.Add(-time.Second)))
		tr.tick(now, "example", "active")
		tr.observeIcon(now, "example", func(string) string { return sharedWindowIcon(t) })
		tr.close()
	}
	app, opts := desktopOptions(dir, "FocusIslandSmokeWindow")
	opts.Windows.WebviewUserDataPath = webview
	opts.StartHidden = *missingShow
	if *hardware {
		opts.Windows.WebviewGpuIsDisabled = false
	}
	opts.SingleInstanceLock = nil
	opts.Title = "FocusIsland Preview"
	ready := opts.OnDomReady
	verified := make(chan struct{})
	opts.OnDomReady = func(ctx context.Context) {
		ready(ctx)
		defer app.Quit()
		time.Sleep(*smoke)
		s, err := app.Snapshot("day")
		if err != nil || !s.Tray || s.Running {
			t.Errorf("snapshot: err=%v tray=%t running=%t", err, s.Tray, s.Running)
			return
		}
		isVisible := user.NewProc("IsWindowVisible")
		waitVisible := func(want bool) bool {
			until := time.Now().Add(3 * time.Second)
			for time.Now().Before(until) {
				h := app.windowHandle()
				visible, _, _ := isVisible.Call(h)
				if h != 0 && (visible != 0) == want {
					return true
				}
				time.Sleep(50 * time.Millisecond)
			}
			h := app.windowHandle()
			visible, _, _ := isVisible.Call(h)
			t.Errorf("visibility: handle=%x visible=%v want=%t", h, visible, want)
			return false
		}
		if !waitVisible(true) {
			waitForPanel(t, ctx, false)
			return
		}
		if *profileSeconds > 0 {
			if !waitForPanel(t, ctx, false) || !measureDesktop(t, "expanded") ||
				!waitForPanel(t, ctx, true) || !measureDesktop(t, "compact") {
				return
			}
		}
		if app.HideToTray() != nil || !waitVisible(false) {
			return
		}
		if *smoke < time.Second {
			// A pending first-show check must respect an immediate tray click.
			time.Sleep(time.Second)
			if !waitVisible(false) {
				return
			}
		}
		if *profileSeconds > 0 && !measureDesktop(t, "tray") {
			return
		}
		app.show()
		if !waitVisible(true) || !waitForPanel(t, ctx, false) || !checkIslandFrame(t, ctx) {
			t.Error("restore failed after hiding")
			return
		}
		for i := 0; i < *cycles; i++ {
			if !waitForPanel(t, ctx, true) || app.HideToTray() != nil || !waitVisible(false) {
				t.Errorf("cycle %d: collapse or hide failed", i+1)
				return
			}
			app.show()
			if !waitVisible(true) || !waitForPanel(t, ctx, false) {
				t.Errorf("cycle %d: restore failed", i+1)
				return
			}
		}
		if *checkIcons && !checkRankingIcon(t, ctx) {
			t.Error("missing ranking icon after restart")
			return
		}
		close(verified)
	}
	check(t, wails.Run(opts))
	select {
	case <-verified:
	default:
		t.Fatal("desktop check incomplete")
	}
}
