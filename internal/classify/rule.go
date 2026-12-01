// Package classify decides if a sample is work, a break, or time away.
package classify

import (
	"strings"

	"github.com/haki/shiftly/internal/activity"
)

// Rule matches a window. A rule ending in ".exe" matches the program name,
// anything else matches text in the window title. Case is ignored.
type Rule string

// Matches reports whether r matches the window in s. In a browser the title text is
// matched without the browser's name, so a rule like "Google" does not match every
// Chrome window.
func (r Rule) Matches(s activity.Sample) bool {
	return r.matches(s.Exe, strings.ToLower(s.Page()))
}

// matches checks r against a program name and a lowercase page title. Rules
// takes the title apart once for all its rules, since that is the slow part.
func (r Rule) matches(exe, page string) bool {
	// An empty rule would match every window and turn the whole day into a break.
	if r == "" {
		return false
	}

	if r.IsProgram() {
		return strings.EqualFold(exe, string(r))
	}

	return strings.Contains(page, strings.ToLower(string(r)))
}

// IsProgram reports whether r matches a program name rather than window title text.
func (r Rule) IsProgram() bool {
	return strings.HasSuffix(strings.ToLower(string(r)), ".exe")
}
