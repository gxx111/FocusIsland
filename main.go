package main

import (
	"context"
	"embed"
	"log"
	"os"
	"path/filepath"
	"sync"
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
	mu    sync.Mutex
	ctx   context.Context
	store *tracker
	done  chan struct{}
	icons map[string]string
}

func main() {
	base := os.Getenv("LOCALAPPDATA")
	if base == "" {
		log.Fatal("LOCALAPPDATA is unavailable")
	}
	dir := filepath.Join(base, "FocusIsland")
	if err := os.MkdirAll(dir, 0700); err != nil {
		log.Fatal(err)
	}
	app := &App{done: make(chan struct{}), icons: make(map[string]string)}
	err := wails.Run(&options.App{
		Title: "FocusIsland", Width: 430, Height: 584, DisableResize: true,
		Frameless: true, AlwaysOnTop: true, BackgroundColour: options.NewRGBA(0, 0, 0, 0),
		AssetServer: &assetserver.Options{Assets: assets},
		Windows: &windows.Options{WebviewIsTransparent: true, WindowIsTranslucent: true,
			DisableFramelessWindowDecorations: true, DisablePinchZoom: true,
			WebviewUserDataPath: filepath.Join(dir, "webview"), WindowClassName: "FocusIslandWindow"},
		SingleInstanceLock: &options.SingleInstanceLock{UniqueId: "6f7854ef-102e-4945-a62b-94587c853ed7"},
		Bind:               []interface{}{app},
		OnStartup: func(ctx context.Context) {
			app.ctx = ctx
			var err error
			app.store, err = openTracker(filepath.Join(dir, "activity.db"))
			if err != nil {
				log.Print(err)
				return
			}
			go app.sample()
		},
		OnShutdown: func(ctx context.Context) {
			close(app.done)
			app.mu.Lock()
			defer app.mu.Unlock()
			if app.store != nil {
				app.store.close()
			}
		},
	})
	if err != nil {
		log.Print(err)
	}
}

func (a *App) sample() {
	ticker := time.NewTicker(time.Second)
	defer ticker.Stop()
	for {
		select {
		case <-a.done:
			return
		case <-ticker.C:
			a.mu.Lock()
			t := a.store
			if t.running {
				app, state := foreground(t.settings.IdleMinutes)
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
	return a.store.snapshot(time.Now(), period)
}

func (a *App) SetRunning(on bool) error {
	a.mu.Lock()
	defer a.mu.Unlock()
	if a.store == nil {
		return errStorage
	}
	return a.store.setRunning(on, time.Now())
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
	return a.store.clear()
}

func (a *App) Quit() { runtime.Quit(a.ctx) }
