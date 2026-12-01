package main

import (
	"bufio"
	"errors"
	"fmt"
	"io"
	"log"
	"os"
	"path/filepath"
	"strings"
	"time"

	"github.com/haki/shiftly/internal/activity"
	"github.com/haki/shiftly/internal/classify"
	"github.com/haki/shiftly/internal/report"
	"github.com/haki/shiftly/internal/store"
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

  run            record the active window, leave it open
                 (the commands below can be typed into it too)
  today          today's time blocks and totals
  week           work time per day this week
  apps           programs used today and how they count
  rules          show the break rules
  break <text>   count a program or window title as a break
  work <text>    remove a break rule
`)
}

// do runs one command. run also uses it for lines typed while recording.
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
	}

	return errUsage
}

func run(st *store.Store, rules classify.Rules, rulesPath string) {
	fmt.Println("recording, type today, week, apps, rules, break <text>, work <text> or help")

	lines := make(chan string)
	go readLines(os.Stdin, lines)

	// A ticker, not time.Sleep: a typed command runs right away instead of after the next sample.
	tick := time.NewTicker(sampleInterval)
	defer tick.Stop()

	for {
		select {
		case line := <-lines:
			runLine(line, st, &rules, rulesPath)

		case <-tick.C:
			// Read the rules every time, so "shiftly break" from another window works too.
			// On error keep the old rules: the file may be half written right now.
			if r, err := classify.Load(rulesPath); err != nil {
				fmt.Println("rules error:", err)
			} else {
				rules = r
			}

			record(st, rules)
		}
	}
}

// readLines sends each line typed into the console to lines.
func readLines(r io.Reader, lines chan<- string) {
	sc := bufio.NewScanner(r)
	for sc.Scan() {
		lines <- sc.Text()
	}
	// The channel is not closed: a closed channel would make run's select spin.
}

// runLine runs a command typed while recording. Errors are printed, so recording goes on.
func runLine(line string, st *store.Store, rules *classify.Rules, rulesPath string) {
	fields := strings.Fields(line)

	// Allow "shiftly today" too, out of habit.
	if len(fields) > 0 && strings.EqualFold(fields[0], "shiftly") {
		fields = fields[1:]
	}

	if len(fields) == 0 {
		return
	}

	err := do(strings.ToLower(fields[0]), fields[1:], st, rules, rulesPath)
	if errors.Is(err, errUsage) {
		usage()
	} else if err != nil {
		fmt.Println("error:", err)
	}
}

// record saves one sample of the active window and prints it.
func record(st *store.Store, rules classify.Rules) {
	w, err := winapi.ActiveWindow()
	if err != nil {
		fmt.Println("ActiveWindow error:", err)
		return
	}

	idleTime, err := winapi.IdleTime()
	if err != nil {
		fmt.Println("IdleTime error:", err)
		return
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
	rulesPath := filepath.Join(dir, "rules.json")
	rules, err := classify.Load(rulesPath)

	if err != nil {
		log.Fatalf("loading rules: %v", err)
	}

	if args[1] == "run" {
		run(st, rules, rulesPath)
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
