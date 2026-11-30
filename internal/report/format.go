package report

import (
	"fmt"
	"io"
	"time"

	"github.com/haki/shiftly/internal/activity"
)

func WriteDay(w io.Writer, blocks []Block) {
	if len(blocks) < 1 {
		fmt.Fprintln(w, "no samples for this day")
		return
	}

	for _, b := range blocks {
		if b.Duration() < time.Minute {
			continue
		}
		fmt.Fprintf(w, "%s - %s %-5s %7s\n", b.Start.Format("15:04"), b.End.Format("15:04"), b.Kind, formatDuration(b.Duration()))
	}

	t := Totals(blocks)

	fmt.Fprintf(w, "\nwork %s break %s away %s\n", formatDuration(t[activity.Work]), formatDuration(t[activity.Break]), formatDuration(t[activity.Away]))
}

func Totals(blocks []Block) map[activity.Kind]time.Duration {
	totals := map[activity.Kind]time.Duration{}

	for _, b := range blocks {
		totals[b.Kind] += b.Duration()
	}

	return totals
}

func formatDuration(d time.Duration) string {
	d = d.Round(time.Minute)
	h := d / time.Hour
	m := (d % time.Hour) / time.Minute

	if h > 0 {
		return fmt.Sprintf("%dh %dm", h, m)
	}

	return fmt.Sprintf("%dm", m)
}
