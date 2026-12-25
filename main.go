package main

import (
	"context"
	"embed"
	"log"
	"os"
	"path/filepath"
	"sync"
	"sync/atomic"
	"time"

	"github.com/wailsapp/wails/v2"
	"github.com/wailsapp/wails/v2/pkg/options"
	"github.com/wailsapp/wails/v2/pkg/options/assetserver"
	"github.com/wailsapp/wails/v2/pkg/options/windows"
	"github.com/wailsapp/wails/v2/pkg/runtime"
)

//go:embed all:dist
var assets embed.FS

type App struct {
	mu          sync.Mutex
	ctx         context.Context
	store       *tracker
	done        chan struct{}
	sampler     *time.Ticker
	power       atomic.Int32
	icons       map[string]string
	tray        *trayMenu
	windowClass string
	desktopOnce sync.Once
	firstShow   sync.Once
}

func main() {
	enablePerMonitorDPI()
	base := os.Getenv("LOCALAPPDATA")
	if base == "" {
		log.Fatal("LOCALAPPDATA is unavailable")
	}
	dir := filepath.Join(base, "FocusIsland")
	if err := os.MkdirAll(dir, 0700); err != nil {
		log.Fatal(err)
	}
	_, opts := desktopOptions(dir, "FocusIslandWindow")
	if err := wails.Run(opts); err != nil {
		log.Print(err)
	}
}

func desktopOptions(dir, class string) (*App, *options.App) {
	app := &App{done: make(chan struct{}), icons: make(map[string]string), windowClass: class}
	return app, &options.App{
		Title: "FocusIsland", Width: 430, Height: 584, DisableResize: true,
		Frameless: true, AlwaysOnTop: true, BackgroundColour: options.NewRGBA(0, 0, 0, 0),
		AssetServer: &assetserver.Options{Assets: assets},
		Windows: &windows.Options{WebviewIsTransparent: true, WindowIsTranslucent: true,
			OnSuspend: func() { app.notifyPower(suspended) },
			OnResume:  func() { app.notifyPower(resuming) },
			// The small 2D scene needs no GPU surfaces in the persistent WebView.
			WebviewGpuIsDisabled:              true,
			DisableFramelessWindowDecorations: true, DisablePinchZoom: true,
			WebviewUserDataPath: filepath.Join(dir, "webview"), WindowClassName: class},
		SingleInstanceLock: &options.SingleInstanceLock{UniqueId: "6f7854ef-102e-4945-a62b-94587c853ed7",
			OnSecondInstanceLaunch: func(options.SecondInstanceData) { go app.show() }},
		Bind: []interface{}{app},
		OnDomReady: func(ctx context.Context) {
			app.Layout(false, false)
			app.desktopOnce.Do(func() {
				go app.runTray()
				go app.checkFirstShow()
			})
		},
		OnStartup: func(ctx context.Context) {
			app.mu.Lock()
			defer app.mu.Unlock()
			app.ctx = ctx
			var err error
			app.store, err = openTracker(filepath.Join(dir, "activity.db"))
			if err != nil {
				log.Print(err)
				return
			}
		},
		OnShutdown: func(ctx context.Context) {
			close(app.done)
			app.mu.Lock()
			defer app.mu.Unlock()
			if app.store != nil {
				app.store.close()
			}
			if app.tray != nil {
				app.tray.stop()
			}
		},
	}
}

func (a *App) sample() {
	defer a.sampler.Stop()
	for {
		select {
		case <-a.done:
			return
		case <-a.sampler.C:
			a.mu.Lock()
			select {
			case <-a.done:
				a.mu.Unlock()
				return
			default:
			}
			t := a.store
			if t.running && a.power.Load() == awake {
				app, state := foreground(t.settings.IdleMinutes)
				if a.power.Load() != awake {
					a.mu.Unlock()
					continue
				}
				t.tick(time.Now(), app, state)
				if t.current != "" {
					if _, known := a.icons[app]; !known {
						if len(a.icons) >= 256 {
							clear(a.icons)
						}
						a.icons[app] = foregroundIcon(app)
					}
				}
				if t.unsaved >= 10 {
					t.writeErr = t.flush()
				}
			}
			a.mu.Unlock()
		}
	}
}

func (a *App) Icon(name string) string {
	a.mu.Lock()
	defer a.mu.Unlock()
	return a.icons[name]
}

func (a *App) Snapshot(period string) (Snapshot, error) {
	a.mu.Lock()
	defer a.mu.Unlock()
	if a.store == nil {
		return Snapshot{}, errStorage
	}
	s, err := a.store.snapshot(time.Now(), period)
	s.Tray = a.tray != nil
	return s, err
}

func (a *App) SetRunning(on bool) error {
	a.mu.Lock()
	defer a.mu.Unlock()
	return a.setRunningLocked(on)
}

func (a *App) setRunningLocked(on bool) error {
	if a.store == nil {
		return errStorage
	}
	err := a.store.setRunning(on, time.Now())
	a.syncSampler()
	a.refreshTray()
	return err
}

const (
	awake int32 = iota
	suspended
	resuming
)

// Windows sends power notifications on the UI thread. Gate sampling immediately,
// but let a worker wait for SQLite. A newer notification supersedes a queued one.
func (a *App) notifyPower(state int32) {
	a.power.Store(state)
	go a.applyPower()
}

func (a *App) applyPower() {
	a.mu.Lock()
	select {
	case <-a.done:
		a.mu.Unlock()
		return
	default:
	}
	if a.power.Load() == awake {
		a.mu.Unlock()
		return
	}
	t := a.store
	if t != nil {
		t.writeErr = t.flush()
		if t.running {
			t.setRunning(true, time.Now())
		}
	}
	resumed := a.power.CompareAndSwap(resuming, awake)
	if t != nil {
		a.syncSampler()
	}
	ctx := a.ctx
	a.mu.Unlock()
	if resumed && ctx != nil {
		runtime.EventsEmit(ctx, "resume")
	}
}

// Called with a.mu held. Keep one sampler, with no timer wakeups while paused.
func (a *App) syncSampler() {
	if !a.store.running || a.power.Load() != awake {
		if a.sampler != nil {
			a.sampler.Stop()
		}
	} else if a.sampler == nil {
		a.sampler = time.NewTicker(time.Second)
		go a.sample()
	} else {
		a.sampler.Reset(time.Second)
	}
}

func (a *App) Save(s Settings) error {
	a.mu.Lock()
	defer a.mu.Unlock()
	if a.store == nil {
		return errStorage
	}
	if err := a.store.save(s); err != nil {
		return err
	}
	a.refreshTray()
	for name, category := range s.Categories {
		if category == "ignore" {
			delete(a.icons, name)
		}
	}
	return nil
}

func (a *App) Clear() error {
	a.mu.Lock()
	defer a.mu.Unlock()
	if a.store == nil {
		return errStorage
	}
	clear(a.icons)
	err := a.store.clear()
	a.syncSampler()
	a.refreshTray()
	return err
}

func (a *App) Quit() { runtime.Quit(a.ctx) }
