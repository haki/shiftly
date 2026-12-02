package tui

import (
	"os"
	"path/filepath"
	"reflect"
	"regexp"
	"strings"
	"testing"
	"time"

	tea "github.com/charmbracelet/bubbletea"
	"github.com/charmbracelet/x/ansi"

	"github.com/haki/shiftly/internal/activity"
	"github.com/haki/shiftly/internal/classify"
	"github.com/haki/shiftly/internal/store"
)

// newTestModel records titles in a temporary folder, one sample each, in order.
func newTestModel(t *testing.T, rules classify.Rules, samples ...activity.Sample) model {
	t.Helper()

	dir := t.TempDir()
	st := store.New(dir)
	path := filepath.Join(dir, "rules.json")
	if err := classify.Save(path, rules); err != nil {
		t.Fatal(err)
	}

	now := time.Now()
	for i, s := range samples {
		s.Time = now.Add(time.Duration(i-len(samples)) * time.Second)
		if err := st.Append(s); err != nil {
			t.Fatal(err)
		}
	}

	// A tick records the lock screen, which counts as away and changes no row.
	lock := func() (activity.Sample, error) { return activity.Sample{Time: time.Now()}, nil }

	m := newModel(Config{Store: st, Rules: rules, RulesPath: path, Step: 15 * time.Second, Sample: lock})
	m.width, m.height = 80, 24
	return m
}

func key(m model, k string) model {
	var msg tea.KeyMsg
	switch k {
	case "down":
		msg = tea.KeyMsg{Type: tea.KeyDown}
	case "enter":
		msg = tea.KeyMsg{Type: tea.KeyEnter}
	default:
		msg = tea.KeyMsg{Type: tea.KeyRunes, Runes: []rune(k)}
	}

	next, _ := m.Update(msg)
	return next.(model)
}

func tickOnce(m model) model {
	next, _ := m.Update(tickMsg(time.Now()))
	return next.(model)
}

func chrome(title string) activity.Sample {
	return activity.Sample{Exe: "chrome.exe", Title: title + " - Google Chrome"}
}

func TestCatches(t *testing.T) {
	m := newTestModel(t, classify.Rules{AwayAfterMinutes: 5},
		chrome("Google"),
		chrome("Untitled - Google Docs"),
		chrome("Untitled - Google Docs"),
		chrome("Lofi - YouTube"),
	)

	// The browser's own name must not make every Chrome window match.
	if got, want := m.catches("Google"), []string{"Google Docs", "Google"}; !reflect.DeepEqual(got, want) {
		t.Errorf("catches(Google) = %q, want %q", got, want)
	}
	if got := m.catches("Netflix"); len(got) != 0 {
		t.Errorf("catches(Netflix) = %q, want nothing", got)
	}
}

func TestHintWarnsAboutOtherRows(t *testing.T) {
	m := newTestModel(t, classify.Rules{AwayAfterMinutes: 5},
		chrome("Untitled - Google Docs"),
		chrome("Untitled - Google Docs"),
		chrome("Google"),
	)
	m = key(m, "down") // Google

	got := ansi.Strip(m.hint())
	if !strings.Contains(got, "make Google and Google Docs a break") {
		t.Errorf("hint() = %q, want a warning about Google Docs", got)
	}
}

func TestAddStartsFromSelectedName(t *testing.T) {
	m := newTestModel(t, classify.Rules{AwayAfterMinutes: 5}, chrome("Lofi - YouTube"))

	m = key(m, "a")
	if got := m.input.Value(); got != "YouTube" {
		t.Fatalf("input = %q, want YouTube", got)
	}

	m = key(m, "enter")
	if got := m.rules.Break; !reflect.DeepEqual(got, []classify.Rule{"YouTube"}) {
		t.Errorf("rules = %q, want [YouTube]", got)
	}
	if m.apps[0].Kind != activity.Break {
		t.Errorf("YouTube counts as %s, want break", m.apps[0].Kind)
	}
}

func TestBreakAndUndo(t *testing.T) {
	m := newTestModel(t, classify.Rules{AwayAfterMinutes: 5}, chrome("Lofi - YouTube"))

	m = key(m, "b")
	if m.apps[0].Kind != activity.Break {
		t.Fatalf("after b YouTube counts as %s, want break", m.apps[0].Kind)
	}

	m = key(m, "u")
	if m.apps[0].Kind != activity.Work || len(m.rules.Break) != 0 {
		t.Errorf("after u: kind %s, rules %q, want work and no rules", m.apps[0].Kind, m.rules.Break)
	}

	saved, err := classify.Load(m.cfg.RulesPath)
	if err != nil {
		t.Fatal(err)
	}
	if len(saved.Break) != 0 {
		t.Errorf("saved rules = %q, want none", saved.Break)
	}
}

func TestViewFitsSmallWindow(t *testing.T) {
	m := newTestModel(t, classify.Rules{AwayAfterMinutes: 5, Break: []classify.Rule{"YouTube"}},
		chrome("Lofi - YouTube"),
		activity.Sample{Exe: "Code.exe", Title: "main.go - shiftly - Visual Studio Code"},
	)

	for _, size := range [][2]int{{80, 24}, {60, 20}, {80, 14}, {100, 30}, {200, 50}} {
		m.width, m.height = size[0], size[1]
		for _, p := range []period{today, week, month} {
			m.period = p
			view := m.View()
			lines := strings.Split(view, "\n")
			if len(lines) > m.height {
				t.Errorf("%dx%d period %d: %d lines", m.width, m.height, p, len(lines))
			}
			for i, l := range lines {
				if w := ansi.StringWidth(l); w > m.width {
					t.Errorf("%dx%d period %d line %d is %d wide: %q", m.width, m.height, p, i, w, ansi.Strip(l))
				}
			}
			// The totals must show at every size.
			if v := ansi.Strip(view); !totals.MatchString(v) {
				t.Errorf("%dx%d period %d: no totals in\n%s", m.width, m.height, p, v)
			}
		}
	}
}

// totals finds a totals line like "work 1h 5m   break 20m".
var totals = regexp.MustCompile(`work \d+[hm].*break \d+[hm]`)

func TestUndoSurvivesBrokenFile(t *testing.T) {
	m := newTestModel(t, classify.Rules{AwayAfterMinutes: 5}, chrome("Lofi - YouTube"))
	m = key(m, "b")

	if err := os.WriteFile(m.cfg.RulesPath, []byte("{broken"), 0o644); err != nil {
		t.Fatal(err)
	}
	m = key(m, "u")
	if m.undo == nil {
		t.Fatal("undo was used up although the file could not be read")
	}

	if err := classify.Save(m.cfg.RulesPath, classify.Rules{AwayAfterMinutes: 5, Break: []classify.Rule{"YouTube"}}); err != nil {
		t.Fatal(err)
	}
	m = key(m, "u")
	if len(m.rules.Break) != 0 {
		t.Errorf("rules = %q after undo, want none", m.rules.Break)
	}
}

func TestCtrlCQuitsWhileTyping(t *testing.T) {
	m := newTestModel(t, classify.Rules{AwayAfterMinutes: 5})
	m = key(m, "a")

	_, cmd := m.Update(tea.KeyMsg{Type: tea.KeyCtrlC})
	if cmd == nil {
		t.Fatal("ctrl+c while typing did nothing")
	}
	if _, ok := cmd().(tea.QuitMsg); !ok {
		t.Error("ctrl+c while typing did not quit")
	}
}

func TestHintSaysWhenRowStaysBreak(t *testing.T) {
	m := newTestModel(t, classify.Rules{AwayAfterMinutes: 5, Break: []classify.Rule{"YouTube", "Lofi"}},
		chrome("Lofi - YouTube"))

	got := ansi.Strip(m.hint())
	if !strings.Contains(got, `stays a break by title contains "Lofi"`) {
		t.Errorf("hint() = %q, want it to say Lofi keeps it a break", got)
	}
}

func TestChangeKeepsRulesFromOtherTerminal(t *testing.T) {
	m := newTestModel(t, classify.Rules{AwayAfterMinutes: 5}, chrome("Lofi - YouTube"))

	// Another terminal adds rules between two ticks.
	other := func(rules ...classify.Rule) {
		if err := classify.Save(m.cfg.RulesPath, classify.Rules{AwayAfterMinutes: 5, Break: rules}); err != nil {
			t.Fatal(err)
		}
	}

	other("Netflix")
	m = key(m, "b")
	other("Netflix", "YouTube", "Twitch")
	m = key(m, "u")

	saved, err := classify.Load(m.cfg.RulesPath)
	if err != nil {
		t.Fatal(err)
	}
	if want := []classify.Rule{"Netflix", "Twitch"}; !reflect.DeepEqual(saved.Break, want) {
		t.Errorf("saved rules = %q, want %q", saved.Break, want)
	}
}

func TestRulesCursorFollowsRule(t *testing.T) {
	m := newTestModel(t, classify.Rules{AwayAfterMinutes: 5, Break: []classify.Rule{"a", "b", "c"}})
	m = key(m, "r")
	m = key(m, "down") // b

	if err := classify.Save(m.cfg.RulesPath, classify.Rules{AwayAfterMinutes: 5, Break: []classify.Rule{"b", "c"}}); err != nil {
		t.Fatal(err)
	}
	m = tickOnce(m)

	if got := m.rules.Break[m.cursor]; got != "b" {
		t.Errorf("cursor on %q after another terminal removed a, want b", got)
	}
}

func TestCursorKeepsRowWithSameName(t *testing.T) {
	// The rule matches only some YouTube pages, so YouTube has a work row and a break row.
	m := newTestModel(t, classify.Rules{AwayAfterMinutes: 5, Break: []classify.Rule{"Lofi"}},
		chrome("Lofi - YouTube"),
		chrome("Go talk - YouTube"),
		chrome("Go talk - YouTube"),
	)
	m = key(m, "down")
	if a, _ := m.selectedApp(); a.Kind != activity.Break {
		t.Fatalf("selected %+v, want the break row", a)
	}

	m = tickOnce(m)
	if a, _ := m.selectedApp(); a.Kind != activity.Break {
		t.Errorf("after a tick selected %+v, want the break row", a)
	}
}

func TestViewTinyWindow(t *testing.T) {
	m := newTestModel(t, classify.Rules{AwayAfterMinutes: 5}, chrome("Lofi - YouTube"))

	for _, size := range [][2]int{{1, 40}, {3, 15}, {80, 5}, {80, 8}, {80, 9}, {80, 10}, {80, 12}, {80, 16}} {
		m.width, m.height = size[0], size[1]
		lines := strings.Split(m.View(), "\n")
		if m.height >= 9 && m.width >= 30 && len(lines) > m.height {
			t.Errorf("%dx%d: %d lines", m.width, m.height, len(lines))
		}
	}
}

func TestTypingAnExistingRule(t *testing.T) {
	m := newTestModel(t, classify.Rules{AwayAfterMinutes: 5, Break: []classify.Rule{"YouTube"}}, chrome("Lofi - YouTube"))
	m = key(m, "a")

	if got := ansi.Strip(m.typingHint()); !strings.Contains(got, "already a rule") {
		t.Errorf("typingHint() = %q, want it to say the rule is already there", got)
	}
}

func TestAddFromRulesListShowsNewRule(t *testing.T) {
	m := newTestModel(t, classify.Rules{AwayAfterMinutes: 5, Break: []classify.Rule{"a", "b", "c"}})
	m = key(m, "r")
	m = key(m, "a")
	for _, r := range "Netflix" {
		m = key(m, string(r))
	}
	m = key(m, "enter")

	if got := m.rules.Break[m.cursor]; got != "Netflix" {
		t.Errorf("cursor on %q after adding Netflix, want Netflix", got)
	}
}

func TestHintWhenRowOnlyPartlyStaysBreak(t *testing.T) {
	// Only one of the three YouTube pages matches Lofi, so w turns most of the row into work.
	m := newTestModel(t, classify.Rules{AwayAfterMinutes: 5, Break: []classify.Rule{"YouTube", "Lofi"}},
		chrome("Lofi - YouTube"),
		chrome("Go talk - YouTube"),
		chrome("Go talk - YouTube"),
	)

	got := ansi.Strip(m.hint())
	if strings.Contains(got, "stays a break") {
		t.Errorf("hint() = %q, but most of the row becomes work", got)
	}
}

func TestChangeClearsOldError(t *testing.T) {
	m := newTestModel(t, classify.Rules{AwayAfterMinutes: 5}, chrome("Lofi - YouTube"))
	m.failure = "old error"

	m = key(m, "b")
	if got := ansi.Strip(m.statusView()); !strings.Contains(got, "added rule") {
		t.Errorf("statusView() = %q, want the added rule", got)
	}
}

func TestHintNamesOnlyRowsThatBecomeWork(t *testing.T) {
	// Twitch matches Lofi too, but its own rule keeps it a break after Lofi is removed.
	m := newTestModel(t, classify.Rules{AwayAfterMinutes: 5, Break: []classify.Rule{"Lofi", "Twitch"}},
		chrome("Lofi Girl - Twitch"),
		chrome("Lofi Girl"),
		chrome("Lofi Girl"),
	)

	got := ansi.Strip(m.hint())
	if !strings.Contains(got, "w make Lofi Girl work again") {
		t.Errorf("hint() = %q, want only Lofi Girl to become work", got)
	}
}

func TestUndoPutsRuleBackInPlace(t *testing.T) {
	m := newTestModel(t, classify.Rules{AwayAfterMinutes: 5, Break: []classify.Rule{"a", "Lofi", "YouTube"}})
	m = key(m, "r")
	m = key(m, "down") // Lofi
	m = key(m, "w")
	m = key(m, "u")

	if want := []classify.Rule{"a", "Lofi", "YouTube"}; !reflect.DeepEqual(m.rules.Break, want) {
		t.Errorf("rules after undo = %q, want %q", m.rules.Break, want)
	}
}

func TestDeleteRow(t *testing.T) {
	m := newTestModel(t, classify.Rules{AwayAfterMinutes: 5},
		chrome("Page - Some Site"),
		chrome("Page - Some Site"),
		chrome("Go docs"),
	)
	if m.apps[0].Name != "Some Site" {
		t.Fatalf("first row = %q, want Some Site", m.apps[0].Name)
	}

	// Any key but y cancels.
	m = key(m, "x")
	m = key(m, "n")
	if len(m.apps) != 2 || len(m.rules.Hide) != 0 {
		t.Fatalf("after x n: %d rows, hide %q, want nothing deleted", len(m.apps), m.rules.Hide)
	}

	m = key(m, "x")
	if got := ansi.Strip(m.statusView()); !strings.Contains(got, "delete Some Site from all days") {
		t.Errorf("status = %q, want the question", got)
	}
	m = key(m, "y")

	if len(m.apps) != 1 || m.apps[0].Name != "Go docs" {
		t.Errorf("after x y: rows %+v, want only Go docs", m.apps)
	}
	saved, err := classify.Load(m.cfg.RulesPath)
	if err != nil {
		t.Fatal(err)
	}
	if !reflect.DeepEqual(saved.Hide, []classify.Rule{"Some Site"}) {
		t.Errorf("saved hide = %q, want [Some Site]", saved.Hide)
	}

	// The next time the site is open, nothing is saved.
	m.cfg.Sample = func() (activity.Sample, error) {
		s := chrome("Other page - Some Site")
		s.Time = time.Now()
		return s, nil
	}
	m = tickOnce(m)
	if !m.hidden || len(m.samples) != 1 {
		t.Errorf("after a hidden tick: hidden %v, %d samples, want true and 1", m.hidden, len(m.samples))
	}
	if strings.Contains(m.last.Title, "Some Site") {
		t.Errorf("last title %q is kept in memory", m.last.Title)
	}
}
