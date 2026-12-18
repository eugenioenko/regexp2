package regexp2

import (
	"encoding/json"
	"os"
	"testing"
)

// BenchmarkTextMate replays bounded scanner searches from textmate-go.
// Each iteration processes one fixed batch, reusing the capture buffer.
func BenchmarkTextMate(b *testing.B) {
	type search struct {
		Text         string
		Start, Limit int
	}
	var fixtures []struct {
		Language string
		Cases    []struct {
			Pattern  string
			Searches []search
		}
	}
	data, err := os.ReadFile("testdata/textmate/searches.json")
	if err != nil {
		b.Fatal(err)
	}
	if err = json.Unmarshal(data, &fixtures); err != nil {
		b.Fatal(err)
	}
	for _, fixture := range fixtures {
		b.Run(fixture.Language, func(b *testing.B) {
			type call struct {
				re           *Regexp
				text         []rune
				start, limit int
			}
			var calls []call
			for _, c := range fixture.Cases {
				re := MustCompile(c.Pattern, Multiline, OptionMaintainCaptureOrder())
				for _, s := range c.Searches {
					calls = append(calls, call{re, []rune(s.Text), s.Start, s.Limit})
				}
			}
			b.ReportAllocs()
			var buf []CaptureIndex
			for b.Loop() {
				for _, c := range calls {
					var err error
					buf, err = c.re.FindRunesCaptureIndicesWithMemo(c.text, c.start, c.limit, nil, buf[:0])
					if err != nil {
						b.Fatal(err)
					}
				}
			}
		})
	}
}
