package main

import (
	"fmt"
	"os"
	"strings"
	"time"

	"github.com/haki/shiftly/internal/classify"
	"github.com/haki/shiftly/internal/report"
	"github.com/haki/shiftly/internal/store"
)

func apps(st *store.Store, rules classify.Rules) error {
	samples, err := st.Day(time.Now())
	if err != nil {
		return fmt.Errorf("reading today: %w", err)
	}

	report.WriteApps(os.Stdout, report.Apps(samples, rules, sampleInterval))
	return nil
}

func showRules(rules classify.Rules, path string) {
	fmt.Printf("away after %dm without input\n", rules.AwayAfterMinutes)

	fmt.Printf("break: %s\n", joinRules(rules.Break))
	if len(rules.Hide) > 0 {
		fmt.Printf("hidden, not recorded: %s\n", joinRules(rules.Hide))
	}

	fmt.Printf("\nrules file: %s\n", path)
}

func joinRules(rules []classify.Rule) string {
	words := make([]string, len(rules))
	for i, r := range rules {
		words[i] = string(r)
	}
	return strings.Join(words, ", ")
}

// ruleArg joins the words after the command, so "shiftly break Prime Video" works without quotes.
func ruleArg(args []string) (classify.Rule, error) {
	rule := strings.TrimSpace(strings.Join(args, " "))
	if rule == "" {
		return "", errUsage
	}

	return classify.Rule(rule), nil
}

func addBreak(rules *classify.Rules, path string, args []string) error {
	rule, err := ruleArg(args)
	if err != nil {
		return err
	}

	if !rules.AddBreak(rule) {
		fmt.Printf("%s is already a break\n", rule)
		return nil
	}

	if err := classify.Save(path, *rules); err != nil {
		return fmt.Errorf("saving rules: %w", err)
	}

	fmt.Printf("%s now counts as a break\n", rule)
	return nil
}

func removeBreak(rules *classify.Rules, path string, args []string) error {
	rule, err := ruleArg(args)
	if err != nil {
		return err
	}

	if !rules.RemoveBreak(rule) {
		fmt.Printf("%s is not a break rule, see: shiftly rules\n", rule)
		return nil
	}

	if err := classify.Save(path, *rules); err != nil {
		return fmt.Errorf("saving rules: %w", err)
	}

	fmt.Printf("%s now counts as work\n", rule)
	return nil
}

func hide(st *store.Store, rules *classify.Rules, path string, args []string) error {
	rule, err := ruleArg(args)
	if err != nil {
		return err
	}

	// Save the rule first: if deleting fails, at least nothing new is recorded.
	if rules.AddHide(rule) {
		if err := classify.Save(path, *rules); err != nil {
			return fmt.Errorf("saving rules: %w", err)
		}
	}

	n, err := st.Delete(rule.Matches)
	if err != nil {
		return fmt.Errorf("deleting records: %w", err)
	}

	fmt.Printf("deleted %d records of %s, it won't be recorded again\n", n, rule)
	return nil
}

func unhide(rules *classify.Rules, path string, args []string) error {
	rule, err := ruleArg(args)
	if err != nil {
		return err
	}

	if !rules.RemoveHide(rule) {
		fmt.Printf("%s is not hidden, see: shiftly rules\n", rule)
		return nil
	}

	if err := classify.Save(path, *rules); err != nil {
		return fmt.Errorf("saving rules: %w", err)
	}

	fmt.Printf("%s is recorded again\n", rule)
	return nil
}
