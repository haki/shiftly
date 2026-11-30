// Package classify decides if a sample is work, a break, or time away.
package classify

import (
	"strings"

	"github.com/haki/shiftly/internal/activity"
)

// Rule describes windows that count as a break.
// Empty fields match anything, but a rule needs at least one field set.
type Rule struct {
	// Exe matches the program name, ignoring case, like "steam.exe"
	Exe string `json:"exe"`
	// Title matches if the window title contains this text ignoring case.
	Title string `json:"title"`
}

func (r Rule) matches(s activity.Sample) bool {
	// An empty rule would match every window and turn the whole day into a break
	if r.Exe == "" && r.Title == "" {
		return false
	}

	if r.Exe != "" && !strings.EqualFold(r.Exe, s.Exe) {
		return false
	}

	if r.Title != "" && !strings.Contains(strings.ToLower(s.Title), strings.ToLower(r.Title)) {
		return false
	}

	return true
}
