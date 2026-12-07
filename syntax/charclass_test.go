package syntax

import (
	"testing"
	"unicode"
)

func TestCharSetSerializeRoundTrip(t *testing.T) {
	// create our set
	set := &CharSet{}
	set.addRange('a', 'z')
	set.addRange('A', 'Z')
	set.addChar(':')
	set.addDigit(false, false)

	// serialize and de-serialize it
	hash := set.Hash()
	newSet := NewCharSetRuntime(string(hash))

	// make sure it was a clean round-trip
	if !set.Equals(&newSet) {
		t.Fail()
	}
}

func TestCanonicalize(t *testing.T) {
	set := &CharSet{}
	set.addRange('\x01', unicode.MaxRune)

	if want, got := "[^\\x00]", set.String(); want != got {
		t.Fatalf("wanted: %s, got %s", want, got)
	}
}

func TestAddLowercaseComplementRange(t *testing.T) {
	set := NotECMADigitClass()
	set.addLowercase()

	if set.CharIn('1') {
		t.Fatal("digit should remain excluded")
	}
	if !set.CharIn('t') {
		t.Fatal("letter should remain included")
	}
}

// addCaseEquivalencesLegacy is the original per-rune implementation, kept here
// as a reference for the differential test of the table-driven version.
func addCaseEquivalencesLegacy(c *CharSet) {
	if c.anything {
		return
	}
	rangeCount := len(c.ranges)
	for i := 0; i < rangeCount; i++ {
		r := c.ranges[i]
		for ch := r.First; ch <= r.Last; ch++ {
			for _, eq := range tryFindCaseEquivalences(ch) {
				c.ranges = append(c.ranges, SingleRange{First: eq, Last: eq})
			}
		}
	}
	c.canonicalize()
}

func TestAddCaseEquivalencesMatchesLegacy(t *testing.T) {
	// addCaseEquivalences takes no RegexOptions in this tree, so there is no
	// option dimension to vary; instead exercise the set shapes that callers
	// produce: single ranges, multiple ranges, categories, negated sets, and
	// the anything set.
	sets := [][]SingleRange{
		// the whole rune space
		{{First: 0, Last: unicode.MaxRune}},
		// assorted boundaries and case-heavy blocks
		{{First: 0, Last: unicode.MaxASCII}},
		{{First: 'a', Last: 'z'}},
		{{First: 'A', Last: 'Z'}},
		{{First: 0x00C0, Last: 0x00FF}},
		{{First: 0x0100, Last: 0x017F}},
		{{First: 0x0391, Last: 0x03C9}},
		{{First: 0x1E00, Last: 0x1EFF}},
		{{First: 0x10400, Last: 0x1044F}},
		{{First: unicode.MaxRune, Last: unicode.MaxRune}},
		{{First: 0x1E2A, Last: 0x1E2A}},
		// multiple ranges in one set, including duplicates of fold groups
		{
			{First: 'a', Last: 'c'},
			{First: 'C', Last: 'F'},
			{First: 0x0130, Last: 0x0131},
			{First: 0x212A, Last: 0x212B},
		},
		{
			{First: 0, Last: 0x40},
			{First: 0x5B, Last: 0x60},
			{First: 0x7B, Last: unicode.MaxRune},
		},
	}

	// Add deterministic pseudo-random ranges, mostly narrow so the reference
	// implementation stays cheap; a few wider ones probe block boundaries.
	seed := uint64(0x9E3779B97F4A7C15)
	next := func() uint64 {
		seed ^= seed << 13
		seed ^= seed >> 7
		seed ^= seed << 17
		return seed
	}
	for i := 0; i < 400; i++ {
		first := rune(next() % (unicode.MaxRune + 1))
		width := rune(next() % 64)
		if i%50 == 0 {
			width = rune(next() % 4096)
		}
		last := first + width
		if last > unicode.MaxRune {
			last = unicode.MaxRune
		}
		sets = append(sets, []SingleRange{{First: first, Last: last}})
	}

	for i, rs := range sets {
		newSet := &CharSet{ranges: append([]SingleRange(nil), rs...)}
		legacySet := &CharSet{ranges: append([]SingleRange(nil), rs...)}

		newSet.addCaseEquivalences()
		addCaseEquivalencesLegacy(legacySet)

		if !newSet.Equals(legacySet) {
			t.Fatalf("set %d (%v): new result %s, legacy result %s", i, rs, newSet.String(), legacySet.String())
		}
	}

	// Categories, negation and the anything flag must not change behavior.
	withCats := func() *CharSet {
		return &CharSet{
			ranges:     []SingleRange{{First: 'A', Last: 'Z'}},
			categories: []Category{{Cat: "Nd"}},
			negate:     true,
		}
	}
	newSet, legacySet := withCats(), withCats()
	newSet.addCaseEquivalences()
	addCaseEquivalencesLegacy(legacySet)
	if !newSet.Equals(legacySet) {
		t.Fatalf("negated set with categories: new result %s, legacy result %s", newSet.String(), legacySet.String())
	}

	anythingSet := &CharSet{anything: true}
	anythingSet.addCaseEquivalences()
	if !anythingSet.IsAnything() {
		t.Fatal("anything set should be left untouched")
	}
}
