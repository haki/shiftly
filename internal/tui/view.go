package tui

import (
	"fmt"
	"slices"
	"strings"
	"time"

	"github.com/charmbracelet/lipgloss"
	"github.com/charmbracelet/x/ansi"

	"github.com/haki/shiftly/internal/activity"
	"github.com/haki/shiftly/internal/classify"
	"github.com/haki/shiftly/internal/report"
)

// reportLines is the height of the report panel's content. The month view needs all of it.
const reportLines = 9

var (
	dimStyle       = lipgloss.NewStyle().Foreground(lipgloss.Color("8"))
	accentStyle    = lipgloss.NewStyle().Foreground(lipgloss.Color("6")).Bold(true)
	errorStyle     = lipgloss.NewStyle().Foreground(lipgloss.Color("1"))
	boldStyle      = lipgloss.NewStyle().Bold(true)
	tabStyle       = lipgloss.NewStyle().Padding(0, 1).Foreground(lipgloss.Color("8"))
	activeTabStyle = lipgloss.NewStyle().Padding(0, 1).Bold(true).Reverse(true)
	panelStyle     = lipgloss.NewStyle().
			Border(lipgloss.RoundedBorder()).
			BorderForeground(lipgloss.Color("8")).
			Padding(0, 1)
)

func kindStyle(k activity.Kind) lipgloss.Style {
	switch k {
	case activity.Work:
		return lipgloss.NewStyle().Foreground(lipgloss.Color("2"))
	case activity.Break:
		return lipgloss.NewStyle().Foreground(lipgloss.Color("3"))
	}
	return dimStyle
}

func (m model) View() string {
	// The first WindowSizeMsg has not come yet.
	if m.width == 0 {
		return ""
	}
	if m.width < 30 || m.height < 9 {
		return "shiftly is still recording.\nMake the window bigger to see it."
	}

	inner := m.width - 4 // border and padding
	reportH, rows := m.layout()

	// Every line is cut to the panel width: a wrapped line would push the screen out of the window.
	bottom := ansi.Truncate(m.listTabs(), inner, "…") + "\n" + ansi.Truncate(m.columns(inner), inner, "…") + "\n" +
		fit(m.listView(inner, rows), rows, inner)

	// Short, so "q quit" fits on a narrow window. The tabs show their own keys.
	help := " ↑↓ move · a add rule · x delete · u undo · q quit"
	switch {
	case m.typing:
		help = " enter add the rule · esc cancel"
	case m.asked != nil:
		help = " y delete · any other key cancels"
	}

	parts := []string{m.headerView()}
	if reportH > 0 {
		top := ansi.Truncate(m.periodTabs(), inner, "…") + "\n" + fit(m.periodView(inner, reportH), reportH, inner)
		parts = append(parts, panelStyle.Width(m.width-2).Render(top))
	} else {
		// No room for the report, but today's totals still matter most.
		t := report.Totals(m.blocks)
		parts = append(parts, ansi.Truncate(" today  "+totalsLine(t[activity.Work], t[activity.Break], t[activity.Away]), m.width, "…"))
	}
	parts = append(parts,
		panelStyle.Width(m.width-2).Render(bottom),
		m.statusView(),
		ansi.Truncate(dimStyle.Render(help), m.width, "…"),
	)

	return strings.Join(parts, "\n")
}

// layout splits the window height between the report and the list. On a short window the
// report shrinks first and then goes away, so the header and the list always stay visible.
func (m model) layout() (reportH, rows int) {
	// Header, status and help lines, and the list panel's border, tabs and column names.
	const fixed = 3 + 4
	// The report panel's border and tabs.
	const reportFrame = 3
	const minRows = 3

	free := m.height - fixed
	reportH = min(reportLines, free-reportFrame-minRows)
	if reportH < 2 {
		// One line for today's totals instead.
		return 0, max(free-1, 1)
	}
	return reportH, free - reportFrame - reportH
}

// hint says what the keys do for the selected row, so nothing happens by surprise.
func (m model) hint() string {
	key := func(k string) string { return accentStyle.Render(k) }

	if m.list == rulesList {
		if m.cursor >= len(m.rules.Break) {
			return key("a") + " add a rule"
		}
		r := m.rules.Break[m.cursor]
		return fmt.Sprintf("%s remove rule: %s", key("w"), ruleText(r))
	}

	a, ok := m.selectedApp()
	if !ok {
		return ""
	}

	name := shortName(a.Name)

	// A rule can reach further than this row. Name the other rows before the key is pressed.
	if a.Kind == activity.Break {
		if m.still != "" {
			// The other rule comes first: it is shown nowhere else, so it must not be cut off.
			return fmt.Sprintf("%s: %s stays a break by %s · removes rule: %s",
				key("w"), name, ruleText(m.still), ruleText(a.Rule))
		}
		if len(m.freed) > 0 {
			return fmt.Sprintf("%s make %s and %s work again · removes rule: %s",
				key("w"), name, kindStyle(activity.Work).Render(nameList(m.freed)), ruleText(a.Rule))
		}
		return fmt.Sprintf("%s make %s work again · removes rule: %s", key("w"), name, ruleText(a.Rule))
	}

	r := a.BreakRule()
	if !a.IsSite() && activity.IsBrowser(a.Exe) {
		// No page title to narrow by: the only rule is the whole browser.
		return fmt.Sprintf("%s make all of %s a break, every page in it", key("b"), a.Exe)
	}
	if len(m.also) > 0 {
		return fmt.Sprintf("%s make %s and %s a break · %s to narrow",
			key("b"), name, kindStyle(activity.Break).Render(nameList(m.also)), key("a"))
	}
	return fmt.Sprintf("%s make %s a break · new rule: %s", key("b"), name, ruleText(r))
}

// askText asks before x deletes a row. It names everything the rule reaches, since
// deleting can't be undone.
func (m model) askText() string {
	a := m.asked
	what := shortName(a.name)
	if a.rule.IsProgram() {
		what = "all of " + string(a.rule)
		if activity.IsBrowser(string(a.rule)) {
			what += ", every page in it"
		}
	} else if len(a.also) > 0 {
		what += " and " + nameList(a.also)
	}

	return errorStyle.Render(fmt.Sprintf("delete %s from all days and never record it?", what)) +
		" " + accentStyle.Render("y") + dimStyle.Render(" yes · "+ruleText(a.rule))
}

// shortName cuts a long page title, so the rest of the line still fits.
func shortName(name string) string {
	return ansi.Truncate(name, nameWidth, "…")
}

// nameList joins names for one line: "A", "A, B", "A, B and 3 more".
func nameList(names []string) string {
	short := make([]string, len(names))
	for i, n := range names {
		short[i] = shortName(n)
	}
	if len(short) <= 2 {
		return strings.Join(short, ", ")
	}
	return fmt.Sprintf("%s and %d more", short[0], len(short)-1)
}

// typingHint shows what the typed rule would catch today, while it is being typed.
func (m model) typingHint() string {
	v := strings.TrimSpace(m.input.Value())
	if v == "" {
		return ""
	}
	if slices.ContainsFunc(m.rules.Break, func(r classify.Rule) bool { return strings.EqualFold(string(r), v) }) {
		return dimStyle.Render("· already a rule")
	}

	names := m.typed
	if len(names) == 0 {
		// Either nothing matches, or only rows that are already a break.
		return dimStyle.Render("· changes no row today")
	}
	return dimStyle.Render("· makes ") + kindStyle(activity.Break).Render(nameList(names)) + dimStyle.Render(" a break")
}

func (m model) headerView() string {
	parts := []string{accentStyle.Render("shiftly")}

	// A moving countdown shows that recording is alive. It comes first, so it is never cut off.
	if !m.nextSample.IsZero() && !m.now.IsZero() {
		left := max(m.nextSample.Sub(m.now).Round(time.Second), 0)
		parts = append(parts, kindStyle(activity.Work).Render("● recording")+dimStyle.Render(fmt.Sprintf(" next check %2ds", int(left.Seconds()))))
	}

	if m.last.Time.IsZero() {
		parts = append(parts, dimStyle.Render("starting…"))
	} else {
		k := m.rules.Kind(m.last)
		parts = append(parts, dimStyle.Render("now"))

		if m.hidden {
			parts = append(parts, dimStyle.Render("hidden, not recorded"))
		} else if k == activity.Away {
			parts = append(parts, kindStyle(k).Render("away"))
		} else {
			name := ansi.Truncate(report.Name(m.last), 30, "…")
			if name != m.last.Exe {
				name += dimStyle.Render(" (" + m.last.Exe + ")")
			}
			parts = append(parts, kindStyle(k).Render(string(k)), name)
		}
	}

	return ansi.Truncate(" "+strings.Join(parts, "  "), m.width, "…")
}

// shortDuration is FormatDuration, but shows seconds for short visits instead of "0m".
func shortDuration(d time.Duration) string {
	if d < time.Minute {
		return fmt.Sprintf("%ds", int(d.Seconds()))
	}
	return report.FormatDuration(d)
}

func (m model) statusView() string {
	switch {
	case m.typing:
		return ansi.Truncate(" "+m.input.View()+"  "+m.typingHint(), m.width, "…")
	case m.asked != nil:
		return ansi.Truncate(" "+m.askText(), m.width, "…")
	case m.failure != "":
		return ansi.Truncate(errorStyle.Render(" "+m.failure), m.width, "…")
	case m.status != "":
		return ansi.Truncate(" "+m.status, m.width, "…")
	}
	return ansi.Truncate(" "+m.hint(), m.width, "…")
}

func tabs(names []string, active int) string {
	out := make([]string, len(names))
	for i, n := range names {
		if i == active {
			out[i] = activeTabStyle.Render(n)
		} else {
			out[i] = tabStyle.Render(n)
		}
	}
	return strings.Join(out, " ")
}

func (m model) periodTabs() string {
	now := time.Now()

	var label string
	switch m.period {
	case today:
		label = now.Format("Monday 2 January")
	case week:
		start := report.WeekStart(now)
		label = start.Format("2 Jan") + " - " + start.AddDate(0, 0, 6).Format("2 Jan")
	case month:
		label = now.Format("January 2006")
	}

	return tabs([]string{"1 Today", "2 Week", "3 Month"}, int(m.period)) + "   " + dimStyle.Render(label)
}

// periodView draws the report in height lines. The totals come first, so they show
// on a short window too.
func (m model) periodView(width, height int) string {
	switch m.period {
	case week:
		return weekView(m.weekDays, width, height)
	case month:
		return monthView(m.monthDays, height)
	}
	return todayView(m.blocks, width, height)
}

func workBreakLine(work, brk time.Duration) string {
	return fmt.Sprintf("%s %s   %s %s",
		kindStyle(activity.Work).Render("work"), report.FormatDuration(work),
		kindStyle(activity.Break).Render("break"), report.FormatDuration(brk),
	)
}

func totalsLine(work, brk, away time.Duration) string {
	return workBreakLine(work, brk) + fmt.Sprintf("   %s %s", dimStyle.Render("away"), report.FormatDuration(away))
}

func todayView(blocks []report.Block, width, height int) string {
	if len(blocks) == 0 {
		return dimStyle.Render("nothing recorded yet · leave this window open")
	}

	t := report.Totals(blocks)
	bar, axis := timeline(blocks, width)

	lines := []string{totalsLine(t[activity.Work], t[activity.Break], t[activity.Away]), "", bar, axis, ""}

	// The latest blocks that fit, oldest first.
	var recent []string
	for i := len(blocks) - 1; i >= 0 && len(recent) < height-len(lines); i-- {
		b := blocks[i]
		if b.Duration() < time.Minute {
			continue
		}
		line := fmt.Sprintf("%s - %s  %s %7s", b.Start.Format("15:04"), b.End.Format("15:04"),
			kindStyle(b.Kind).Render(fmt.Sprintf("%-5s", b.Kind)), report.FormatDuration(b.Duration()))
		recent = append([]string{line}, recent...)
	}

	return strings.Join(append(lines, recent...), "\n")
}

// timeline draws the day as one colored bar, from the first full hour to the last.
// A gap, like when the PC was off, is drawn as a thin line.
func timeline(blocks []report.Block, width int) (bar, axis string) {
	first, last := blocks[0].Start, blocks[len(blocks)-1].End
	loc := first.Location()

	start := time.Date(first.Year(), first.Month(), first.Day(), first.Hour(), 0, 0, 0, loc)
	end := time.Date(last.Year(), last.Month(), last.Day(), last.Hour(), 0, 0, 0, loc)
	if end.Before(last) {
		end = end.Add(time.Hour)
	}
	span := end.Sub(start)

	// later marks the rest of the hour after the last sample. It is left blank, so it does
	// not look like a gap when the PC was off.
	const later activity.Kind = "later"

	// Pick the kind in the middle of each cell, then draw runs of the same kind at once.
	var b strings.Builder
	runKind, runLen, j := activity.Kind("-"), 0, 0

	flush := func() {
		if runLen == 0 {
			return
		}
		switch runKind {
		case "":
			b.WriteString(dimStyle.Render(strings.Repeat("─", runLen)))
		case later:
			b.WriteString(strings.Repeat(" ", runLen))
		case activity.Away:
			b.WriteString(dimStyle.Render(strings.Repeat("░", runLen)))
		default:
			b.WriteString(kindStyle(runKind).Render(strings.Repeat("█", runLen)))
		}
	}

	for i := range width {
		at := start.Add(span*time.Duration(i)/time.Duration(width) + span/time.Duration(2*width))

		for j < len(blocks) && !blocks[j].End.After(at) {
			j++
		}

		var kind activity.Kind
		switch {
		case at.After(last):
			kind = later
		case j < len(blocks) && !blocks[j].Start.After(at):
			kind = blocks[j].Kind
		}

		if kind != runKind {
			flush()
			runKind, runLen = kind, 0
		}
		runLen++
	}
	flush()

	// Hour labels under the bar, skipped where they would touch the previous one.
	labels := []rune(strings.Repeat(" ", width))
	next := 0
	for h := start; !h.After(end); h = h.Add(time.Hour) {
		pos := int(h.Sub(start) * time.Duration(width) / span)
		if pos < next || pos+2 > width {
			continue
		}
		copy(labels[pos:], []rune(h.Format("15")))
		next = pos + 4
	}

	return b.String(), dimStyle.Render(string(labels))
}

func weekView(days []dayStat, width, height int) string {
	longest := 8 * time.Hour
	var work, brk time.Duration
	for _, d := range days {
		longest = max(longest, d.work+d.brk)
		work += d.work
		brk += d.brk
	}

	barWidth := max(width-14, 0)
	now := time.Now()

	var lines []string
	todayAt := len(days) - 1
	for i, d := range days {
		if sameDay(d.day, now) {
			todayAt = i
		}
		name := d.day.Format("Mon")
		if sameDay(d.day, now) {
			name = accentStyle.Render(name)
		}

		if d.future {
			// Pad before coloring: the color codes would count as width.
			lines = append(lines, dimStyle.Render(fmt.Sprintf("%s %8s", name, "-")))
			continue
		}

		w := int(d.work * time.Duration(barWidth) / longest)
		br := int(d.brk * time.Duration(barWidth) / longest)

		lines = append(lines, fmt.Sprintf("%s %8s  %s%s", name, report.FormatDuration(d.work),
			kindStyle(activity.Work).Render(strings.Repeat("█", w)),
			kindStyle(activity.Break).Render(strings.Repeat("█", br)),
		))
	}

	// On a short window, drop the days after today first, then the first days of the week.
	for len(lines) > height-2 && len(lines) > todayAt+1 {
		lines = lines[:len(lines)-1]
	}
	if extra := len(lines) - (height - 2); extra > 0 {
		lines = lines[min(extra, todayAt):]
	}

	return strings.Join(append([]string{workBreakLine(work, brk), ""}, lines...), "\n")
}

func monthView(days []dayStat, height int) string {
	if len(days) == 0 {
		return ""
	}

	const cell = "%-7s "

	var header strings.Builder
	for _, n := range []string{"Mon", "Tue", "Wed", "Thu", "Fri", "Sat", "Sun"} {
		header.WriteString(fmt.Sprintf(cell, n))
	}
	header2 := dimStyle.Render(strings.TrimRight(header.String(), " "))
	var lines []string

	now := time.Now()
	var work, brk time.Duration
	todayRow := 0

	// Weekday counts from Sunday (0), so shift it to make Monday 0.
	col := (int(days[0].day.Weekday()) + 6) % 7
	row := strings.Repeat(strings.Repeat(" ", 8), col)

	for _, d := range days {
		work += d.work
		brk += d.brk

		num := dimStyle.Render(fmt.Sprintf("%2d", d.day.Day()))
		if sameDay(d.day, now) {
			num = accentStyle.Render(fmt.Sprintf("%2d", d.day.Day()))
		}

		var val string
		switch {
		case d.future:
			val = "    "
		case d.work == 0:
			val = dimStyle.Render(fmt.Sprintf("%-4s", "-"))
		default:
			val = kindStyle(activity.Work).Render(fmt.Sprintf("%-4s", short(d.work)))
		}

		row += num + " " + val + " "
		col++

		if sameDay(d.day, now) {
			todayRow = len(lines)
		}

		if col == 7 {
			lines = append(lines, strings.TrimRight(row, " "))
			row, col = "", 0
		}
	}
	if row != "" {
		lines = append(lines, strings.TrimRight(row, " "))
	}

	// On a short window, drop the weeks after today first, then the first weeks.
	for len(lines) > height-3 && len(lines) > todayRow+1 {
		lines = lines[:len(lines)-1]
	}
	if extra := len(lines) - (height - 3); extra > 0 {
		lines = lines[min(extra, todayRow):]
	}

	return strings.Join(append([]string{workBreakLine(work, brk), "", header2}, lines...), "\n")
}

// short prints d as hours and minutes, like 8h05, to fit in a calendar cell.
func short(d time.Duration) string {
	d = d.Round(time.Minute)
	return fmt.Sprintf("%dh%02d", d/time.Hour, (d%time.Hour)/time.Minute)
}

func (m model) listTabs() string {
	// The tab key switches the report, so say which key switches these tabs.
	label := "r switches · work unless a rule says break"
	if m.list == rulesList {
		label = fmt.Sprintf("r switches · away after %dm without input", m.rules.AwayAfterMinutes)
	}
	return tabs([]string{"Programs & sites", "Rules"}, int(m.list)) + "   " + dimStyle.Render(label)
}

// Column widths of the programs list.
const (
	nameWidth = 20
	exeWidth  = 11
	timeWidth = 7
	kindWidth = 6
)

// barWidth leaves room for the WHY column on narrow screens.
func barWidth(width int) int {
	return min(max(width-2-nameWidth-exeCol(width)-timeWidth-kindWidth-6-24, 0), 10)
}

// exeCol is the width of the program column. A narrow screen leaves it out, so the WHY
// column, which says why a row is a break, still fits.
func exeCol(width int) int {
	if width < 72 {
		return 0
	}
	return exeWidth + 1
}

func (m model) columns(width int) string {
	if m.list == rulesList {
		return dimStyle.Render("  " + pad("RULE", 30) + "  " + pad("MATCHES", 14) + "  TODAY")
	}

	bar := barWidth(width)
	line := "  " + pad("WHAT", nameWidth+exeCol(width)) + " " + padLeft("TIME", timeWidth) + "  "
	if bar > 0 {
		line += strings.Repeat(" ", bar+2)
	}
	return dimStyle.Render(line + pad("COUNTS", kindWidth) + "  WHY")
}

func (m model) listView(width, rows int) string {
	n := m.listLen()
	if n == 0 {
		if m.list == rulesList {
			return dimStyle.Render("no break rules, everything counts as work. Press a to add one.")
		}
		if len(m.samples) > 0 {
			return dimStyle.Render("only time away so far · programs show up here once you use the PC")
		}
		return dimStyle.Render("nothing recorded today yet")
	}

	// When the list does not fit, the last line says how many rows are hidden.
	shown := rows
	if n > rows {
		shown = max(rows-1, 1)
	}

	// Scroll just enough to keep the cursor on screen.
	offset := max(m.cursor-shown+1, 0)

	// The list is grouped by kind, so the longest row is not always the first.
	var longest time.Duration
	for _, a := range m.apps {
		longest = max(longest, a.Time)
	}

	var lines []string
	for i := offset; i < n && i < offset+shown; i++ {
		selected := i == m.cursor

		var line string
		if m.list == rulesList {
			r := m.rules.Break[i]
			line = ruleRow(r, m.ruleTime[r], selected)
		} else {
			line = appRow(m.apps[i], longest, barWidth(width), exeCol(width), selected)
		}

		if selected {
			line = accentStyle.Render("› ") + line
		} else {
			line = "  " + line
		}
		lines = append(lines, line)
	}

	if n > shown {
		var more []string
		if offset > 0 {
			more = append(more, fmt.Sprintf("↑ %d more", offset))
		}
		if below := n - offset - shown; below > 0 {
			more = append(more, fmt.Sprintf("↓ %d more", below))
		}
		lines = append(lines, dimStyle.Render("  "+strings.Join(more, " · ")))
	}

	return strings.Join(lines, "\n")
}

func appRow(a report.AppTotal, longest time.Duration, bar, exeW int, selected bool) string {
	name := pad(a.Name, nameWidth)
	if selected {
		name = boldStyle.Render(name)
	}

	exe := ""
	switch {
	case a.IsSite():
		exe = a.Exe
	case activity.IsBrowser(a.Exe):
		// The browser showed only its own name, so the page is not known.
		exe = "no page"
	}

	line := name + " "
	if exeW > 0 {
		line += dimStyle.Render(pad(exe, exeW-1)) + " "
	}
	line += padLeft(shortDuration(a.Time), timeWidth) + "  "

	style := kindStyle(a.Kind)
	if bar > 0 {
		line += style.Render(pad(strings.Repeat("█", max(int(a.Time*time.Duration(bar)/longest), 1)), bar)) + "  "
	}

	why := dimStyle.Render("no rule")
	if a.Rule != "" {
		why = ruleText(a.Rule)
	}

	return line + style.Render(pad(string(a.Kind), kindWidth)) + "  " + why
}

func ruleRow(r classify.Rule, today time.Duration, selected bool) string {
	text := pad(string(r), 30)
	if selected {
		text = boldStyle.Render(text)
	}

	what := "window title"
	if r.IsProgram() {
		what = "program"
	}

	used := dimStyle.Render("-")
	if today > 0 {
		used = shortDuration(today)
	}

	return text + "  " + dimStyle.Render(pad(what, 14)) + "  " + used
}

// pad cuts or fills s with spaces to exactly n cells.
func pad(s string, n int) string {
	s = ansi.Truncate(s, n, "…")
	return s + strings.Repeat(" ", n-ansi.StringWidth(s))
}

// padLeft is pad with the spaces in front, for numbers.
func padLeft(s string, n int) string {
	s = ansi.Truncate(s, n, "…")
	return strings.Repeat(" ", n-ansi.StringWidth(s)) + s
}

// fit cuts or pads s to exactly n lines, each at most width wide, so the panels keep their size.
func fit(s string, n, width int) string {
	lines := strings.Split(s, "\n")
	if len(lines) > n {
		lines = lines[:n]
	}
	for len(lines) < n {
		lines = append(lines, "")
	}
	for i, l := range lines {
		lines[i] = ansi.Truncate(l, width, "…")
	}
	return strings.Join(lines, "\n")
}
