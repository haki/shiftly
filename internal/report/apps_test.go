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

	add(3, "Code.exe", "main.go", 0)
	add(2, "chrome.exe", "Go docs", 0)
	add(2, "chrome.exe", "Lofi - YouTube", 0)
	add(1, "steam.exe", "Steam", 0)
	add(4, "Code.exe", "main.go", 10*time.Minute) // away, left out
	add(2, "", "", 0)                             // lock screen, left out

	got := report.Apps(samples, rules, step)

	want := []report.AppTotal{
		{Exe: "Code.exe", Kind: activity.Work, Time: 3 * time.Minute},
		{Exe: "chrome.exe", Kind: activity.Break, Time: 2 * time.Minute},
		{Exe: "chrome.exe", Kind: activity.Work, Time: 2 * time.Minute},
		{Exe: "steam.exe", Kind: activity.Break, Time: 1 * time.Minute},
	}

	if !reflect.DeepEqual(got, want) {
		t.Errorf("got %+v\nwant %+v", got, want)
	}
}

func TestWriteApps(t *testing.T) {
	apps := []report.AppTotal{
		{Exe: "Code.exe", Kind: activity.Work, Time: 3*time.Hour + 10*time.Minute},
		{Exe: "steam.exe", Kind: activity.Break, Time: 25 * time.Minute},
		{Exe: "notepad.exe", Kind: activity.Work, Time: 15 * time.Second},
	}

	var sb strings.Builder
	report.WriteApps(&sb, apps)

	want := "Code.exe                  3h 10m  work\n" +
		"steam.exe                    25m  break\n"

	if got := sb.String(); got != want {
		t.Errorf("WriteApps() = %q, want %q", got, want)
	}
}

func TestWriteAppsAllShort(t *testing.T) {
	apps := []report.AppTotal{
		{Exe: "Code.exe", Kind: activity.Work, Time: 45 * time.Second},
	}

	var sb strings.Builder
	report.WriteApps(&sb, apps)

	want := "no program was used for a minute yet\n"

	if got := sb.String(); got != want {
		t.Errorf("WriteApps() = %q, want %q", got, want)
	}
}
