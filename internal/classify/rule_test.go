package classify

import (
	"testing"

	"github.com/haki/shiftly/internal/activity"
)

func TestRuleMatches(t *testing.T) {
	tests := []struct {
		name  string
		rule  Rule
		exe   string
		title string
		want  bool
	}{
		{
			name:  "exe matches",
			rule:  "steam.exe",
			exe:   "steam.exe",
			title: "Steam",
			want:  true,
		},
		{
			name:  "exe ignores case",
			rule:  "steam.exe",
			exe:   "Steam.exe",
			title: "Steam",
			want:  true,
		},
		{
			name:  "other exe",
			rule:  "steam.exe",
			exe:   "Code.exe",
			title: "main.go",
			want:  false,
		},
		{
			name:  "exe rule does not look at the title",
			rule:  "steam.exe",
			exe:   "chrome.exe",
			title: "How to uninstall steam.exe - Google Chrome",
			want:  false,
		},
		{
			name:  "title contains text",
			rule:  "YouTube",
			exe:   "chrome.exe",
			title: "Lofi - YouTube - Google Chrome",
			want:  true,
		},
		{
			name:  "title ignores case",
			rule:  "youtube",
			exe:   "chrome.exe",
			title: "Lofi - YouTube - Google Chrome",
			want:  true,
		},
		{
			name:  "title without text",
			rule:  "YouTube",
			exe:   "chrome.exe",
			title: "Go docs - Google Chrome",
			want:  false,
		},
		{
			name:  "browser name is not part of the page",
			rule:  "Google",
			exe:   "chrome.exe",
			title: "Lofi - YouTube - Google Chrome",
			want:  false,
		},
		{
			name:  "browser name in another program",
			rule:  "Google",
			exe:   "notepad.exe",
			title: "notes - Google Chrome",
			want:  true,
		},
		{
			name:  "empty rule",
			rule:  "",
			exe:   "Code.exe",
			title: "main.go",
			want:  false,
		},
		{
			name:  "lock screen",
			rule:  "YouTube",
			exe:   "",
			title: "",
			want:  false,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			s := activity.Sample{
				Title: tt.title,
				Exe:   tt.exe,
			}
			got := tt.rule.Matches(s)

			if tt.want != got {
				t.Errorf("got %v, want %v", got, tt.want)
			}
		})
	}
}
