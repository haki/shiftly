package report

import (
	"fmt"
	"io"
	"strings"
	"time"
)

type DayTotal struct {
	Day  time.Time
	Work time.Duration
}

func WriteWeek(w io.Writer, days []DayTotal) {
	var total time.Duration

	for _, d := range days {
		total += d.Work
		bar := strings.Repeat("█", int(d.Work/time.Hour))
		line := fmt.Sprintf("%s %7s %s", d.Day.Format("Mon"), FormatDuration(d.Work), bar)

		// Trim so a day with no bar doesn't end in spaces.
		fmt.Fprintln(w, strings.TrimRight(line, " "))
	}

	fmt.Fprintf(w, "\nTotal  %s\n", FormatDuration(total))
}

func WeekStart(t time.Time) time.Time {
	// Weekday counts from Sunday (0), so shift it to make Monday 0
	offset := (int(t.Weekday()) + 6) % 7

	return time.Date(t.Year(), t.Month(), t.Day()-offset, 0, 0, 0, 0, t.Location())
}
