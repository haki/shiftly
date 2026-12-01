package report_test

import (
	"reflect"
	"strings"
	"testing"
	"time"

	"github.com/haki/shiftly/internal/activity"
	"github.com/haki/shiftly/internal/classify"
	"github.com/haki/shiftly/internal/report"
)

func TestApps(t *testing.T) {
	base := time.Date(2026, 11, 30, 9, 0, 0, 0, time.UTC)
	step := time.Minute
	rules := classify.Rules{AwayAfterMinutes: 5, Break: []classify.Rule{"steam.exe", "YouTube"}}

	var samples []activity.Sample
	add := func(n int, exe, title string, idle time.Duration) {
		for range n {
			samples = append(samples, activity.Sample{
				Time:  base.Add(time.Duration(len(samples)) * step),
				Exe:   exe,
				Title: title,
				Idle:  idle,
			})
		}
	}

	// Away first: away time also takes back the minutes before it without input.
	add(4, "Code.exe", "main.go", 10*time.Minute) // away, left out
	add(3, "Code.exe", "main.go", 0)
	add(2, "chrome.exe", "Go docs", 0)
	add(5, "chrome.exe", "Lofi - YouTube", 0) // longer than work, still below it
	add(1, "steam.exe", "Steam", 0)
	add(2, "", "", 0) // lock screen, left out

	got := report.Apps(samples, rules, step)

	want := []report.AppTotal{
		{Name: "Code.exe", Exe: "Code.exe", Kind: activity.Work, Time: 3 * time.Minute},
		{Name: "Go docs", Exe: "chrome.exe", Kind: activity.Work, Time: 2 * time.Minute},
		{Name: "YouTube", Exe: "chrome.exe", Kind: activity.Break, Rule: "YouTube", Time: 5 * time.Minute},
		{Name: "steam.exe", Exe: "steam.exe", Kind: activity.Break, Rule: "steam.exe", Time: 1 * time.Minute},
	}

	if !reflect.DeepEqual(got, want) {
		t.Errorf("got %+v\nwant %+v", got, want)
	}
}

func TestAppsMatchesAwayInReport(t *testing.T) {
	base := time.Date(2026, 11, 30, 9, 0, 0, 0, time.UTC)
	step := time.Minute
	rules := classify.Rules{AwayAfterMinutes: 5}

	// 10 minutes of typing, then 20 minutes without input.
	var samples []activity.Sample
	for i := range 30 {
		idle := time.Duration(max(i-9, 0)) * time.Minute
		samples = append(samples, activity.Sample{Time: base.Add(time.Duration(i) * step), Exe: "Code.exe", Title: "main.go", Idle: idle})
	}

	work := report.Totals(report.Blocks(samples, rules, step))[activity.Work]
	apps := report.Apps(samples, rules, step)
	if len(apps) != 1 || apps[0].Time != work {
		t.Errorf("Apps() = %+v, want Code.exe with %v like the report", apps, work)
	}
}

func TestName(t *testing.T) {
	tests := []struct {
		exe, title, want string
	}{
		{"Code.exe", "main.go - shiftly - Visual Studio Code", "Code.exe"},
		{"brave.exe", "Google - Brave", "Google"},
		{"brave.exe", "metemd / pnd-android-automation — Bitbucket - Brave", "Bitbucket"},
		{"chrome.exe", "(3) Lofi beats - YouTube - Google Chrome", "YouTube"},
		{"chrome.exe", "Pull requests · haki/shiftly · GitHub - Google Chrome", "GitHub"},
		{"msedge.exe", "Inbox | Outlook - Microsoft" + string(rune(0x200b)) + " Edge", "Outlook"},
		{"brave.exe", "GitHub - haki/shiftly: A small Windows tool that tracks work - Brave", "GitHub"},
		{"brave.exe", "(4) Forumları ara - R10.net - Brave", "R10.net"},
		{"brave.exe", "GitHub - haki/shiftly - Brave", "GitHub"},
		{"chrome.exe", "(20+) Facebook - Google Chrome", "Facebook"},
		{"chrome.exe", "sahibinden.com: Satılık, Kiralık, Emlak, Oto - Google Chrome", "sahibinden.com"},
		{"msedge.exe", "Lofi - YouTube and 2 more pages - Microsoft" + string(rune(0x200b)) + " Edge", "YouTube"},
		{"chrome.exe", "Opinion | Some Title - The New York Times - Google Chrome", "The New York Times"},
		{"firefox.exe", "Mozilla Firefox", "firefox.exe"},
		{"brave.exe", "", "brave.exe"},
	}

	for _, test := range tests {
		got := report.Name(activity.Sample{Exe: test.exe, Title: test.title})
		if got != test.want {
			t.Errorf("Name(%q, %q) = %q, want %q", test.exe, test.title, got, test.want)
		}
	}
}

func TestWriteApps(t *testing.T) {
	apps := []report.AppTotal{
		{Name: "Code.exe", Exe: "Code.exe", Kind: activity.Work, Time: 3*time.Hour + 10*time.Minute},
		{Name: "YouTube", Exe: "brave.exe", Kind: activity.Break, Rule: "YouTube", Time: 25 * time.Minute},
		{Name: "notepad.exe", Exe: "notepad.exe", Kind: activity.Work, Time: 15 * time.Second},
	}

	var sb strings.Builder
	report.WriteApps(&sb, apps)

	want := "Code.exe                          3h 10m  work\n" +
		"YouTube (brave.exe)                  25m  break  rule: YouTube\n"

	if got := sb.String(); got != want {
		t.Errorf("WriteApps() = %q, want %q", got, want)
	}
}

func TestWriteAppsAllShort(t *testing.T) {
	apps := []report.AppTotal{
		{Name: "Code.exe", Exe: "Code.exe", Kind: activity.Work, Time: 45 * time.Second},
	}

	var sb strings.Builder
	report.WriteApps(&sb, apps)

	want := "no program was used for a minute yet\n"

	if got := sb.String(); got != want {
		t.Errorf("WriteApps() = %q, want %q", got, want)
	}
}
