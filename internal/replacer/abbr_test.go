package replacer

import (
	"strings"
	"testing"

	"github.com/sentencizer/sentencizer/internal/processor"
)

func TestAbbreviationReplacer_SearchForAbbreviationsInString(t *testing.T) {
	type args struct {
		text string
	}
	tests := []struct {
		args args
		want string
	}{
		{
			args: args{
				text: "I can see Mt. Fuji from here.",
			},
			want: "I can see Mt∯ Fuji from here.",
		},
		{
			args: args{
				text: "ext. 13 is my office.",
			},
			want: "ext∯ 13 is my office.",
		},
		{
			args: args{
				text: "Google Inc. is a subsidiary of Alphabet Inc.",
			},
			want: "Google Inc∯ is a subsidiary of Alphabet Inc.",
		},
	}
	for _, tt := range tests {
		t.Run(tt.args.text, func(t *testing.T) {
			a := NewAbbreviationReplacer(processor.Standard())
			if got := a.SearchForAbbreviationsInString(tt.args.text); got != tt.want {
				t.Errorf("AbbreviationReplacer.SearchForAbbreviationsInString() = %q, want %q", got, tt.want)
			}
		})
	}
}

func TestAbbreviationReplacer_ReplaceAbbreviationAsSentenceBoundary(t *testing.T) {
	type args struct {
		text string
	}
	tests := []struct {
		args args
		want string
	}{
		{
			args: args{
				text: "It's U.S.A∯ Why not U.K.?",
			},
			want: "It's U.S.A. Why not U.K.?",
		},
	}
	for _, tt := range tests {
		t.Run(tt.args.text, func(t *testing.T) {
			a := NewAbbreviationReplacer(processor.Standard())
			if got := a.ReplaceAbbreviationAsSentenceBoundary(tt.args.text); got != tt.want {
				t.Errorf("AbbreviationReplacer.ReplaceAbbreviationAsSentenceBoundary() = %q, want %q", got, tt.want)
			}
		})
	}
}

func TestRepeatedAbbreviations(t *testing.T) {
	a := NewAbbreviationReplacer(processor.Standard())
	for _, tt := range []struct{ text, want string }{
		{"This is in the park.", "This is in the park."},
		{"  This is here.", "This is here."},
		{"Inc Group met\tInc. today.", "Inc Group met\tInc∯ today."},
		{"Inc. met INC. today.", "Inc∯ met INC∯ today."},
		{"Inc\tInc\nInc. today.", "Inc\tInc\nInc∯ today."},
		{"Call Dr. Dr. Jones at ext. 12.", "Call Dr∯ Dr∯ Jones at ext∯ 12."},
		{"“Café” — it’s in the U.S. today.", "“Café” — it’s in the U.S∯ today."},
		{"is iſ. here", "is iſ∯ here"},
	} {
		if got := a.SearchForAbbreviationsInString(tt.text); got != tt.want {
			t.Errorf("%q: got %q, want %q", tt.text, got, tt.want)
		}
	}
}

func TestLiteralAbbreviationPeriods(t *testing.T) {
	a := NewAbbreviationReplacer(processor.Standard())
	got := a.SearchForAbbreviationsInString("Try e.g. this egg. Then E)G. and egg. again.")
	if want := "Try e.g∯ this egg. Then E)G. and egg. again."; got != want {
		t.Errorf("got %q, want %q", got, want)
	}
}

func BenchmarkSearchForAbbreviationsInString(b *testing.B) {
	a := NewAbbreviationReplacer(processor.Standard())
	for _, tc := range []struct{ name, line string }{
		{"ASCII", "The park is in town. Dr. Jones is on the path by the lake. "},
		{"Unicode", "The café is in town. Dr. Jones is on the path — it’s “nearby”. "},
	} {
		b.Run(tc.name, func(b *testing.B) {
			text := strings.Repeat(tc.line, 600)
			b.SetBytes(int64(len(text)))
			b.ReportAllocs()
			b.ResetTimer()
			for i := 0; i < b.N; i++ {
				a.SearchForAbbreviationsInString(text)
			}
		})
	}
}
