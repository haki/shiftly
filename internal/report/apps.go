package report

import (
	"cmp"
	"fmt"
	"io"
	"slices"
	"time"

	"github.com/haki/shiftly/internal/activity"
	"github.com/haki/shiftly/internal/classify"
)

// AppTotal is the time spent in one program, counted as one kind.
type AppTotal struct {
	Exe  string
	Kind activity.Kind
	Time time.Duration
}

// Apps adds up the time spent in each program, longest first.
// A program can show up twice, for example chrome.exe as work and as a break on YouTube.
// Time away is left out. Each sample counts as one step.
func Apps(samples []activity.Sample, rules classify.Rules, step time.Duration) []AppTotal {
	type key struct {
		exe  string
		kind activity.Kind
	}
	totals := map[key]time.Duration{}

	for _, s := range samples {
		kind := rules.Kind(s)
		if kind == activity.Away {
			continue
		}
		totals[key{s.Exe, kind}] += step
	}

	var apps []AppTotal
	for k, d := range totals {
		apps = append(apps, AppTotal{Exe: k.exe, Kind: k.kind, Time: d})
	}

	// Map order is random, so sort by every field to get the same output each time.
	slices.SortFunc(apps, func(a, b AppTotal) int {
		return cmp.Or(
			cmp.Compare(b.Time, a.Time),
			cmp.Compare(a.Exe, b.Exe),
			cmp.Compare(a.Kind, b.Kind),
		)
	})

	return apps
}

// WriteApps prints one line per program. Programs used for less than a minute are skipped.
func WriteApps(w io.Writer, apps []AppTotal) {
	if len(apps) == 0 {
		fmt.Fprintln(w, "no samples for this day")
		return
	}

	printed := 0
	for _, a := range apps {
		if a.Time < time.Minute {
			continue
		}
		fmt.Fprintf(w, "%-24s %7s  %s\n", a.Exe, formatDuration(a.Time), a.Kind)
		printed++
	}

	if printed == 0 {
		fmt.Fprintln(w, "no program was used for a minute yet")
	}
}
