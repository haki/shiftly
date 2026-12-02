package classify

import (
	"encoding/json"
	"errors"
	"fmt"
	"io/fs"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"time"

	"github.com/haki/shiftly/internal/activity"
)

// Rules decides if a sample is work, a break, or time away.
type Rules struct {
	// AwayAfterMinutes is how long without input counts as away.
	AwayAfterMinutes int `json:"away_after_minutes"`
	// Break lists the windows that count as a break.
	Break []Rule `json:"break"`
	// Hide lists the windows that are never recorded, like private pages.
	Hide []Rule `json:"hide,omitempty"`
}

// Default returns the rules used when there is no rules file yet.
func Default() Rules {
	return Rules{
		AwayAfterMinutes: 5,
		Break:            []Rule{"steam.exe", "YouTube", "Netflix", "Twitch"},
	}
}

// Kind returns how time of s is counted
func (r Rules) Kind(s activity.Sample) activity.Kind {
	// Away is checked first: a game left open while you are out is still time away.
	if s.Exe == "" {
		return activity.Away
	}

	if s.Idle >= time.Duration(r.AwayAfterMinutes)*time.Minute {
		return activity.Away
	}

	if _, ok := r.BreakRule(s); ok {
		return activity.Break
	}

	return activity.Work
}

// BreakRule returns the first break rule that matches s, to show why s is a break.
// It does not check for time away.
func (r Rules) BreakRule(s activity.Sample) (Rule, bool) {
	page := strings.ToLower(s.Page())
	for _, rr := range r.Break {
		if rr.matches(s.Exe, page) {
			return rr, true
		}
	}

	return "", false
}

// Hidden reports whether s matches a hide rule and must not be recorded.
func (r Rules) Hidden(s activity.Sample) bool {
	page := strings.ToLower(s.Page())
	return slices.ContainsFunc(r.Hide, func(rr Rule) bool { return rr.matches(s.Exe, page) })
}

// AddHide adds a hide rule. It returns false if the rule is already there.
func (r *Rules) AddHide(rule Rule) bool {
	if indexOf(r.Hide, rule) >= 0 {
		return false
	}

	r.Hide = append(r.Hide, rule)
	return true
}

// RemoveHide removes a hide rule. It returns false if there was no such rule.
func (r *Rules) RemoveHide(rule Rule) bool {
	i := indexOf(r.Hide, rule)
	if i < 0 {
		return false
	}

	r.Hide = slices.Delete(r.Hide, i, i+1)
	return true
}

// AddBreak adds a break rule. It returns false if the rule is already there.
func (r *Rules) AddBreak(rule Rule) bool {
	if r.find(rule) >= 0 {
		return false
	}

	r.Break = append(r.Break, rule)
	return true
}

// RemoveBreak removes a break rule. It returns false if there was no such rule.
func (r *Rules) RemoveBreak(rule Rule) bool {
	i := r.find(rule)
	if i < 0 {
		return false
	}

	r.Break = slices.Delete(r.Break, i, i+1)
	return true
}

func (r Rules) find(rule Rule) int {
	return indexOf(r.Break, rule)
}

func indexOf(rules []Rule, rule Rule) int {
	return slices.IndexFunc(rules, func(b Rule) bool {
		return strings.EqualFold(string(b), string(rule))
	})
}

// Load reads the rules file at path. If the file does not exist, it returns Default().
func Load(path string) (Rules, error) {
	data, err := os.ReadFile(path)

	if errors.Is(err, fs.ErrNotExist) {
		return Default(), nil
	}

	if err != nil {
		return Rules{}, fmt.Errorf("read: %w", err)
	}

	// Start from the defaults, so a field missing in the file keeps its default value.
	r := Default()
	if err := json.Unmarshal(data, &r); err != nil {
		return Rules{}, fmt.Errorf("parse rules: %w", err)
	}

	if r.AwayAfterMinutes <= 0 {
		return Rules{}, fmt.Errorf("away_after_minutes must be greater than zero")
	}

	return r, nil
}

// Save writes the rules to path and creates its folder if needed.
func Save(path string, r Rules) error {
	data, err := json.MarshalIndent(r, "", "  ")
	if err != nil {
		return fmt.Errorf("encode rules: %w", err)
	}

	if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
		return fmt.Errorf("create folder: %w", err)
	}

	if err := os.WriteFile(path, append(data, '\n'), 0o644); err != nil {
		return fmt.Errorf("write rules: %w", err)
	}

	return nil
}
