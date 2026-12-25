package main

import (
	"bytes"
	"encoding/base64"
	"image"
	"image/png"
	"runtime"
	"unsafe"

	"golang.org/x/sys/windows"
)

var (
	classLong    = user.NewProc("GetClassLongPtrW")
	sendTimeout  = user.NewProc("SendMessageTimeoutW")
	drawIcon     = user.NewProc("DrawIconEx")
	gdi          = windows.NewLazySystemDLL("gdi32.dll")
	createDC     = gdi.NewProc("CreateCompatibleDC")
	createBitmap = gdi.NewProc("CreateDIBSection")
	selectObject = gdi.NewProc("SelectObject")
	deleteObject = gdi.NewProc("DeleteObject")
	deleteDC     = gdi.NewProc("DeleteDC")
	flushGDI     = gdi.NewProc("GdiFlush")
)

// Use only shared window icons. Never load the executable or read its files.
func foregroundIcon(expected string) string {
	h := windows.GetForegroundWindow()
	if name, _ := windowApp(h); name != expected || classLong.Find() != nil {
		return ""
	}
	for _, index := range []uintptr{^uintptr(13), ^uintptr(33)} { // GCLP_HICON, GCLP_HICONSM
		icon, _, _ := classLong.Call(uintptr(h), index)
		if icon != 0 {
			if data := renderIcon(icon); data != "" {
				return data
			}
		}
	}
	// Some apps set an icon on the window, not the class. Bound the wait for busy apps.
	const wmGetIcon, abortIfHung = 0x007f, 0x0002
	for _, size := range []uintptr{1, 2} { // ICON_BIG, ICON_SMALL2
		var icon uintptr
		ok, _, _ := sendTimeout.Call(uintptr(h), wmGetIcon, size, 0, abortIfHung, 40, uintptr(unsafe.Pointer(&icon)))
		if ok == 0 {
			break
		}
		if icon != 0 {
			return renderIcon(icon)
		}
	}
	return ""
}

func renderIcon(icon uintptr) string {
	const n = 32
	// The memory DC and its GDI batch belong to the creating thread.
	runtime.LockOSThread()
	defer runtime.UnlockOSThread()
	dc, _, _ := createDC.Call(0)
	if dc == 0 {
		return ""
	}
	defer deleteDC.Call(dc)
	// BITMAPINFOHEADER: negative height produces top-down, premultiplied BGRA pixels.
	info := [10]int32{40, n, -n, 1 | 32<<16}
	var bits unsafe.Pointer
	bmp, _, _ := createBitmap.Call(dc, uintptr(unsafe.Pointer(&info)), 0, uintptr(unsafe.Pointer(&bits)), 0, 0)
	if bmp == 0 {
		return ""
	}
	defer deleteObject.Call(bmp)
	old, _, _ := selectObject.Call(dc, bmp)
	if old == 0 || bits == nil {
		return ""
	}
	defer selectObject.Call(dc, old)
	if ok, _, _ := drawIcon.Call(dc, 0, 0, icon, n, n, 0, 0, 3); ok == 0 {
		return ""
	}
	if ok, _, _ := flushGDI.Call(); ok == 0 {
		return ""
	}
	src := unsafe.Slice((*byte)(bits), n*n*4)
	dst := image.NewRGBA(image.Rect(0, 0, n, n))
	visible := false
	for i := 0; i < len(src); i += 4 {
		dst.Pix[i], dst.Pix[i+1], dst.Pix[i+2], dst.Pix[i+3] = src[i+2], src[i+1], src[i], src[i+3]
		visible = visible || src[i+3] != 0
	}
	var buf bytes.Buffer
	if !visible || png.Encode(&buf, dst) != nil {
		return ""
	}
	return iconPrefix + base64.StdEncoding.EncodeToString(buf.Bytes())
}
