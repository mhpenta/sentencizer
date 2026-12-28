package replacer

import (
	"bytes"
	"fmt"
	"regexp"
	"strings"
	"unicode"
	"unicode/utf8"

	"github.com/sentencizer/sentencizer/internal/processor"
)

type AbbreviationReplacer struct {
	cfg *processor.Config
}

func (a AbbreviationReplacer) Replace(text string) string {
	abbr := a.cfg.Abbreviation
	text = abbr.PossessiveAbbreviationRule.Apply(text)
	text = abbr.KommanditgesellschaftRule.Apply(text)
	text = abbr.SingleLetterAbbreviationRules.Apply(text)

	abbrHandledTextBuf := bytes.NewBuffer(nil)
	// split by \r without removing it.
	for i, line := range strings.Split(text, "\r") {
		if i > 0 {
			abbrHandledTextBuf.WriteString("\r")
		}
		s := a.SearchForAbbreviationsInString(line)
		abbrHandledTextBuf.WriteString(s)
	}
	text = abbrHandledTextBuf.String()
	text = a.ReplaceMultiPeriodAbbreviations(text)
	text = abbr.AmPmRules.Apply(text)
	text = a.ReplaceAbbreviationAsSentenceBoundary(text)
	return text
}

func (a AbbreviationReplacer) ReplaceAbbreviationAsSentenceBoundary(text string) string {
	var ss []string
	for _, s := range a.cfg.SentenceStarters {
		ss = append(ss, fmt.Sprintf(`(\s%s\s)`, s))
	}
	sentenceStarters := strings.Join(ss, "|")
	re := regexp.MustCompile(fmt.Sprintf(`(U∯S|U\.S|U∯K|E∯U|E\.U|U∯S∯A|U\.S\.A|I|i\.v|I\.V)∯(%s)`, sentenceStarters))
	text = re.ReplaceAllString(text, "$1.$2")
	return text
}

func (a AbbreviationReplacer) ReplaceMultiPeriodAbbreviations(text string) string {
	mpaReplaceFn := func(match string) string {
		return strings.ReplaceAll(match, ".", "∯")
	}
	text = a.cfg.MultiPeriodAbbreviation.ReplaceAllStringFunc(text, mpaReplaceFn)
	return text
}

func (a AbbreviationReplacer) SearchForAbbreviationsInString(text string) string {
	lowered := strings.ToLower(text)
	// Unicode punctuation is safe here. Case-folding letters like ſ can
	// match an ASCII abbreviation even when its lowercase spelling differs.
	literalSafe := strings.IndexFunc(text, func(r rune) bool {
		return r >= utf8.RuneSelf && unicode.SimpleFold(r) != r
	}) < 0
	for _, abbr := range a.cfg.Abbreviation.Abbreviations {
		stripped := strings.TrimSpace(abbr)
		if !strings.Contains(lowered, stripped) {
			continue
		}

		escaped := regexp.QuoteMeta(stripped)
		// The replacement routines also trim leading spaces, even on a miss.
		if literalSafe && escaped == stripped && !strings.HasPrefix(text, " ") &&
			!strings.Contains(lowered, stripped+".") {
			continue
		}
		re := regexp.MustCompile(fmt.Sprintf(`(?i)(^|\s|\r|\n)%s`, stripped))
		matches := re.FindAllString(text, -1)
		if len(matches) == 0 {
			continue
		}

		reNextWord := regexp.MustCompile(fmt.Sprintf(`(?i)%s[ ](.{1})`, escaped))
		nextWordMatches := reNextWord.FindAllStringSubmatch(text, -1)
		// Each scan covers the whole line. A miss is reusable until an edit.
		unchanged := make(map[string]bool)
		for i, match := range matches {
			key := strings.TrimSpace(match)
			if unchanged[key] {
				continue
			}
			next, scanned := a.ScanForReplacements(text, key, i, nextWordMatches)
			if next != text {
				text = next
				unchanged = make(map[string]bool)
			} else if scanned {
				unchanged[key] = true
			}
		}
	}
	return text
}

// ScanForReplacements reports whether it scanned the line. An uppercase
// next word can skip one occurrence without ruling out a later match.
func (a AbbreviationReplacer) ScanForReplacements(text, abbr string, i int, nextWordMatches [][]string) (string, bool) {
	lower := strings.ToLower(abbr)
	if a.cfg.Abbreviation.IsPrePositive(lower) {
		return a.ReplacePrePositiveAbbr(text, abbr), true
	}
	if i < len(nextWordMatches) && len(nextWordMatches[i]) > 1 {
		char := nextWordMatches[i][1]
		if char != "" && strings.ToUpper(char) == char {
			return text, false
		}
	}
	if a.cfg.Abbreviation.IsNumber(lower) {
		return a.ReplacePreNumberAbbr(text, abbr), true
	}
	return a.ReplacePeriodOfAbbr(text, abbr), true
}

func (a AbbreviationReplacer) ReplacePrePositiveAbbr(text, abbr string) string {
	// prepend a space to avoid needing another regex for start of string
	text = " " + text
	stripped := strings.TrimSpace(abbr)
	re := regexp.MustCompile(fmt.Sprintf(`(?i)(\s%s)\.(\s|:\d+)`, stripped))
	text = re.ReplaceAllString(text, "$1∯$2")
	return strings.TrimLeft(text, " ")
}

func (a AbbreviationReplacer) ReplacePreNumberAbbr(text, abbr string) string {
	// prepend a space to avoid needing another regex for start of string
	text = " " + text
	stripped := strings.TrimSpace(abbr)
	re := regexp.MustCompile(fmt.Sprintf(`(?i)(\s%s)\.(\s\d|\s+\()`, stripped))
	text = re.ReplaceAllString(text, "$1∯$2")[1:]
	return strings.TrimLeft(text, " ")
}

func (a AbbreviationReplacer) ReplacePeriodOfAbbr(text, abbr string) string {
	if a.cfg.Abbreviation.ReplacePeriodOfAbbrFn != nil {
		return a.cfg.Abbreviation.ReplacePeriodOfAbbrFn(text, abbr)
	}
	// prepend a space to avoid needing another regex for start of string
	text = " " + text
	stripped := strings.TrimSpace(abbr)
	re := regexp.MustCompile(fmt.Sprintf(`(\s%s)\.((\.|\:|-|\?|,)|(\s([a-z]|I\s|I'm|I'll|\d|\()))`, stripped))
	text = re.ReplaceAllString(text, "$1∯$2")[1:]
	return strings.TrimLeft(text, " ")
}

func NewAbbreviationReplacer(cfg *processor.Config) AbbreviationReplacer {
	return AbbreviationReplacer{cfg: cfg}
}

var _ processor.AbbreviationReplacer = (*AbbreviationReplacer)(nil)
