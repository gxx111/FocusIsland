package main

import (
	"path/filepath"
	"strings"
	"time"
	"unsafe"

	"golang.org/x/sys/windows"
)

var (
	user              = windows.NewLazySystemDLL("user32.dll")
	lastInput         = user.NewProc("GetLastInputInfo")
	findWindow        = user.NewProc("FindWindowW")
	getRect           = user.NewProc("GetWindowRect")
	monitorFromWindow = user.NewProc("MonitorFromWindow")
	monitorInfo       = user.NewProc("GetMonitorInfoW")
	windowDPI         = user.NewProc("GetDpiForWindow")
	setPosition       = user.NewProc("SetWindowPos")
)

func foreground(minutes int) (string, string) {
	var input struct{ Size, Tick uint32 }
	input.Size = uint32(unsafe.Sizeof(input))
	ok, _, _ := lastInput.Call(uintptr(unsafe.Pointer(&input)))
	// GetLastInputInfo uses a wrapping 32-bit millisecond counter.
	if ok == 0 || uint32(windows.DurationSinceBoot()/time.Millisecond)-input.Tick >= uint32(minutes)*60000 {
		return "", "idle"
	}
	h := windows.GetForegroundWindow()
	return windowApp(h)
}

func windowApp(h windows.HWND) (string, string) {
	var pid uint32
	if h == 0 {
		return "", "idle"
	}
	if _, err := windows.GetWindowThreadProcessId(h, &pid); err != nil || pid == windows.GetCurrentProcessId() {
		return "", "waiting"
	}
	process, err := windows.OpenProcess(windows.PROCESS_QUERY_LIMITED_INFORMATION, false, pid)
	if err != nil {
		return "", "waiting"
	}
	defer windows.CloseHandle(process)
	var buf [1024]uint16
	size := uint32(len(buf))
	if windows.QueryFullProcessImageName(process, 0, &buf[0], &size) != nil {
		return "", "waiting"
	}
	path := windows.UTF16ToString(buf[:size])
	name := strings.TrimSuffix(strings.ToLower(filepath.Base(path)), ".exe")
	switch name {
	case "lockapp", "logonui", "screensaver", "scrnsave.scr":
		return "", "idle"
	case "shellexperiencehost", "startmenuexperiencehost", "searchhost", "applicationframehost", "mestor_t_focusisland":
		return "", "waiting"
	}
	return name, "active"
}

func enablePerMonitorDPI() {
	set := user.NewProc("SetProcessDpiAwarenessContext")
	if set.Find() == nil {
		set.Call(^uintptr(3)) // DPI_AWARENESS_CONTEXT_PER_MONITOR_AWARE_V2
	}
}

func (a *App) windowHandle() uintptr {
	class, _ := windows.UTF16PtrFromString(a.windowClass)
	h, _, _ := findWindow.Call(uintptr(unsafe.Pointer(class)), 0)
	if h == 0 {
		return 0
	}
	var pid uint32
	windows.GetWindowThreadProcessId(windows.HWND(h), &pid)
	if pid != windows.GetCurrentProcessId() {
		return 0
	}
	return h
}

// DOM readiness does not guarantee that the outer HWND was shown. Give Wails
// its normal first show, then repair only an invisible window without activation.
func (a *App) checkFirstShow() {
	select {
	case <-a.done:
		return
	case <-time.After(750 * time.Millisecond):
	}
	a.firstShow.Do(func() {
		h := a.windowHandle()
		if h == 0 {
			return
		}
		if visible, _, _ := user.NewProc("IsWindowVisible").Call(h); visible == 0 {
			const swShowNA = 8
			user.NewProc("ShowWindow").Call(h, swShowNA)
		}
	})
}

// Resize and reposition in the same physical coordinate system, even on scaled displays.
func (a *App) Layout(compact, top bool) {
	h := a.windowHandle()
	if h == 0 {
		return
	}
	var info struct {
		Size          uint32
		Monitor, Work windows.Rect
		Flags         uint32
	}
	info.Size = uint32(unsafe.Sizeof(info))
	m, _, _ := monitorFromWindow.Call(h, 2)
	if ok, _, _ := monitorInfo.Call(m, uintptr(unsafe.Pointer(&info))); ok == 0 {
		return
	}
	var bounds windows.Rect
	if ok, _, _ := getRect.Call(h, uintptr(unsafe.Pointer(&bounds))); ok == 0 {
		return
	}
	dpi := uintptr(96)
	if windowDPI.Find() == nil {
		if d, _, _ := windowDPI.Call(h); d > 0 {
			dpi = d
		}
	}
	next := fitWindow(info.Work, bounds, int32(dpi), compact, top)
	if next != bounds {
		const noActivateNoZOrder = 0x0014
		setPosition.Call(h, 0, uintptr(next.Left), uintptr(next.Top), uintptr(next.Right-next.Left), uintptr(next.Bottom-next.Top), noActivateNoZOrder)
	}
}

func fitWindow(r, bounds windows.Rect, dpi int32, compact, top bool) windows.Rect {
	scale := func(n int32) int32 { return (n*dpi + 48) / 96 }
	w, hgt := scale(430), scale(584)
	if compact {
		w, hgt = scale(364), scale(56)
	}
	w = min(w, r.Right-r.Left)
	hgt = min(hgt, r.Bottom-r.Top)
	x, y := bounds.Left+(bounds.Right-bounds.Left-w)/2, bounds.Top
	if top {
		x = r.Left + (r.Right-r.Left-w)/2
		y = r.Top + scale(10)
	}
	x = max(r.Left, min(x, r.Right-w))
	y = max(r.Top, min(y, r.Bottom-hgt))
	return windows.Rect{Left: x, Top: y, Right: x + w, Bottom: y + hgt}
}
