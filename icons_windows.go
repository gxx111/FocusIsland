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
	drawIcon     = user.NewProc("DrawIconEx")
	gdi          = windows.NewLazySystemDLL("gdi32.dll")
	createDC     = gdi.NewProc("CreateCompatibleDC")
	createBitmap = gdi.NewProc("CreateDIBSection")
	selectObject = gdi.NewProc("SelectObject")
	deleteObject = gdi.NewProc("DeleteObject")
	deleteDC     = gdi.NewProc("DeleteDC")
	flushGDI     = gdi.NewProc("GdiFlush")
)

// Use the window class's shared icon, never load the foreground executable or its files.
func foregroundIcon(expected string) string {
	h := windows.GetForegroundWindow()
	if name, _ := windowApp(h); name != expected || classLong.Find() != nil {
		return ""
	}
	const classIcon = ^uintptr(13) // GCLP_HICON (-14)
	icon, _, _ := classLong.Call(uintptr(h), classIcon)
	if icon == 0 {
		return ""
	}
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
	return "data:image/png;base64," + base64.StdEncoding.EncodeToString(buf.Bytes())
}
