// Package tui is the full screen view of "shiftly run": reports on top,
// today's programs below, and keys to change the break rules.
package tui

import (
	"fmt"
	"slices"
	"strings"
	"time"

	"github.com/charmbracelet/bubbles/textinput"
	tea "github.com/charmbracelet/bubbletea"

	"github.com/haki/shiftly/internal/activity"
	"github.com/haki/shiftly/internal/classify"
	"github.com/haki/shiftly/internal/report"
	"github.com/haki/shiftly/internal/store"
)

// Config is what the screen needs to record and show the user's time.
type Config struct {
	Store     *store.Store
	Rules     classify.Rules
	RulesPath string
	// Step is the time between samples.
	Step time.Duration
	// Sample reads what the user is doing right now.
	Sample func() (activity.Sample, error)
}

// Run records a sample every step and shows the screen until the user quits.
func Run(c Config) error {
	_, err := tea.NewProgram(newModel(c), tea.WithAltScreen()).Run()
	return err
}

type period int

const (
	today period = iota
	week
	month
)

type list int

const (
	appsList list = iota
	rulesList
)

// tickMsg asks for a new sample.
type tickMsg time.Time

// clockMsg redraws the screen every second, so the countdown to the next sample moves.
type clockMsg time.Time

type model struct {
	cfg   Config
	rules classify.Rules
	days  *dayCache

	period period
	list   list
	cursor int

	typing bool
	input  textinput.Model

	// undo is the last rule change, to take it back.
	undo *change

	// asked is the row x wants to delete, waiting for y.
	asked *hideAsk

	// hidden means the last sample matched a hide rule and was not saved.
	hidden bool

	last       activity.Sample
	nextSample time.Time
	now        time.Time
	status     string
	failure    string

	// Filled by refresh.
	samples   []activity.Sample
	blocks    []report.Block
	apps      []report.AppTotal
	ruleTime  map[classify.Rule]time.Duration
	weekDays  []dayStat
	monthDays []dayStat

	// Filled by prepare: what a new rule would catch, for the hints.
	also, typed       []string
	alsoFor, typedFor string
	// still is the rule that keeps the selected break row a break after w.
	still    classify.Rule
	stillFor string
	// freed are the other rows that become work after w.
	freed []string

	width, height int
}

func newModel(c Config) model {
	in := textinput.New()
	in.Prompt = "break rule: "
	in.Placeholder = "program.exe or text in the window title"

	m := model{
		cfg:   c,
		rules: c.Rules,
		days:  newDayCache(c.Store),
		input: in,
	}
	m.refresh()
	m.prepare()

	return m
}

func tick(d time.Duration) tea.Cmd {
	return tea.Tick(d, func(t time.Time) tea.Msg { return tickMsg(t) })
}

func clock() tea.Cmd {
	return tea.Tick(time.Second, func(t time.Time) tea.Msg { return clockMsg(t) })
}

func (m model) Init() tea.Cmd {
	// Take the first sample right away instead of after one step.
	first := func() tea.Msg { return tickMsg(time.Now()) }
	return tea.Batch(first, clock())
}

func (m model) Update(msg tea.Msg) (tea.Model, tea.Cmd) {
	switch msg := msg.(type) {
	case tea.WindowSizeMsg:
		m.width, m.height = msg.Width, msg.Height
		return m, nil

	case clockMsg:
		m.now = time.Time(msg)
		return m, clock()

	case tickMsg:
		sel := m.selection()
		m.failure = ""
		m.record()
		m.reloadRules()
		m.refresh()
		m.restore(sel)
		m.prepare()
		m.nextSample = time.Now().Add(m.cfg.Step)
		return m, tick(m.cfg.Step)

	case tea.KeyMsg:
		var cmd tea.Cmd
		if m.typing {
			m, cmd = m.updateInput(msg)
		} else {
			m, cmd = m.updateKey(msg)
		}
		m.prepare()
		return m, cmd
	}

	// Let the text box get its other messages, like the cursor blink.
	if m.typing {
		var cmd tea.Cmd
		m.input, cmd = m.input.Update(msg)
		return m, cmd
	}

	return m, nil
}

func (m model) updateKey(msg tea.KeyMsg) (model, tea.Cmd) {
	// A message is about the last key only. Without it the hint for the selected row shows again.
	m.status = ""

	// Deleting can't be undone, so only y goes on and any other key cancels.
	if m.asked != nil {
		ask := *m.asked
		m.asked = nil
		switch msg.String() {
		case "y":
			m.hide(ask)
		case "ctrl+c":
			return m, tea.Quit
		default:
			m.status = "nothing deleted"
		}
		return m, nil
	}

	switch msg.String() {
	case "q", "ctrl+c":
		return m, tea.Quit

	case "tab":
		m.period = (m.period + 1) % 3
	case "shift+tab":
		m.period = (m.period + 2) % 3
	case "1":
		m.period = today
	case "2":
		m.period = week
	case "3":
		m.period = month

	case "r":
		if m.list == appsList {
			m.list = rulesList
		} else {
			m.list = appsList
		}
		m.cursor = 0

	case "up", "k":
		m.cursor--
	case "down", "j":
		m.cursor++
	case "home", "g":
		m.cursor = 0
	case "end", "G":
		m.cursor = m.listLen() - 1

	case "b":
		if m.list == rulesList {
			m.status = "b works on the programs list · r to go back"
		} else if len(m.apps) == 0 {
			m.status = "nothing to change yet"
		}
		if a, ok := m.selectedApp(); ok {
			if a.Kind == activity.Break {
				m.status = fmt.Sprintf("%s is already a break: %s", a.Name, ruleText(a.Rule))
			} else if a.IsSite() && a.BreakRule().IsProgram() {
				// A page named like "setup.exe" would become a rule for a program instead.
				m.status = fmt.Sprintf("%s looks like a program name · a to type a rule", a.Name)
			} else {
				m.addBreak(a.BreakRule())
			}
		}

	case "w", "delete":
		m.removeSelected()

	case "u":
		m.undoChange()

	case "x":
		m.askHide()

	case "a":
		// Start from the selected name, so a rule that catches too much is easy to narrow.
		m.typing = true
		m.input.Reset()
		if a, ok := m.selectedApp(); ok {
			m.input.SetValue(string(a.BreakRule()))
		}
		m.clampCursor()
		return m, m.input.Focus()
	}

	m.clampCursor()
	return m, nil
}

func (m model) updateInput(msg tea.KeyMsg) (model, tea.Cmd) {
	switch msg.String() {
	case "ctrl+c":
		return m, tea.Quit

	case "esc":
		m.typing = false
		m.input.Blur()
		return m, nil

	case "enter":
		m.typing = false
		m.input.Blur()
		if rule := strings.TrimSpace(m.input.Value()); rule != "" {
			m.addBreak(classify.Rule(rule))
		}
		return m, nil
	}

	var cmd tea.Cmd
	m.input, cmd = m.input.Update(msg)
	return m, cmd
}

func (m *model) record() {
	s, err := m.cfg.Sample()
	if err != nil {
		m.failure = err.Error()
		return
	}

	// A hidden window is not saved at all, and its title is not even kept in memory.
	m.hidden = m.rules.Hidden(s)
	if m.hidden {
		m.last = activity.Sample{Time: s.Time, Exe: s.Exe, Idle: s.Idle}
		return
	}

	if err := m.cfg.Store.Append(s); err != nil {
		m.failure = err.Error()
	}

	m.last = s
}

// hideAsk is a row the user wants deleted and not recorded again.
type hideAsk struct {
	name string
	rule classify.Rule
	// also are other rows today that the rule deletes too.
	also []string
}

// askHide asks before deleting the selected row, since it can't be undone.
func (m *model) askHide() {
	if m.list == rulesList {
		m.status = "x works on the programs list · r to go back"
		return
	}

	a, ok := m.selectedApp()
	if !ok {
		m.status = "nothing to delete yet"
		return
	}

	rule := a.BreakRule()
	if a.IsSite() && rule.IsProgram() {
		// A page named like "setup.exe" would hide the program instead.
		m.status = fmt.Sprintf("%s looks like a program name, can't delete it by name", a.Name)
		return
	}

	m.asked = &hideAsk{
		name: a.Name,
		rule: rule,
		also: slices.DeleteFunc(m.matching(rule), func(n string) bool { return n == a.Name }),
	}
}

// hide saves a hide rule, so the row is not recorded again, and then deletes its
// samples from every day. The rule is saved first: if deleting fails, at least
// nothing new is recorded.
func (m *model) hide(ask hideAsk) {
	r, err := classify.Load(m.cfg.RulesPath)
	if err != nil {
		m.failure = rulesError(err).Error()
		return
	}

	if r.AddHide(ask.rule) {
		if err := classify.Save(m.cfg.RulesPath, r); err != nil {
			m.failure = fmt.Sprintf("saving rules: %v", err)
			return
		}
	}

	n, err := m.cfg.Store.Delete(ask.rule.Matches)
	if err != nil {
		m.failure = fmt.Sprintf("deleting records: %v", err)
	}
	// Past days changed on disk, so read them again.
	m.days.reset()

	sel := m.selection()
	m.rules = r
	m.refresh()
	m.restore(sel)

	if err == nil {
		m.status = fmt.Sprintf("deleted %d records of %s · it won't be recorded again", n, shortName(ask.name))
	}
}

// matching returns the names in today's list that rule matches, longest used first.
func (m model) matching(rule classify.Rule) []string {
	found := map[string]bool{}
	for _, s := range m.samples {
		if rule.Matches(s) {
			found[report.Name(s)] = true
		}
	}

	var names []string
	for _, a := range m.apps {
		if found[a.Name] {
			names = append(names, a.Name)
			delete(found, a.Name)
		}
	}
	return names
}

// reloadRules reads the rules file, so changes from another window show up too.
func (m *model) reloadRules() {
	r, err := classify.Load(m.cfg.RulesPath)
	if err != nil {
		// Keep the old rules: the file may be half written right now.
		m.failure = rulesError(err).Error()
		return
	}

	m.rules = r
}

// refresh rebuilds the reports from the saved samples.
func (m *model) refresh() {
	now := time.Now()
	step := m.cfg.Step

	samples, err := m.days.readToday(now)
	if err != nil {
		m.failure = err.Error()
	}
	m.samples = samples
	m.blocks = report.Blocks(samples, m.rules, step)

	// Short visits stay in the list: a few minutes on many sites is still time in the browser.
	m.apps = report.Apps(samples, m.rules, step)
	m.alsoFor, m.typedFor, m.stillFor = "", "", ""

	m.ruleTime = map[classify.Rule]time.Duration{}
	for _, a := range m.apps {
		if a.Rule != "" {
			m.ruleTime[a.Rule] += a.Time
		}
	}

	m.weekDays, err = m.days.stats(report.WeekStart(now), 7, now, m.rules, step)
	if err != nil {
		m.failure = err.Error()
	}

	first := time.Date(now.Year(), now.Month(), 1, 0, 0, 0, 0, now.Location())
	m.monthDays, err = m.days.stats(first, daysIn(first), now, m.rules, step)
	if err != nil {
		m.failure = err.Error()
	}

	// The week can start in the month before.
	oldest := first
	if ws := report.WeekStart(now); ws.Before(first) {
		oldest = ws
	}
	m.days.forget(oldest)

	m.clampCursor()
}

// selection is the row under the cursor, so it can be found again after the list changes.
type selection struct {
	app  report.AppTotal
	rule classify.Rule
	ok   bool
}

func (m model) selection() selection {
	if m.list == rulesList {
		if m.cursor < 0 || m.cursor >= len(m.rules.Break) {
			return selection{}
		}
		return selection{rule: m.rules.Break[m.cursor], ok: true}
	}

	a, ok := m.selectedApp()
	return selection{app: a, ok: ok}
}

// restore puts the cursor back on the selected row. The lists reorder as time goes on and
// as rules change, and a key must never hit a line the user did not pick.
func (m *model) restore(sel selection) {
	i := -1
	switch {
	case !sel.ok:
	case m.list == rulesList:
		i = slices.IndexFunc(m.rules.Break, func(r classify.Rule) bool {
			return strings.EqualFold(string(r), string(sel.rule))
		})
	default:
		same := func(a report.AppTotal) bool { return a.Name == sel.app.Name && a.Exe == sel.app.Exe }
		i = slices.IndexFunc(m.apps, func(a report.AppTotal) bool {
			return same(a) && a.Kind == sel.app.Kind && a.Rule == sel.app.Rule
		})
		// The row itself changed, like work that just became a break.
		if i < 0 {
			i = slices.IndexFunc(m.apps, same)
		}
	}

	if i >= 0 {
		m.cursor = i
	}
	m.clampCursor()
}

// prepare works out what a new rule would catch, for the hints. It goes through all of
// today's samples, so it runs once after something changed, not on every redraw.
func (m *model) prepare() {
	a, ok := m.selectedApp()
	switch {
	case !ok || a.Kind != activity.Break:
		m.still, m.freed, m.stillFor = "", nil, ""
	case m.stillFor != a.Name+"\x00"+a.Exe+"\x00"+string(a.Rule):
		m.stillFor = a.Name + "\x00" + a.Exe + "\x00" + string(a.Rule)
		m.still, m.freed = m.removeEffect(a)
	}

	switch {
	case !ok || a.Kind != activity.Work:
		m.also, m.alsoFor = nil, ""
	case m.alsoFor != a.Name+"\x00"+a.Exe:
		m.alsoFor = a.Name + "\x00" + a.Exe
		m.also = slices.DeleteFunc(m.catches(a.BreakRule()), func(n string) bool { return n == a.Name })
	}

	if !m.typing {
		return
	}
	if v := strings.TrimSpace(m.input.Value()); v != m.typedFor || m.typed == nil {
		m.typedFor = v
		m.typed = m.catches(classify.Rule(v))
	}
}

// removeEffect works out what removing a's rule would do. still is the rule that keeps a
// a break, if one matches every sample of a. freed are the other rows that become work.
func (m model) removeEffect(a report.AppTotal) (still classify.Rule, freed []string) {
	rest := m.rules
	rest.Break = slices.DeleteFunc(slices.Clone(m.rules.Break), func(r classify.Rule) bool { return r == a.Rule })

	stillAll := true
	others := map[string]bool{}

	for _, s := range m.samples {
		if m.rules.Kind(s) != activity.Break {
			continue
		}
		if r, _ := m.rules.BreakRule(s); r != a.Rule {
			continue
		}

		name := report.Name(s)
		other, ok := rest.BreakRule(s)
		switch {
		case s.Exe == a.Exe && name == a.Name && !ok:
			stillAll = false
		case s.Exe == a.Exe && name == a.Name && still == "":
			still = other
		case name != a.Name && !ok:
			others[name] = true
		}
	}

	if !stillAll {
		still = ""
	}

	// Longest used first, like the list.
	for _, o := range m.apps {
		if others[o.Name] {
			freed = append(freed, o.Name)
			delete(others, o.Name)
		}
	}
	return still, freed
}

// change is one rule added or removed.
type change struct {
	rule  classify.Rule
	added bool
	// at is where the rule is in the list, or -1 for the end. The first rule that matches
	// a window decides its row, so undo puts a removed rule back in the same place.
	at int
}

// apply reads the rules file, makes one change and saves it. Reading first keeps a change
// made in another terminal since the last tick. It reports false if there was nothing to change.
func (m *model) apply(c *change) (bool, error) {
	r, err := classify.Load(m.cfg.RulesPath)
	if err != nil {
		return false, rulesError(err)
	}
	// An old error would hide the result of this change until the next tick.
	m.failure = ""

	var changed bool
	if c.added {
		changed = r.AddBreak(c.rule)
		if n := len(r.Break); changed && c.at >= 0 && c.at < n-1 {
			// AddBreak put it at the end. Move it to its place.
			r.Break = slices.Insert(r.Break[:n-1], c.at, c.rule)
		}
	} else {
		c.at = slices.IndexFunc(r.Break, func(b classify.Rule) bool { return strings.EqualFold(string(b), string(c.rule)) })
		changed = r.RemoveBreak(c.rule)
	}

	if changed {
		if err := classify.Save(m.cfg.RulesPath, r); err != nil {
			return false, fmt.Errorf("saving rules: %w", err)
		}
	}

	sel := m.selection()
	m.rules = r
	m.refresh()
	m.restore(sel)
	return changed, nil
}

// rulesError says what to do about a rules file that can't be read.
func rulesError(err error) error {
	return fmt.Errorf("rules.json can't be read, fix or delete it: %w", err)
}

func (m *model) addBreak(rule classify.Rule) {
	changed, err := m.apply(&change{rule: rule, added: true, at: -1})
	switch {
	case err != nil:
		m.failure = err.Error()
	case !changed:
		m.status = fmt.Sprintf("this rule is already there: %s", ruleText(rule))
	default:
		m.undo = &change{rule: rule, added: true, at: -1}
		m.status = fmt.Sprintf("added rule: %s · u to undo", ruleText(rule))
		// Show the new rule, which is added at the end.
		if m.list == rulesList {
			m.cursor = len(m.rules.Break) - 1
		}
	}
}

func (m *model) undoChange() {
	if m.undo == nil {
		m.status = "nothing to undo"
		return
	}

	c := *m.undo
	changed, err := m.apply(&change{rule: c.rule, added: !c.added, at: c.at})
	if err != nil {
		// Keep the undo, so it can be tried again once the file is fixed.
		m.failure = err.Error()
		return
	}
	m.undo = nil

	if !changed {
		m.status = "nothing to undo, the rule was already changed somewhere else"
		return
	}

	if c.added {
		m.status = fmt.Sprintf("undone, removed rule: %s", ruleText(c.rule))
	} else {
		m.status = fmt.Sprintf("undone, added back rule: %s", ruleText(c.rule))
	}
}

// ruleText tells in plain words what a rule matches. Every place that shows a rule uses it.
func ruleText(r classify.Rule) string {
	if r.IsProgram() {
		return "program " + string(r)
	}
	return fmt.Sprintf("title contains %q", string(r))
}

// catches returns the names in today's work that rule would turn into a break,
// longest used first.
func (m model) catches(rule classify.Rule) []string {
	caught := map[string]bool{}
	for _, s := range m.samples {
		if rule.Matches(s) && m.rules.Kind(s) == activity.Work {
			caught[report.Name(s)] = true
		}
	}

	var names []string
	for _, a := range m.apps {
		if caught[a.Name] {
			names = append(names, a.Name)
			delete(caught, a.Name)
		}
	}
	return names
}

func (m *model) removeSelected() {
	var rule classify.Rule

	switch m.list {
	case appsList:
		a, ok := m.selectedApp()
		if !ok {
			m.status = "nothing to change yet"
			return
		}
		if a.Kind != activity.Break {
			m.status = fmt.Sprintf("%s already counts as work", a.Name)
			return
		}
		rule = a.Rule

	case rulesList:
		if m.cursor < 0 || m.cursor >= len(m.rules.Break) {
			return
		}
		rule = m.rules.Break[m.cursor]
	}

	c := change{rule: rule}
	changed, err := m.apply(&c)
	switch {
	case err != nil:
		m.failure = err.Error()
	case !changed:
		m.status = fmt.Sprintf("this rule was already removed: %s", ruleText(rule))
	default:
		m.undo = &c
		m.status = fmt.Sprintf("removed rule: %s · u to undo", ruleText(rule))
	}
}

func (m model) selectedApp() (report.AppTotal, bool) {
	if m.list != appsList || m.cursor < 0 || m.cursor >= len(m.apps) {
		return report.AppTotal{}, false
	}
	return m.apps[m.cursor], true
}

func (m model) listLen() int {
	if m.list == rulesList {
		return len(m.rules.Break)
	}
	return len(m.apps)
}

func (m *model) clampCursor() {
	m.cursor = min(m.cursor, m.listLen()-1)
	m.cursor = max(m.cursor, 0)
}
