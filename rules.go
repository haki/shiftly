package main

import (
	"fmt"
	"log"
	"os"
	"strings"
	"time"

	"github.com/haki/shiftly/internal/classify"
	"github.com/haki/shiftly/internal/report"
	"github.com/haki/shiftly/internal/store"
)

func apps(st *store.Store, rules classify.Rules) {
	samples, err := st.Day(time.Now())
	if err != nil {
		log.Fatalf("error getting day: %v", err)
	}

	report.WriteApps(os.Stdout, report.Apps(samples, rules, sampleInterval))
}

func showRules(rules classify.Rules, path string) {
	fmt.Printf("away after %dm without input\n", rules.AwayAfterMinutes)

	words := make([]string, len(rules.Break))
	for i, r := range rules.Break {
		words[i] = string(r)
	}
	fmt.Printf("break: %s\n", strings.Join(words, ", "))

	fmt.Printf("\nrules file: %s\n", path)
}

// ruleArg joins the words after the command, so "shiftly break Prime Video" works without quotes.
func ruleArg(args []string) classify.Rule {
	rule := strings.TrimSpace(strings.Join(args, " "))
	if rule == "" {
		usage()
		os.Exit(2)
	}

	return classify.Rule(rule)
}

func addBreak(rules classify.Rules, path string, rule classify.Rule) {
	if !rules.AddBreak(rule) {
		fmt.Printf("%s is already a break\n", rule)
		return
	}

	if err := classify.Save(path, rules); err != nil {
		log.Fatalf("saving rules: %v", err)
	}

	fmt.Printf("%s now counts as a break\n", rule)
}

func removeBreak(rules classify.Rules, path string, rule classify.Rule) {
	if !rules.RemoveBreak(rule) {
		fmt.Printf("%s is not a break rule, see: shiftly rules\n", rule)
		return
	}

	if err := classify.Save(path, rules); err != nil {
		log.Fatalf("saving rules: %v", err)
	}

	fmt.Printf("%s now counts as work\n", rule)
}
