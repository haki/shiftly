package report_test

import (
	"reflect"
	"testing"
	"time"

	"github.com/haki/shiftly/internal/activity"
	"github.com/haki/shiftly/internal/classify"
	"github.com/haki/shiftly/internal/report"
)

func TestBlocks(t *testing.T) {
	base := time.Date(2026, 11, 30, 9, 0, 0, 0, time.UTC)
	step := 15 * time.Second
	rules := classify.Rules{AwayAfterMinutes: 5, Break: []classify.Rule{{Exe: "steam.exe"}}}

	at := func(i int, exe string) activity.Sample {
		return activity.Sample{
			Time: base.Add(time.Duration(i) * step),
			Exe:  exe,
		}
	}

	block := func(from, to int, kind activity.Kind) report.Block {
		return report.Block{
			Start: base.Add(time.Duration(from) * step),
			End:   base.Add(time.Duration(to) * step),
			Kind:  kind,
		}
	}

	tests := []struct {
		name    string
		samples []activity.Sample
		want    []report.Block
	}{
		{
			name:    "no samples",
			samples: nil,
			want:    nil,
		},
		{
			name: "no kind",
			samples: []activity.Sample{
				at(0, "Code.exe"),
				at(1, "Code.exe"),
				at(2, "Code.exe"),
			},
			want: []report.Block{
				block(0, 3, activity.Work),
			},
		},
		{
			name: "kind changes",
			samples: []activity.Sample{
				at(0, "Code.exe"),
				at(1, "Code.exe"),
				at(2, "steam.exe"),
				at(3, "Code.exe"),
			},
			want: []report.Block{
				block(0, 2, activity.Work),
				block(2, 3, activity.Break),
				block(3, 4, activity.Work),
			},
		},
		{
			name: "long gap splits",
			samples: []activity.Sample{
				at(0, "Code.exe"),
				at(1, "Code.exe"),
				at(10, "Code.exe"),
			},
			want: []report.Block{
				block(0, 2, activity.Work),
				block(10, 11, activity.Work),
			},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got := report.Blocks(tt.samples, rules, step)

			if !reflect.DeepEqual(got, tt.want) {
				t.Errorf("got %v, want %v", got, tt.want)
			}
		})
	}
}

func TestBlocksIgnoresTimingNoise(t *testing.T) {
	base := time.Date(2026, 11, 30, 9, 0, 0, 0, time.UTC)
	step := 15 * time.Second

	rules := classify.Rules{
		AwayAfterMinutes: 5,
	}

	samples := []activity.Sample{
		{
			Time: base,
			Exe:  "Code.exe",
		},
		{
			Time: base.Add(step + 5*time.Millisecond),
			Exe:  "Code.exe",
		},
	}

	got := report.Blocks(samples, rules, step)

	if len(got) != 1 {
		t.Fatalf("expected 1 block, got %d", len(got))
	}

	wantEnd := base.Add(2*step + 5*time.Millisecond)

	if !got[0].End.Equal(wantEnd) {
		t.Errorf("got end %v, want %v", got[0].End, wantEnd)
	}
}
