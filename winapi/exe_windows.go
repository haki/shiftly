package winapi

import (
	"fmt"
	"path/filepath"

	"golang.org/x/sys/windows"
)

func windowExe(hwnd uintptr) (string, error) {
	var pid uint32
	_, err := windows.GetWindowThreadProcessId(windows.HWND(hwnd), &pid)

	if err != nil {
		return "", fmt.Errorf("GetWindowThreadProcessId: %w", err)
	}

	// Limited access is enough to read the exe path and works without admin rights
	handle, err := windows.OpenProcess(windows.PROCESS_QUERY_LIMITED_INFORMATION, false, pid)

	if err != nil {
		return "", fmt.Errorf("OpenProcess failed: %w", err)
	}

	defer windows.CloseHandle(handle)

	buf := make([]uint16, windows.MAX_PATH)
	size := uint32(len(buf))
	err = windows.QueryFullProcessImageName(handle, 0, &buf[0], &size)

	if err != nil {
		return "", fmt.Errorf("QueryFullProcessImageName failed: %w", err)
	}

	exeName := filepath.Base(windows.UTF16ToString(buf[:size]))

	return exeName, nil
}
