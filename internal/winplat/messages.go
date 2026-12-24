//go:build windows

package winplat

import "golang.org/x/sys/windows"

// msgStruct mirrors Win32 MSG.
type msgStruct struct {
	Hwnd    uintptr
	Message uint32
	WParam  uintptr
	LParam  uintptr
	Time    uint32
	Pt      struct{ X, Y int32 }
}

func windowsGetCurrentThreadId() uint32 {
	return windows.GetCurrentThreadId()
}
