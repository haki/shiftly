package tui

import (
	"encoding/json"
	"maps"
	"time"

	"github.com/haki/shiftly/internal/activity"
	"github.com/haki/shiftly/internal/classify"
	"github.com/haki/shiftly/internal/report"
	"github.com/haki/shiftly/internal/store"
)

// dayStat is the work and break time of one day.
type dayStat struct {
	day    time.Time
	work   time.Duration
	brk    time.Duration
	future bool
}

// dayCache keeps past days in memory. Past days don't change, so each file is read
// once, and each day is added up again only when the rules change.
type dayCache struct {
	st   *store.Store
	past map[string][]activity.Sample

	stat      map[string]dayStat
	statRules string

	// today is read once per refresh by readToday.
	today     []activity.Sample
	todayStat *dayStat
}

func newDayCache(st *store.Store) *dayCache {
	return &dayCache{st: st, past: map[string][]activity.Sample{}, stat: map[string]dayStat{}}
}

// readToday reads today's samples again. Today is still being recorded.
func (c *dayCache) readToday(now time.Time) ([]activity.Sample, error) {
	s, err := c.st.Day(now)
	c.today, c.todayStat = s, nil
	return s, err
}

// reset forgets every day read so far, for when saved samples were deleted.
func (c *dayCache) reset() {
	clear(c.past)
	clear(c.stat)
	c.statRules = ""
	c.today, c.todayStat = nil, nil
}

// forget drops the days before oldest, so a screen left open for weeks does not keep
// every day it ever showed.
func (c *dayCache) forget(oldest time.Time) {
	before := func(key string) bool { return key < oldest.Format(time.DateOnly) }
	maps.DeleteFunc(c.past, func(key string, _ []activity.Sample) bool { return before(key) })
	maps.DeleteFunc(c.stat, func(key string, _ dayStat) bool { return before(key) })
}

func (c *dayCache) samples(day, now time.Time) ([]activity.Sample, error) {
	if sameDay(day, now) {
		return c.today, nil
	}

	key := day.Format(time.DateOnly)
	if s, ok := c.past[key]; ok {
		return s, nil
	}

	s, err := c.st.Day(day)
	if err != nil {
		return nil, err
	}

	c.past[key] = s
	return s, nil
}

// stats returns one dayStat for each of n days starting at first.
// Days after now are marked as future and have no time.
func (c *dayCache) stats(first time.Time, n int, now time.Time, rules classify.Rules, step time.Duration) ([]dayStat, error) {
	// JSON keeps ["Prime Video"] and ["Prime", "Video"] apart.
	if key, _ := json.Marshal(rules); string(key) != c.statRules {
		clear(c.stat)
		c.statRules = string(key)
		c.todayStat = nil
	}

	days := make([]dayStat, 0, n)

	// AddDate, not Add(24*time.Hour): a day with a clock change is not 24 hours long.
	for i := range n {
		day := first.AddDate(0, 0, i)
		if day.After(now) {
			days = append(days, dayStat{day: day, future: true})
			continue
		}

		key := day.Format(time.DateOnly)
		if d, ok := c.stat[key]; ok {
			days = append(days, d)
			continue
		}
		if c.todayStat != nil && sameDay(day, now) {
			days = append(days, *c.todayStat)
			continue
		}

		s, err := c.samples(day, now)
		if err != nil {
			return days, err
		}

		t := report.Totals(report.Blocks(s, rules, step))
		d := dayStat{day: day, work: t[activity.Work], brk: t[activity.Break]}
		if sameDay(day, now) {
			c.todayStat = &d
		} else {
			c.stat[key] = d
		}
		days = append(days, d)
	}

	return days, nil
}

func sameDay(a, b time.Time) bool {
	ay, am, ad := a.Date()
	by, bm, bd := b.Date()
	return ay == by && am == bm && ad == bd
}

func daysIn(first time.Time) int {
	return first.AddDate(0, 1, -1).Day()
}
