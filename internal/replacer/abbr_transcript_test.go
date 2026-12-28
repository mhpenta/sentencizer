package replacer

import (
	"strings"
	"testing"

	"github.com/sentencizer/sentencizer/internal/processor"
)

func TestRepeatedAbbreviationCandidates(t *testing.T) {
	a := NewAbbreviationReplacer(processor.Standard())
	for _, tc := range []struct{ in, want string }{
		{"We plan on improving prices. This is progress.", "We plan on improving prices. This is progress."},
		{"  This is progress.", "This is progress."},
		{"Our Inc Group owns Inc. today.", "Our Inc Group owns Inc∯ today."},
		{"Call Dr. Dr. Jones at ext. 12.", "Call Dr∯ Dr∯ Jones at ext∯ 12."},
		{"Acme Inc. sells for INC. today.", "Acme Inc∯ sells for INC∯ today."},
		{"Acme Inc Group owns\tInc. today.", "Acme Inc Group owns\tInc∯ today."},
		{"Inc. sold to inc. today — it’s growing.", "Inc∯ sold to inc∯ today — it’s growing."},
		{"is iſ. here", "is iſ∯ here"},
		{"Café Inc. is in the U.S. today.", "Café Inc∯ is in the U.S∯ today."},
	} {
		if got := a.SearchForAbbreviationsInString(tc.in); got != tc.want {
			t.Errorf("input %q: got %q, want %q", tc.in, got, tc.want)
		}
	}
}

func BenchmarkTranscriptAbbreviations(b *testing.B) {
	a := NewAbbreviationReplacer(processor.Standard())
	text := strings.Repeat("Our plan is to improve prices. Acme Inc. is expanding in the U.S. next year. ", 600)
	b.SetBytes(int64(len(text)))
	b.ReportAllocs()
	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		a.SearchForAbbreviationsInString(text)
	}
}
