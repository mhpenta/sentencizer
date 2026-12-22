package lang_test

import (
	"testing"

	"github.com/sentencizer/sentencizer"
)

func TestEnglishListMarkersAfterApostrophes(t *testing.T) {
	text := "We closed in August. We compared sales with the market's. We didn't."
	want := []string{"We closed in August.", "We compared sales with the market's.", "We didn't."}
	assertSegments(t, sentencizer.NewSegmenter("en").Segment(text), want)
}
