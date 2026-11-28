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

// GetActiveWindowTitle returns the title of the window in front
// It returns an empty string if there is no such window.
func GetActiveWindowTitle() (string, error) {
	hwnd, _, _ := procGetForegroundWindow.Call()

	// No window in front, e.g. on the lock screen. Not an error.
	if hwnd == 0 {
		return "", nil
	}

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
