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

		var last *Block
		if len(blocks) > 0 {
			last = &blocks[len(blocks)-1]
		}

		if last != nil && last.Kind == kind && s.Time.Sub(last.End) <= step {
			last.End = end
			continue
		}

		blocks = append(blocks, Block{
			Start: s.Time,
			End:   end,
			Kind:  kind,
		})
	}

	return blocks
}
