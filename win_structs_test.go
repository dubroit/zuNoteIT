package main

import (
	"testing"
	"unsafe"
)

// Sizes on 64-bit Windows (amd64 and arm64), from the Windows SDK headers.
func TestWin32StructSizes(t *testing.T) {
	if unsafe.Sizeof(uintptr(0)) != 8 {
		t.Skip("sizes below are for 64-bit")
	}
	cases := []struct {
		name string
		got  uintptr
		want uintptr
	}{
		{"POINT", unsafe.Sizeof(point{}), 8},
		{"MSG", unsafe.Sizeof(msgT{}), 48},
		{"WNDCLASSEXW", unsafe.Sizeof(wndClassEx{}), 80},
		{"NOTIFYICONDATAW", unsafe.Sizeof(notifyIconData{}), 976},
		{"BROWSEINFOW", unsafe.Sizeof(browseInfo{}), 64},
	}
	for _, c := range cases {
		if c.got != c.want {
			t.Errorf("%s: size %d, want %d", c.name, c.got, c.want)
		}
	}
	var n notifyIconData
	offs := []struct {
		name string
		got  uintptr
		want uintptr
	}{
		{"hWnd", unsafe.Offsetof(n.Hwnd), 8},
		{"uID", unsafe.Offsetof(n.ID), 16},
		{"uCallbackMessage", unsafe.Offsetof(n.CallbackMessage), 24},
		{"hIcon", unsafe.Offsetof(n.Icon), 32},
		{"szTip", unsafe.Offsetof(n.Tip), 40},
		{"dwState", unsafe.Offsetof(n.State), 296},
		{"szInfo", unsafe.Offsetof(n.Info), 304},
		{"uVersion", unsafe.Offsetof(n.Version), 816},
		{"szInfoTitle", unsafe.Offsetof(n.InfoTitle), 820},
		{"dwInfoFlags", unsafe.Offsetof(n.InfoFlags), 948},
		{"guidItem", unsafe.Offsetof(n.GuidItem), 952},
		{"hBalloonIcon", unsafe.Offsetof(n.BalloonIcon), 968},
	}
	for _, o := range offs {
		if o.got != o.want {
			t.Errorf("NOTIFYICONDATAW.%s at %d, want %d", o.name, o.got, o.want)
		}
	}
	var w wndClassEx
	if unsafe.Offsetof(w.WndProc) != 8 || unsafe.Offsetof(w.Instance) != 24 || unsafe.Offsetof(w.ClassName) != 64 {
		t.Errorf("WNDCLASSEXW layout is off")
	}
}
