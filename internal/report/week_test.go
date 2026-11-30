package report_test

import (
	"strings"
	"testing"
	"time"

	"github.com/haki/shiftly/internal/report"
)

func TestWriteWeek(t *testing.T) {
	days := []report.DayTotal{
		{
			Day:  time.Date(2026, time.November, 30, 0, 0, 0, 0, time.UTC),
			Work: 8*time.Hour + 10*time.Minute,
		},
		{
			Day:  time.Date(2026, time.December, 1, 0, 0, 0, 0, time.UTC),
			Work: 0 * time.Hour,
		},
		{
			Day:  time.Date(2026, time.December, 2, 0, 0, 0, 0, time.UTC),
			Work: 2*time.Hour + 5*time.Minute,
		},
	}

	var sb strings.Builder
	report.WriteWeek(&sb, days)

	want := "Mon  8h 10m ████████\n" +
		"Tue      0m\n" +
		"Wed   2h 5m ██\n" +
		"\n" +
		"Total  10h 15m\n"

	if got := sb.String(); got != want {
		t.Errorf("WriteWeek() = %q, want %q", got, want)
	}
}

func TestWeekStart(t *testing.T) {
	tests := []struct {
		name string
		t    time.Time
		want time.Time
	}{
		{
			name: "monday",
			t:    time.Date(2026, 11, 30, 9, 0, 0, 0, time.UTC),
			want: time.Date(2026, 11, 30, 0, 0, 0, 0, time.UTC),
		},
		{
			name: "wednesday",
			t:    time.Date(2026, 12, 2, 15, 30, 0, 0, time.UTC),
			want: time.Date(2026, 11, 30, 0, 0, 0, 0, time.UTC),
		},
		{
			name: "sunday",
			t:    time.Date(2026, 12, 6, 23, 59, 0, 0, time.UTC),
			want: time.Date(2026, 11, 30, 0, 0, 0, 0, time.UTC),
		},
		{
			name: "across years",
			t:    time.Date(2027, 1, 1, 12, 0, 0, 0, time.UTC),
			want: time.Date(2026, 12, 28, 0, 0, 0, 0, time.UTC),
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got := report.WeekStart(tt.t)
			if !got.Equal(tt.want) {
				t.Errorf("WeekStart() = %v, want %v", got, tt.want)
			}
		})
	}
}
