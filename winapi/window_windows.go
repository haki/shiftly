// Package winapi reads the active window and idle time on Windows.
package winapi

import (
	"fmt"
	"unsafe"

	"golang.org/x/sys/windows"
)

var (
	user32DLL                = windows.NewLazySystemDLL("user32.dll")
	procGetForegroundWindow  = user32DLL.NewProc("GetForegroundWindow")
	procGetWindowTextLengthW = user32DLL.NewProc("GetWindowTextLengthW")
	procGetWindowTextW       = user32DLL.NewProc("GetWindowTextW")
)

// Window is the window in front at one moment.
type Window struct {
	Title string
	// Exe is the program file name, like "Code.exe"
	Exe string
}

func windowTitle(hwnd uintptr) (string, error) {
	length, _, _ := procGetWindowTextLengthW.Call(hwnd)

	if length == 0 {
		return "", nil
	}

	// +1 for the 0 that Windows puts at the end of the text.
	buf := make([]uint16, length+1)

	copied, _, err := procGetWindowTextW.Call(hwnd, uintptr(unsafe.Pointer(&buf[0])), uintptr(len(buf)))

	if copied == 0 {
		return "", fmt.Errorf("GetWindowTextW failed: %w", err)
	}

	return windows.UTF16ToString(buf), nil
}

// ActiveWindow returns the window in front
// It returns an empty Window if there is none, e.g. one the lock screen
func ActiveWindow() (Window, error) {
	hwnd, _, _ := procGetForegroundWindow.Call()
	if hwnd == 0 {
		return Window{}, nil
	}

	title, err := windowTitle(hwnd)
	if err != nil {
		return Window{}, err
	}

	exe, err := windowExe(hwnd)
	if err != nil {
		return Window{}, err
	}

	return Window{Title: title, Exe: exe}, nil
}
