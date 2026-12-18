package regexp2

import (
	"regexp"
	"slices"
	"strings"
	"testing"
	"time"
)

// Exercise the parser as well as the interpreter. Limit counted repeats at
// compile time, before MatchTimeout can protect the worker.
func FuzzCompileAndMatch(f *testing.F) {
	f.Add(`(?<word>\w+)(?:-([0-9]+))?`, "éclair-42")
	f.Add(`(a+)+$`, "aaaaaaaa!")
	f.Add(`[abc`, "")
	f.Fuzz(func(t *testing.T, pattern, input string) {
		if len(pattern) > 96 || len(input) > 256 || strings.Contains(pattern, "{") {
			t.Skip()
		}
		re, err := Compile(pattern, OptionMaxBacktrackingStackSize(8192))
		if err != nil {
			return
		}
		re.MatchTimeout = 100 * time.Millisecond
		text := []rune(input)
		m, err := re.FindRunesMatch(text)
		if err != nil || m == nil {
			return
		}
		for _, group := range m.Groups() {
			for _, c := range group.Captures {
				if c.RuneIndex < 0 || c.RuneLength < 0 || c.RuneIndex > len(text)-c.RuneLength {
					t.Fatalf("capture [%d, +%d) outside %d runes", c.RuneIndex, c.RuneLength, len(text))
				}
			}
		}
	})
}

func FuzzOptimizationsEquivalent(f *testing.F) {
	// A bounded pattern grammar keeps both scans cheap even on long misses.
	// Keep the #22 reproductions in the seed corpus for ordinary go test runs.
	patterns := []struct{ pattern, input string }{
		{`a|[^x]`, "aab"}, {`a*[^x]`, "aab"}, {`a?[^x]`, "aab"},
		{`(?:\\.|[^\n])+`, `\0"`},
		{`(?<=a)(b+)(?=c)`, "abbc"},
		{`(?=foo|bar)(\w+)`, "π foo bar"},
		{`(\w+)(?=\s*:\s*(?:Function|\([^)]*\)))`, "name: Function"},
		{`^\s*(const|static)\b`, "x\n static"},
	}
	for i, p := range patterns {
		f.Add(byte(i), "ab", "cd", p.input)
	}
	f.Add(byte(len(patterns)), "ab", "x", "abc")
	f.Fuzz(func(t *testing.T, kind byte, a, b, input string) {
		if len(input) > 64 || len(a) > 12 || len(b) > 12 {
			t.Skip()
		}
		var pattern, reference string
		if int(kind) < len(patterns) {
			pattern = patterns[kind].pattern
			reference = pattern
		} else {
			if a == "" || b == "" {
				t.Skip()
			}
			// Put a zero-width assertion before each nonempty literal in the
			// reference so the compiler cannot group branches by first rune.
			a, b = string([]rune(a)), string([]rune(b))
			branches := []string{regexp.QuoteMeta(a), regexp.QuoteMeta(b), regexp.QuoteMeta(string([]rune(a)[0])), regexp.QuoteMeta(a + b)}
			pattern = "(" + strings.Join(branches, "|") + ")" + `(c?)`
			const guard = `(?=[\s\S])`
			reference = "(" + guard + strings.Join(branches, "|"+guard) + ")" + `(c?)`
		}
		optimized := MustCompile(pattern, Multiline, OptionMaintainCaptureOrder())
		plain := compileWithoutSearchOptimizations(reference, Multiline, OptionMaintainCaptureOrder())
		plain.code.RequiredRunes = nil
		plain.code.RequiredBranches = nil
		plain.code.LeadingFilter = nil
		plain.code.FcPrefix = nil
		plain.code.BmPrefix = nil
		plain.code.Anchors = 0
		text := []rune(input)
		for start := 0; start <= len(text); start++ {
			got, err := optimized.FindRunesCaptureIndicesStartingAt(text, start, nil)
			if err != nil {
				t.Fatal(err)
			}
			want, err := plain.FindRunesCaptureIndicesStartingAt(text, start, nil)
			if err != nil {
				t.Fatal(err)
			}
			if !slices.Equal(got, want) {
				t.Fatalf("%q on %q from %d: got %v, unoptimized %v", pattern, input, start, got, want)
			}
		}
	})
}
