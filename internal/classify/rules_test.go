package classify_test

import (
	"os"
	"path/filepath"
	"reflect"
	"testing"
	"time"

	"github.com/haki/shiftly/internal/activity"
	"github.com/haki/shiftly/internal/classify"
)

func TestRulesKind(t *testing.T) {
	rules := classify.Rules{
		AwayAfterMinutes: 5,
		Break:            []classify.Rule{"steam.exe"},
	}

	tests := []struct {
		name string
		exe  string
		idle time.Duration
		want activity.Kind
	}{
		{
			name: "work",
			exe:  "Code.exe",
			idle: 10 * time.Second,
			want: activity.Work,
		},
		{
			name: "break",
			exe:  "steam.exe",
			idle: time.Minute,
			want: activity.Break,
		},
		{
			name: "idle too long",
			exe:  "Code.exe",
			idle: 6 * time.Minute,
			want: activity.Away,
		},
		{
			name: "idle exactly at limit",
			exe:  "Code.exe",
			idle: 5 * time.Minute,
			want: activity.Away,
		},
		{
			name: "game but away",
			exe:  "steam.exe",
			idle: 10 * time.Minute,
			want: activity.Away,
		},
		{
			name: "lock screen",
			exe:  "",
			idle: 0,
			want: activity.Away,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			s := activity.Sample{Exe: tt.exe, Idle: tt.idle}

			if rules.Kind(s) != tt.want {
				t.Errorf("got %v, want %v", rules.Kind(s), tt.want)
			}
		})
	}
}

func TestLoadMissingFile(t *testing.T) {
	path := filepath.Join(t.TempDir(), "rules.json")

	rules, err := classify.Load(path)

	if err != nil {
		t.Fatal(err)
	}

	if rules.AwayAfterMinutes != 5 {
		t.Errorf("expected 5 got %d", rules.AwayAfterMinutes)
	}
}

func TestLoadKeepsDefaults(t *testing.T) {
	path := filepath.Join(t.TempDir(), "rules.json")
	err := os.WriteFile(path, []byte(`{"break": ["steam.exe"]}`), 0o644)
	if err != nil {
		t.Fatal(err)
	}

	rules, err := classify.Load(path)
	if err != nil {
		t.Fatal(err)
	}

	if rules.AwayAfterMinutes != 5 {
		t.Errorf("expected 5 got %d", rules.AwayAfterMinutes)
	}

	if len(rules.Break) != 1 {
		t.Fatalf("expected 1 rule got %d", len(rules.Break))
	}

	if rules.Break[0] != "steam.exe" {
		t.Errorf("expected steam.exe got %s", rules.Break[0])
	}
}

func TestLoadRejectsZero(t *testing.T) {
	path := filepath.Join(t.TempDir(), "rules.json")
	err := os.WriteFile(path, []byte(`{"away_after_minutes": 0}`), 0o644)
	if err != nil {
		t.Fatal(err)
	}

	_, err = classify.Load(path)
	if err == nil {
		t.Fatal("expected error, got none")
	}
}

func TestAddBreak(t *testing.T) {
	rules := classify.Rules{AwayAfterMinutes: 5}

	if !rules.AddBreak("Discord.exe") {
		t.Fatal("expected the rule to be added")
	}

	if rules.AddBreak("discord.EXE") {
		t.Error("the same rule with other case was added twice")
	}

	want := []classify.Rule{"Discord.exe"}
	if !reflect.DeepEqual(rules.Break, want) {
		t.Errorf("got %v, want %v", rules.Break, want)
	}
}

func TestRemoveBreak(t *testing.T) {
	rules := classify.Rules{
		AwayAfterMinutes: 5,
		Break:            []classify.Rule{"steam.exe", "YouTube", "Netflix"},
	}

	if !rules.RemoveBreak("youtube") {
		t.Fatal("expected the rule to be removed")
	}

	if rules.RemoveBreak("Twitch") {
		t.Error("removed a rule that was not there")
	}

	want := []classify.Rule{"steam.exe", "Netflix"}
	if !reflect.DeepEqual(rules.Break, want) {
		t.Errorf("got %v, want %v", rules.Break, want)
	}
}

func TestSaveAndLoad(t *testing.T) {
	// The folder does not exist yet, Save has to create it.
	path := filepath.Join(t.TempDir(), "shiftly", "rules.json")

	want := classify.Rules{
		AwayAfterMinutes: 10,
		Break:            []classify.Rule{"steam.exe", "Prime Video"},
	}

	if err := classify.Save(path, want); err != nil {
		t.Fatal(err)
	}

	got, err := classify.Load(path)
	if err != nil {
		t.Fatal(err)
	}

	if !reflect.DeepEqual(got, want) {
		t.Errorf("got %+v, want %+v", got, want)
	}
}

func TestBreakRule(t *testing.T) {
	rules := classify.Rules{AwayAfterMinutes: 5, Break: []classify.Rule{"steam.exe", "YouTube"}}

	tests := []struct {
		s    activity.Sample
		want classify.Rule
		ok   bool
	}{
		{activity.Sample{Exe: "steam.exe", Title: "Steam"}, "steam.exe", true},
		{activity.Sample{Exe: "brave.exe", Title: "Lofi - YouTube - Brave"}, "YouTube", true},
		{activity.Sample{Exe: "brave.exe", Title: "Google - Brave"}, "", false},
	}

	for _, test := range tests {
		got, ok := rules.BreakRule(test.s)
		if got != test.want || ok != test.ok {
			t.Errorf("BreakRule(%+v) = %q, %v, want %q, %v", test.s, got, ok, test.want, test.ok)
		}
	}
}

func TestHidden(t *testing.T) {
	r := classify.Rules{AwayAfterMinutes: 5}
	if !r.AddHide("Some Site") || r.AddHide("some site") {
		t.Fatal("AddHide must add a rule once, case ignored")
	}

	tests := []struct {
		s    activity.Sample
		want bool
	}{
		{activity.Sample{Exe: "brave.exe", Title: "Page - Some Site - Brave"}, true},
		{activity.Sample{Exe: "brave.exe", Title: "Other - Brave"}, false},
		{activity.Sample{Exe: "Code.exe", Title: "main.go"}, false},
	}
	for _, test := range tests {
		if got := r.Hidden(test.s); got != test.want {
			t.Errorf("Hidden(%q) = %v, want %v", test.s.Title, got, test.want)
		}
	}

	if !r.RemoveHide("SOME SITE") || len(r.Hide) != 0 {
		t.Errorf("RemoveHide left %v", r.Hide)
	}
}
