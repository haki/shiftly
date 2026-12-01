package activity

import (
	"regexp"
	"strings"
	"unicode/utf8"
)

// browsers are the programs whose window title tells the website.
var browsers = map[string]bool{
	"chrome.exe":  true,
	"brave.exe":   true,
	"msedge.exe":  true,
	"firefox.exe": true,
	"opera.exe":   true,
	"vivaldi.exe": true,
}

// browserNames are the names browsers put at the end of the window title.
var browserNames = map[string]bool{
	"google chrome":   true,
	"brave":           true,
	"microsoft edge":  true,
	"mozilla firefox": true,
	"firefox":         true,
	"opera":           true,
	"vivaldi":         true,
	// Firefox private windows.
	"mozilla firefox private browsing": true,
	"firefox private browsing":         true,
}

// edgeMorePages is the "and 3 more pages - Personal" Edge puts after the page title
// when tabs are grouped, with the profile name after it.
var edgeMorePages = regexp.MustCompile(` and \d+ more pages?( - .*)?$`)

// edgeProfile is the profile name Edge can put between the page title and its own name.
// Profiles can have any name; these are the ones Edge gives them.
var edgeProfile = regexp.MustCompile(`^(\[InPrivate\]|InPrivate|Personal|Work|Guest|Profile \d+)$`)

// TitleSeparator splits a title into parts, like "Lofi - YouTube".
var TitleSeparator = regexp.MustCompile(` [-—–|·] `)

// zeroWidthSpace is hidden inside the name Edge puts in its title.
var zeroWidthSpace = string(rune(0x200b))

// IsBrowser reports whether exe is a web browser.
func IsBrowser(exe string) bool {
	return browsers[strings.ToLower(exe)]
}

// IsBrowser reports whether s was taken in a web browser.
func (s Sample) IsBrowser() bool {
	return IsBrowser(s.Exe)
}

// Page returns the window title without the browser's name at the end, so
// "Lofi - YouTube - Google Chrome" becomes "Lofi - YouTube". It is empty for a
// browser window that shows only its own name.
func (s Sample) Page() string {
	if !s.IsBrowser() {
		return s.Title
	}

	t := s.Title
	for {
		if isBrowserName(t) {
			return ""
		}

		start, end := lastSeparator(t)
		if start < 0 || !isBrowserName(t[end:]) {
			break
		}
		t = t[:start]
	}

	if !strings.EqualFold(s.Exe, "msedge.exe") {
		return t
	}

	if strings.Contains(t, " more page") {
		return edgeMorePages.ReplaceAllString(t, "")
	}
	if start, end := lastSeparator(t); start >= 0 && edgeProfile.MatchString(t[end:]) {
		return t[:start]
	}
	return t
}

// lastSeparator finds the last TitleSeparator in t, like " - ". It returns -1 if there
// is none. Page runs for every sample in a report, and this is much faster than the regexp.
func lastSeparator(t string) (start, end int) {
	for i := len(t) - 1; i > 0; i-- {
		if t[i] != ' ' {
			continue
		}

		r, size := utf8.DecodeLastRuneInString(t[:i])
		mark := i - size
		if strings.ContainsRune("-—–|·", r) && mark > 0 && t[mark-1] == ' ' {
			return mark - 1, i + 1
		}
	}
	return -1, -1
}

func isBrowserName(s string) bool {
	return browserNames[strings.ToLower(strings.TrimSpace(strings.ReplaceAll(s, zeroWidthSpace, "")))]
}
