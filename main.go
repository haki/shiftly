package main

import (
	"fmt"
	"log"
	"os"
	"path/filepath"
	"time"

	"github.com/haki/shiftly/internal/activity"
	"github.com/haki/shiftly/internal/classify"
	"github.com/haki/shiftly/internal/report"
	"github.com/haki/shiftly/internal/store"
	"github.com/haki/shiftly/winapi"
)

const sampleInterval = 15 * time.Second

func week(st *store.Store, rules classify.Rules) {
	now := time.Now()
	start := report.WeekStart(now)

	var days []report.DayTotal

	// AddDate, not Add(24*time.Hour): a day with a clock change is not 24 hours long.
	for day := start; !day.After(now); day = day.AddDate(0, 0, 1) {
		s, err := st.Day(day)
		if err != nil {
			log.Fatal(err)
		}

		blocks := report.Blocks(s, rules, sampleInterval)
		totals := report.Totals(blocks)

		days = append(days, report.DayTotal{Day: day, Work: totals[activity.Work]})
	}

	report.WriteWeek(os.Stdout, days)
}

func today(st *store.Store, rules classify.Rules) {
	samples, err := st.Day(time.Now())
	if err != nil {
		log.Fatalf("error getting day: %v", err)
	}

	blocks := report.Blocks(samples, rules, sampleInterval)

	report.WriteDay(os.Stdout, blocks)
}

func usage() {
	fmt.Fprintf(os.Stderr, "usage: shiftly [options]\n")
	fmt.Fprintf(os.Stderr, "options: run | today | week\n")
}

func run(st *store.Store, rules classify.Rules) {
	for {
		time.Sleep(sampleInterval)

		w, err := winapi.ActiveWindow()

		if err != nil {
			fmt.Println("ActiveWindow error:", err)
			continue
		}

		idleTime, err := winapi.IdleTime()

		if err != nil {
			fmt.Println("IdleTime error:", err)
			continue
		}

		s := activity.Sample{
			Time:  time.Now(),
			Exe:   w.Exe,
			Title: w.Title,
			Idle:  idleTime,
		}

		if err := st.Append(s); err != nil {
			fmt.Println("Append error:", err)
		}

		fmt.Printf("%s %-5s %-15s idle %-6v %s\n", s.Time.Format("15:04:05"), rules.Kind(s), s.Exe, s.Idle.Round(time.Second), s.Title)

	}
}

func main() {
	args := os.Args

	if len(args) < 2 {
		usage()
		os.Exit(2)
	}

	dir, err := store.DefaultDir()
	if err != nil {
		log.Fatalf("data folder: %v", err)
	}

	st := store.New(dir)
	rules, err := classify.Load(filepath.Join(dir, "rules.json"))

	if err != nil {
		log.Fatalf("loading rules: %v", err)
	}

	switch args[1] {
	case "run":
		run(st, rules)
	case "today":
		today(st, rules)
	case "week":
		week(st, rules)
	default:
		usage()
		os.Exit(2)
	}
}
