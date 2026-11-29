package winapi

import (
	"fmt"
	"time"
	"unsafe"

	"golang.org/x/sys/windows"
)

var (
	kernel32DLL          = windows.NewLazySystemDLL("kernel32.dll")
	procGetLastInputInfo = user32DLL.NewProc("GetLastInputInfo")
	procGetTickCount     = kernel32DLL.NewProc("GetTickCount")
)

// lastInputInfo matches LASTINPUTINFO in the Windows API, so field order and types must not change
type lastInputInfo struct {
	size     uint32
	tickTime uint32
}

// IdleTime returns how long it has been since the last key press or mouse move.
func IdleTime() (time.Duration, error) {
	info := lastInputInfo{
		// Windows checks size before it fills the struct
		size: uint32(unsafe.Sizeof(lastInputInfo{})),
	}

	ok, _, err := procGetLastInputInfo.Call(uintptr(unsafe.Pointer(&info)))
	if ok == 0 {
		return 0, fmt.Errorf("GetLastInputInfo error: %w", err)
	}

	nowTick, _, _ := procGetTickCount.Call()

	// Both are uint32 milliseconds since boot. The counter wraps every 49.7 days,
	// but uint32 subtraction still gives the right result.
	idleMs := uint32(nowTick) - info.tickTime

	return time.Duration(idleMs) * time.Millisecond, nil
}
