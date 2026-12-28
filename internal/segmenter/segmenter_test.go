package segmenter

import (
	"reflect"
	"strings"
	"testing"
)

func TestSentenceByteSpans(t *testing.T) {
	sg := new(Segmenter)
	for _, tc := range []struct {
		name, text string
		sentences  []string
		want       []TextSpan
	}{
		{"repeated with whitespace", "Go.\r\nGo.\t\fGo.", []string{"Go.", "Go.", "Go."},
			[]TextSpan{{0, 5, "Go."}, {5, 10, "Go."}, {10, 13, "Go."}}},
		{"UTF-8 and skipped text", "é.\u00a0$3. 😀", []string{"é.", "missing", "$3.", "😀"},
			[]TextSpan{{0, 3, "é."}, {5, 9, "$3."}, {9, 13, "😀"}}},
		{"overlap with prior span", "ababa", []string{"ab", "aba"},
			[]TextSpan{{0, 2, "ab"}, {0, 3, "aba"}}},
		{"non-overlapping regex matches", "aaaaa", []string{"aa", "aa", "aa"},
			[]TextSpan{{0, 2, "aa"}, {2, 4, "aa"}}},
		{"empty and literal metacharacters", "  [x]+?", []string{"", "[x]+?"},
			[]TextSpan{{0, 2, ""}, {2, 7, "[x]+?"}}},
		{"ordinary sentences around invalid byte", "Hi. \xff Go. Go.", []string{"Hi.", "Go.", "Go."},
			[]TextSpan{{0, 4, "Hi."}, {6, 10, "Go."}, {10, 13, "Go."}}},
		{"literal and malformed replacements", "\xfe �.", []string{"�", "�."},
			[]TextSpan{{0, 2, "�"}, {2, 6, "�."}}},
		{"malformed sentence", "a\xff\xfe. Go.", []string{"a\xff\xfe.", "Go."},
			[]TextSpan{{0, 5, "a\xff\xfe."}, {5, 8, "Go."}}},
		{"invalid source byte", "\xff. ", []string{"�."}, []TextSpan{{0, 3, "�."}}},
	} {
		t.Run(tc.name, func(t *testing.T) {
			if got := sg.sentencesWithCharSpans(tc.sentences, tc.text); !reflect.DeepEqual(got, tc.want) {
				t.Fatalf("got %#v, want %#v", got, tc.want)
			}
		})
	}
}

func BenchmarkRepeatedSentenceSpans(b *testing.B) {
	const sentence = "The train arrived on time."
	sentences := make([]string, 1000)
	for i := range sentences {
		sentences[i] = sentence
	}
	text := strings.Repeat(sentence+" ", len(sentences))
	sg := new(Segmenter)
	for _, tc := range []struct{ name, text string }{
		{"plain", text},
		{"invalidByte", "\xff" + text},
	} {
		b.Run(tc.name, func(b *testing.B) {
			b.ReportAllocs()
			for i := 0; i < b.N; i++ {
				sg.sentencesWithCharSpans(sentences, tc.text)
			}
		})
	}
}
