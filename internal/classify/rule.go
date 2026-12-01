// Package classify decides if a sample is work, a break, or time away.
package classify

import (
	"strings"

	"github.com/haki/shiftly/internal/activity"
)

// Rule matches a window. A rule ending in ".exe" matches the program name,
// anything else matches text in the window title. Case is ignored.
type Rule string

func (r Rule) matches(s activity.Sample) bool {
	// An empty rule would match every window and turn the whole day into a break.
	if r == "" {
		return false
	}

	text := strings.ToLower(string(r))

	if strings.HasSuffix(text, ".exe") {
		return strings.EqualFold(s.Exe, text)
	}

	return strings.Contains(strings.ToLower(s.Title), text)
}
