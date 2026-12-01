package activity_test

import (
	"testing"

	"github.com/haki/shiftly/internal/activity"
)

func TestPage(t *testing.T) {
	tests := []struct {
		exe, title, want string
	}{
		{"chrome.exe", "Lofi - YouTube - Google Chrome", "Lofi - YouTube"},
		{"msedge.exe", "Inbox | Outlook - Microsoft" + string(rune(0x200b)) + " Edge", "Inbox | Outlook"},
		{"brave.exe", "Brave", ""},
		{"firefox.exe", "Mozilla Firefox", ""},
		{"brave.exe", "New Tab - Brave", "New Tab"},
		{"msedge.exe", "Lofi - YouTube and 4 more pages - Personal - Microsoft" + string(rune(0x200b)) + " Edge", "Lofi - YouTube"},
		{"firefox.exe", "Lofi - YouTube — Mozilla Firefox Private Browsing", "Lofi - YouTube"},
		{"msedge.exe", "Lofi - YouTube - Personal - Microsoft" + string(rune(0x200b)) + " Edge", "Lofi - YouTube"},
		{"msedge.exe", "Lofi - YouTube - [InPrivate] - Microsoft" + string(rune(0x200b)) + " Edge", "Lofi - YouTube"},
		{"chrome.exe", "Team - Work - Google Chrome", "Team - Work"},
		{"Code.exe", "main.go - Visual Studio Code", "main.go - Visual Studio Code"},
	}

	for _, test := range tests {
		got := activity.Sample{Exe: test.exe, Title: test.title}.Page()
		if got != test.want {
			t.Errorf("Page(%q, %q) = %q, want %q", test.exe, test.title, got, test.want)
		}
	}
}
