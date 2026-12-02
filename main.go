package main

import (
	"errors"
	"fmt"
	"log"
	"os"
	"path/filepath"
	"time"

	"github.com/haki/shiftly/internal/activity"
	"github.com/haki/shiftly/internal/classify"
	"github.com/haki/shiftly/internal/report"
	"github.com/haki/shiftly/internal/store"
	"github.com/haki/shiftly/internal/tui"
	"github.com/haki/shiftly/winapi"
)

const sampleInterval = 15 * time.Second

// errUsage means the command or its arguments were wrong.
var errUsage = errors.New("usage")

func week(st *store.Store, rules classify.Rules) error {
	now := time.Now()
	start := report.WeekStart(now)

	var days []report.DayTotal

	// AddDate, not Add(24*time.Hour): a day with a clock change is not 24 hours long.
	for day := start; !day.After(now); day = day.AddDate(0, 0, 1) {
		s, err := st.Day(day)
		if err != nil {
			return fmt.Errorf("reading %s: %w", day.Format("2006-01-02"), err)
		}

		blocks := report.Blocks(s, rules, sampleInterval)
		totals := report.Totals(blocks)

		days = append(days, report.DayTotal{Day: day, Work: totals[activity.Work]})
	}

	report.WriteWeek(os.Stdout, days)
	return nil
}

func today(st *store.Store, rules classify.Rules) error {
	samples, err := st.Day(time.Now())
	if err != nil {
		return fmt.Errorf("reading today: %w", err)
	}

	blocks := report.Blocks(samples, rules, sampleInterval)

	report.WriteDay(os.Stdout, blocks)
	return nil
}

func usage() {
	fmt.Fprint(os.Stderr, `usage: shiftly <command>

  run            record the active window and show live reports, leave it open
  today          today's time blocks and totals
  week           work time per day this week
  apps           programs used today and how they count
  rules          show the break rules
  break <text>   count a program or window title as a break
  work <text>    remove a break rule
  hide <text>    delete a program or window title from all days and stop recording it
  unhide <text>  record it again
`)
}

// do runs one command.
func do(cmd string, args []string, st *store.Store, rules *classify.Rules, rulesPath string) error {
	switch cmd {
	case "today":
		return today(st, *rules)
	case "week":
		return week(st, *rules)
	case "apps":
		return apps(st, *rules)
	case "rules":
		showRules(*rules, rulesPath)
		return nil
	case "break":
		return addBreak(rules, rulesPath, args)
	case "work":
		return removeBreak(rules, rulesPath, args)
	case "hide":
		return hide(st, rules, rulesPath, args)
	case "unhide":
		return unhide(rules, rulesPath, args)
	}

	return errUsage
}

func run(st *store.Store, rules classify.Rules, rulesPath string) error {
	return tui.Run(tui.Config{
		Store:     st,
		Rules:     rules,
		RulesPath: rulesPath,
		Step:      sampleInterval,
		Sample:    takeSample,
	})
}

// takeSample reads the active window and how long there was no input.
func takeSample() (activity.Sample, error) {
	w, err := winapi.ActiveWindow()
	if err != nil {
		return activity.Sample{}, fmt.Errorf("active window: %w", err)
	}

	idle, err := winapi.IdleTime()
	if err != nil {
		return activity.Sample{}, fmt.Errorf("idle time: %w", err)
	}

	return activity.Sample{Time: time.Now(), Exe: w.Exe, Title: w.Title, Idle: idle}, nil
}

func main() {
	args := os.Args

	dir, err := store.DefaultDir()
	if err != nil {
		log.Fatalf("data folder: %v", err)
	}

	st := store.New(dir)
	rulesPath := filepath.Join(dir, "rules.json")
	rules, err := classify.Load(rulesPath)

	if err != nil {
		log.Fatalf("loading rules: %v", err)
	}

	if len(args) < 2 || args[1] == "run" {
		if err := run(st, rules, rulesPath); err != nil {
			log.Fatal(err)
		}
		return
	}

	err = do(args[1], args[2:], st, &rules, rulesPath)
	if errors.Is(err, errUsage) {
		usage()
		os.Exit(2)
	}

	if err != nil {
		log.Fatal(err)
	}
}
