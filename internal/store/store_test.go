package store_test

import (
	"testing"
	"time"

	"github.com/haki/shiftly/internal/activity"
	"github.com/haki/shiftly/internal/store"
)

func TestAppendAndDay(t *testing.T) {
	st := store.New(t.TempDir())
	day := time.Date(2026, 11, 29, 9, 0, 0, 0, time.Local)

	want := []activity.Sample{
		{
			Time:  day,
			Exe:   "Code.exe",
			Title: "Shiftly",
			Idle:  0,
		},
		{
			Time:  day.Add(15 * time.Second),
			Exe:   "chrome.exe",
			Title: "Idle",
			Idle:  3 * time.Second,
		},
	}

	for _, s := range want {
		if err := st.Append(s); err != nil {
			t.Fatalf("Append: %v", err)
		}
	}

	got, err := st.Day(day)
	if err != nil {
		t.Fatalf("Day: %v", err)
	}

	if len(got) != len(want) {
		t.Fatalf("Day: want %d items, got %d", len(want), len(got))
	}

	for i := range want {
		// Use Equal, not ==, because a time read back from JSON can hold the same moment in a different form.
		if !got[i].Time.Equal(want[i].Time) {
			t.Errorf("sample %d: got %+v, want %+v", i, got[i], want[i])
		}

		if got[i].Exe != want[i].Exe {
			t.Errorf("sample %d: got %s, want %s", i, got[i].Exe, want[i].Exe)
		}

		if got[i].Title != want[i].Title {
			t.Errorf("sample %d: got %s, want %s", i, got[i].Title, want[i].Title)
		}

		if got[i].Idle != want[i].Idle {
			t.Errorf("sample %d: got %s, want %s", i, got[i].Idle, want[i].Idle)
		}

	}
}

func TestDayWithoutFile(t *testing.T) {
	s := store.New(t.TempDir())
	day := time.Date(2026, 11, 25, 9, 0, 0, 0, time.Local)
	got, err := s.Day(day)

	if err != nil {
		t.Fatalf("Day: %v", err)
	}

	if len(got) != 0 {
		t.Fatalf("Day: want 0 items, got %d", len(got))
	}
}

func TestDelete(t *testing.T) {
	dir := t.TempDir()
	st := store.New(dir)
	day1 := time.Date(2026, 11, 29, 9, 0, 0, 0, time.Local)
	day2 := day1.AddDate(0, 0, 1)

	for _, s := range []activity.Sample{
		{Time: day1, Exe: "Code.exe", Title: "main.go"},
		{Time: day1.Add(time.Minute), Exe: "secret.exe"},
		{Time: day2, Exe: "secret.exe"},
		{Time: day2.Add(time.Minute), Exe: "Code.exe", Title: "store.go"},
	} {
		if err := st.Append(s); err != nil {
			t.Fatalf("Append: %v", err)
		}
	}

	n, err := st.Delete(func(s activity.Sample) bool { return s.Exe == "secret.exe" })
	if err != nil {
		t.Fatalf("Delete: %v", err)
	}
	if n != 2 {
		t.Errorf("Delete removed %d samples, want 2", n)
	}

	for _, day := range []time.Time{day1, day2} {
		got, err := st.Day(day)
		if err != nil {
			t.Fatalf("Day: %v", err)
		}
		if len(got) != 1 || got[0].Exe != "Code.exe" {
			t.Errorf("Day(%s) = %+v, want only Code.exe", day.Format(time.DateOnly), got)
		}
	}
}
