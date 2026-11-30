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
			rule:  Rule{Exe: "steam.exe"},
			exe:   "steam.exe",
			title: "Steam",
			want:  true,
		},
		{
			name:  "exe ignores case",
			rule:  Rule{Exe: "Steam.exe"},
			exe:   "steam.exe",
			title: "Steam",
			want:  true,
		},
		{
			name:  "other exe",
			rule:  Rule{Exe: "steam.exe"},
			exe:   "Code.exe",
			title: "main.go",
			want:  false,
		},
		{
			name:  "title contains text",
			rule:  Rule{Title: "Youtube"},
			exe:   "chrome.exe",
			title: "Cat video - Youtube - Google Chrome",
			want:  true,
		},
		{
			name:  "title ignores case",
			rule:  Rule{Title: "youtube"},
			exe:   "chrome.exe",
			title: "Cat video - Youtube - Google Chrome",
			want:  true,
		},
		{
			name:  "title without text",
			rule:  Rule{Title: "Youtube"},
			exe:   "chrome.exe",
			title: "Go docs - Google Chrome",
			want:  false,
		},
		{
			name:  "both fields must match",
			rule:  Rule{Exe: "chrome.exe", Title: "Youtube"},
			exe:   "firefox.exe",
			title: "Cat video - Youtube",
			want:  false,
		},
		{
			name:  "empty rule",
			rule:  Rule{},
			exe:   "Code.exe",
			title: "main.go",
			want:  false,
		},
		{
			name:  "lock screen",
			rule:  Rule{Title: "Youtube"},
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
			got := tt.rule.matches(s)

			if tt.want != got {
				t.Errorf("got %v, want %v", got, tt.want)
			}
		})
	}
}
