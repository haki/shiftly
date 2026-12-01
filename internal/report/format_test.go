package report

import (
	"strings"
	"testing"
	"time"

	"github.com/haki/shiftly/internal/activity"
)

func TestWriteDay(t *testing.T) {
	blocks := []Block{
		{
			Start: time.Date(2020, 1, 1, 9, 0, 0, 0, time.UTC),
			End:   time.Date(2020, 1, 1, 12, 30, 0, 0, time.UTC),
			Kind:  activity.Work,
		},
		{
			Start: time.Date(2020, 1, 1, 12, 30, 0, 0, time.UTC),
			End:   time.Date(2020, 1, 1, 12, 30, 20, 0, time.UTC),
			Kind:  activity.Break,
		},
	}

	var sb strings.Builder
	WriteDay(&sb, blocks)

	want := "09:00 - 12:30 work   3h 30m\n" +
		"\n" +
		"work 3h 30m break 0m away 0m\n"

	if want != sb.String() {
		t.Errorf("got:\n%s\nwant:\n%s", sb.String(), want)
	}
}

func TestTotals(t *testing.T) {
	blocks := []Block{
		{
			Start: time.Date(2020, time.April, 14, 9, 0, 0, 0, time.UTC),
			End:   time.Date(2020, time.April, 14, 11, 0, 0, 0, time.UTC),
			Kind:  activity.Work,
		},
		{
			Start: time.Date(2020, time.April, 14, 11, 0, 0, 0, time.UTC),
			End:   time.Date(2020, time.April, 14, 11, 30, 0, 0, time.UTC),
			Kind:  activity.Break,
		},
		{
			Start: time.Date(2020, time.April, 14, 12, 0, 0, 0, time.UTC),
			End:   time.Date(2020, time.April, 14, 13, 0, 0, 0, time.UTC),
			Kind:  activity.Work,
		},
	}

	totals := Totals(blocks)

	if totals[activity.Work] != 3*time.Hour || totals[activity.Break] != 30*time.Minute || totals[activity.Away] != 0*time.Minute {
		t.Fatalf("totalWork=%s, totalBreak=%s", totals[activity.Work], totals[activity.Break])
	}
}

func TestFormatDuration(t *testing.T) {
	tests := []struct {
		d    time.Duration
		want string
	}{
		{
			d:    0,
			want: "0m",
		},
		{
			d:    44 * time.Minute,
			want: "44m",
		},
		{
			d:    3*time.Hour + 39*time.Minute,
			want: "3h 39m",
		},
		{
			d:    2 * time.Hour,
			want: "2h 0m",
		},
		{
			d:    59*time.Minute + 49*time.Second,
			want: "1h 0m",
		},
	}

	for _, test := range tests {
		f := FormatDuration(test.d)
		if f != test.want {
			t.Errorf("FormatDuration(%d) = %s, want %s", test.d, f, test.want)
		}
	}
}
