package main

import (
	"bytes"
	"encoding/binary"
	"errors"
	"image"
	"image/color"
	"image/png"
	"runtime"

	"github.com/energye/systray"
	wails "github.com/wailsapp/wails/v2/pkg/runtime"
)

type trayMenu struct {
	show, toggle, hide, exit *systray.MenuItem
}

// A single 32px PNG inside an ICO. The center mark mirrors the timer state.
func trayIcon(running bool) []byte {
	img := image.NewRGBA(image.Rect(0, 0, 32, 32))
	for y := range 32 {
		for x := range 32 {
			d := (2*x-31)*(2*x-31) + (2*y-31)*(2*y-31)
			switch {
			case d > 970:
				continue
			case d > 590, running && d < 130:
				img.SetRGBA(x, y, color.RGBA{112, 237, 190, 255})
			case !running && y >= 10 && y < 22 && (x >= 10 && x < 14 || x >= 18 && x < 22):
				img.SetRGBA(x, y, color.RGBA{255, 171, 129, 255})
			default:
				img.SetRGBA(x, y, color.RGBA{21, 24, 25, 255})
			}
		}
	}
	var buf bytes.Buffer
	_ = png.Encode(&buf, img)
	header := []byte{0, 0, 1, 0, 1, 0, 32, 32, 0, 0, 1, 0, 32, 0}
	header = binary.LittleEndian.AppendUint32(header, uint32(buf.Len()))
	header = binary.LittleEndian.AppendUint32(header, 22)
	return append(header, buf.Bytes()...)
}

func (a *App) runTray() {
	// The native message queue must stay on the thread that created its window.
	runtime.LockOSThread()
	defer runtime.UnlockOSThread()
	systray.Run(func() {
		a.mu.Lock()
		select {
		case <-a.done:
			a.mu.Unlock()
			systray.Quit()
			return
		default:
		}
		menu := &trayMenu{
			show:   systray.AddMenuItem("FocusIsland", ""),
			toggle: systray.AddMenuItem("开始记录", ""),
			hide:   systray.AddMenuItem("隐藏到托盘", ""),
		}
		systray.AddSeparator()
		menu.exit = systray.AddMenuItem("退出", "")
		menu.show.Click(func() { go a.show() })
		menu.hide.Click(func() { go a.HideToTray() })
		menu.exit.Click(func() { go a.Quit() })
		menu.toggle.Click(func() { go a.toggleFromTray() })
		systray.SetOnClick(func(systray.IMenu) { go a.show() })
		a.tray = menu
		a.refreshTray()
		a.mu.Unlock()
		wails.EventsEmit(a.ctx, "refresh")
	}, nil)
}

func (m *trayMenu) stop() { systray.Quit() }

// Called under a.mu, after recording state or language changes.
func (a *App) refreshTray() {
	m := a.tray
	if m == nil {
		return
	}
	running := a.store != nil && a.store.running
	show, hide, exit := "显示专注岛", "隐藏到托盘", "退出"
	toggle, state := "开始记录", "已暂停"
	if running {
		toggle, state = "暂停记录", "记录中"
	}
	if a.store != nil && a.store.settings.Language == "en" {
		show, hide, exit = "Show FocusIsland", "Hide to tray", "Quit"
		toggle, state = "Start tracking", "Paused"
		if running {
			toggle, state = "Pause tracking", "Tracking"
		}
	}
	if a.store == nil {
		m.toggle.Disable()
	}
	m.show.SetTitle(show)
	m.toggle.SetTitle(toggle)
	m.hide.SetTitle(hide)
	m.exit.SetTitle(exit)
	systray.SetIcon(trayIcon(running))
	systray.SetTooltip("FocusIsland · " + state)
}

func (a *App) toggleFromTray() {
	a.mu.Lock()
	if a.store == nil {
		a.mu.Unlock()
		return
	}
	err := a.setRunningLocked(!a.store.running)
	a.mu.Unlock()
	if err != nil {
		a.show()
	}
	wails.EventsEmit(a.ctx, "refresh")
}

func (a *App) HideToTray() error {
	a.mu.Lock()
	ready := a.tray != nil
	a.mu.Unlock()
	if !ready {
		return errors.New("托盘不可用")
	}
	// Cancel (or finish) the one-time startup repair before hiding.
	a.firstShow.Do(func() {})
	wails.WindowHide(a.ctx)
	wails.EventsEmit(a.ctx, "hidden")
	return nil
}

func (a *App) show() {
	a.mu.Lock()
	ctx := a.ctx
	a.mu.Unlock()
	if ctx == nil {
		return
	}
	wails.WindowShow(ctx)
	if wails.WindowIsMinimised(ctx) {
		wails.WindowUnminimise(ctx)
	}
	wails.EventsEmit(ctx, "restore")
}
