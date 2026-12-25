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
	"path/filepath"
	"runtime"
	"strings"
	"testing"
	"time"

	"github.com/wailsapp/wails/v2"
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

func TestNativeDesktop(t *testing.T) {
	if *smoke <= 0 {
		t.Skip("requires interactive Windows desktop")
	}
	// Go tests do not run on the main thread initialized by WebView2.
	runtime.LockOSThread()
	defer runtime.UnlockOSThread()
	check(t, windows.CoInitializeEx(0, windows.COINIT_APARTMENTTHREADED))
	defer windows.CoUninitialize()
	enablePerMonitorDPI()
	dir, err := filepath.Abs("build/smoke")
	check(t, err)
	check(t, os.MkdirAll(dir, 0700))
	app, opts := desktopOptions(dir, "FocusIslandSmokeWindow")
	opts.SingleInstanceLock = nil
	opts.Title = "FocusIsland Preview"
	ready := opts.OnDomReady
	verified := make(chan bool, 1)
	opts.OnDomReady = func(ctx context.Context) {
		ready(ctx)
		defer app.Quit()
		time.Sleep(*smoke)
		s, err := app.Snapshot("day")
		if err != nil || !s.Tray || s.Running {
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
			return false
		}
		if !waitVisible(true) || app.HideToTray() != nil || !waitVisible(false) {
			return
		}
		app.show()
		verified <- waitVisible(true)
	}
	check(t, wails.Run(opts))
	select {
	case ok := <-verified:
		if !ok {
			t.Fatal("restore failed")
		}
	default:
		t.Fatal("desktop or tray did not initialize")
	}
}
