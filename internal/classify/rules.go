package classify

import (
	"encoding/json"
	"errors"
	"fmt"
	"io/fs"
	"os"
	"time"

	"github.com/haki/shiftly/internal/activity"
)

// Rules decides if a sample is work, a break, or time, away.
type Rules struct {
	// AwayAfterMinutes is how long without input counts as away.
	AwayAfterMinutes int `json:"away_after_minutes"`
	// Break lists the windows the count as a break.
	Break []Rule `json:"break"`
}

// Default returns rulse with no breaks and a 5 minute away limit
func Default() Rules {
	return Rules{
		AwayAfterMinutes: 5,
		Break:            []Rule{},
	}
}

// Kind returns how time of s is counted
func (r Rules) Kind(s activity.Sample) activity.Kind {
	// Away is checked first: a game lef open while you are out is still time away.
	if s.Exe == "" {
		return activity.Away
	}

	if s.Idle >= time.Duration(r.AwayAfterMinutes)*time.Minute {
		return activity.Away
	}

	for _, rr := range r.Break {
		if rr.matches(s) {
			return activity.Break
		}
	}

	return activity.Work
}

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
