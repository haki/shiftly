package report

import (
	"cmp"
	"fmt"
	"io"
	"regexp"
	"slices"
	"strings"
	"time"

	"github.com/haki/shiftly/internal/activity"
	"github.com/haki/shiftly/internal/classify"
)

// AppTotal is the time spent in one program or website, counted as one kind.
type AppTotal struct {
	// Name is the website for a browser, like "YouTube", and the program for anything else.
	Name string
	Exe  string
	Kind activity.Kind
	// Rule is the break rule that matched. It is empty for work.
	Rule classify.Rule
	Time time.Duration
}

// IsSite reports whether a is a website in a browser.
func (a AppTotal) IsSite() bool {
	return a.Name != a.Exe
}

// BreakRule returns the rule that makes a a break: the site name for a website,
// the program name for anything else.
func (a AppTotal) BreakRule() classify.Rule {
	return classify.Rule(a.Name)
}

// kindOrder puts work before breaks in the list.
func kindOrder(k activity.Kind) int {
	if k == activity.Work {
		return 0
	}
	return 1
}

// Apps adds up the time spent in each program or website: work first, then breaks,
// each longest first.
// The same name can show up twice if a rule matches only some of its windows.
// Time away is left out, the same way the report counts it. Each sample counts as one step.
func Apps(samples []activity.Sample, rules classify.Rules, step time.Duration) []AppTotal {
	type key struct {
		name, exe string
		kind      activity.Kind
		rule      classify.Rule
	}
	totals := map[key]time.Duration{}

	// Blocks counts the minutes before a sample is idle long enough as away too.
	// Skip samples in those blocks, so the totals here match the report.
	blocks := Blocks(samples, rules, step)
	j := 0

	for _, s := range samples {
		for j < len(blocks) && !blocks[j].End.After(s.Time) {
			j++
		}
		if j < len(blocks) && blocks[j].Kind == activity.Away && !s.Time.Before(blocks[j].Start) {
			continue
		}

		kind := rules.Kind(s)
		if kind == activity.Away {
			continue
		}

		var rule classify.Rule
		if kind == activity.Break {
			rule, _ = rules.BreakRule(s)
		}

		totals[key{Name(s), s.Exe, kind, rule}] += step
	}

	var apps []AppTotal
	for k, d := range totals {
		apps = append(apps, AppTotal{Name: k.name, Exe: k.exe, Kind: k.kind, Rule: k.rule, Time: d})
	}

	// Work first and breaks below, so the two are easy to tell apart.
	// Map order is random, so sort by every field to get the same output each time.
	slices.SortFunc(apps, func(a, b AppTotal) int {
		return cmp.Or(
			cmp.Compare(kindOrder(a.Kind), kindOrder(b.Kind)),
			cmp.Compare(b.Time, a.Time),
			cmp.Compare(a.Name, b.Name),
			cmp.Compare(a.Exe, b.Exe),
			cmp.Compare(a.Kind, b.Kind),
			cmp.Compare(a.Rule, b.Rule),
		)
	})

	return apps
}

// unread is the "(3) " count of new messages some sites put in front of the title.
var unread = regexp.MustCompile(`^\(\d+\+?\)\s*`)

// domain is a web address like "R10.net" or "sahibinden.com" inside a longer text.
var domain = regexp.MustCompile(`(?i)[\p{L}\d-]+(\.[\p{L}\d-]+)*\.(com|net|org|io|dev|ai|app|co|tr)\b`)

// Name returns what s is about: the website for a browser, like "YouTube",
// and the program name for anything else.
func Name(s activity.Sample) string {
	if !s.IsBrowser() {
		return s.Exe
	}

	parts := activity.TitleSeparator.Split(unread.ReplaceAllString(s.Page(), ""), -1)
	site := strings.TrimSpace(parts[len(parts)-1])

	// A few sites put their name first, like "GitHub - haki/shiftly: A small Windows tool"
	// or "GitHub - haki/shiftly".
	if first := strings.TrimSpace(parts[0]); len(parts) > 1 && !looksLikeName(site) && looksLikeName(first) {
		site = first
	}
	// Some sites only name themselves inside a long text, like "sahibinden.com: Satılık, Kiralık".
	if d := domain.FindString(site); d != "" && !looksLikeName(site) {
		site = d
	}
	if site == "" {
		return s.Exe
	}

	return site
}

// looksLikeName reports whether s can be a site name, like "The New York Times":
// a few words and not a path.
func looksLikeName(s string) bool {
	return s != "" && words(s) <= 4 && !strings.Contains(s, "/")
}

func words(s string) int {
	return len(strings.Fields(s))
}

// WriteApps prints one line per program or website. Ones used for less than a minute are skipped.
func WriteApps(w io.Writer, apps []AppTotal) {
	if len(apps) == 0 {
		fmt.Fprintln(w, "no samples for this day")
		return
	}

	printed := 0
	for _, a := range apps {
		if a.Time < time.Minute {
			continue
		}

		name := a.Name
		if a.IsSite() {
			name += " (" + a.Exe + ")"
		}

		line := fmt.Sprintf("%-32s %7s  %-5s", name, FormatDuration(a.Time), a.Kind)
		if a.Rule != "" {
			line += fmt.Sprintf("  rule: %s", a.Rule)
		}

		fmt.Fprintln(w, strings.TrimRight(line, " "))
		printed++
	}

	if printed == 0 {
		fmt.Fprintln(w, "no program was used for a minute yet")
	}
}
