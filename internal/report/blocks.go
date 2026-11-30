// Package report turns samples into time blocks and totals.
package report

import (
	"time"

	"github.com/haki/shiftly/internal/activity"
	"github.com/haki/shiftly/internal/classify"
)

// Block is a stretch of time of one kind, like 09:00-12:30 work.
type Block struct {
	Start time.Time
	End   time.Time
	Kind  activity.Kind
}

func (b Block) Duration() time.Duration {
	return b.End.Sub(b.Start)
}

// Blocks joins samples of the same kind into blocks.
// step is the time between samples. A longer gap, e.g. when the PC was off, ends a block.
func Blocks(samples []activity.Sample, rules classify.Rules, step time.Duration) []Block {
	var blocks []Block

	for _, s := range samples {
		kind := rules.Kind(s)
		end := s.Time.Add(step)
		start := s.Time

		if kind == activity.Away {
			blocks, start = backdateAway(blocks, start, s.Time.Add(-s.Idle), step)
		}

		var last *Block
		if len(blocks) > 0 {
			last = &blocks[len(blocks)-1]
		}

		if last != nil && last.Kind == kind && start.Sub(last.End) <= step {
			last.End = end
			continue
		}

		blocks = append(blocks, Block{
			Start: start,
			End:   end,
			Kind:  kind,
		})
	}

	return blocks
}

func backdateAway(blocks []Block, start, awayFrom time.Time, step time.Duration) ([]Block, time.Time) {
	for len(blocks) > 0 {
		last := &blocks[len(blocks)-1]

		if last.Kind == activity.Away || start.Sub(last.End) > step || !last.End.After(awayFrom) {
			break
		}

		if !last.Start.Before(awayFrom) {
			start = last.Start
			blocks = blocks[:len(blocks)-1]
			continue
		}

		last.End = awayFrom
		start = awayFrom
		break
	}

	return blocks, start
}
