package lang

import (
	"fmt"
	"regexp"
	"strings"

	"github.com/sentencizer/sentencizer/internal/processor"
)

func newRussian() *processor.Config {
	cfg := processor.Standard()
	cfg.Abbreviation.Abbreviations = []string{"y", "y.e", "а", "авт", "адм.-терр", "акад", "в", "вв", "вкз", "вост.-европ", "г", "гг", "гос", "гр", "д", "деп", "дисс", "дол", "долл", "ежедн", "ж", "жен", "з", "зап", "зап.-европ", "заруб", "и", "ин", "иностр", "инст", "к", "канд", "кв", "кг", "куб", "л", "л.h", "л.н", "м", "мин", "моск", "муж", "н", "нед", "о", "п", "пгт", "пер", "пп", "пр", "просп", "проф", "р", "руб", "с", "сек", "см", "спб", "стр", "т", "тел", "тов", "тт", "тыс", "у", "у.е", "ул", "ф", "ч"}
	cfg.Abbreviation.PrePositiveAbbreviations = nil
	cfg.Abbreviation.NumberAbbreviations = nil
	cfg.Abbreviation.ReplacePeriodOfAbbrFn = replacePeriodOfAbbrRu
	cfg.SentenceStarters = nil
	return cfg
}

func replacePeriodOfAbbrRu(text, abbr string) string {
	escaped := regexp.QuoteMeta(strings.TrimSpace(abbr))
	re := regexp.MustCompile(fmt.Sprintf(`((?:^|\s)%s)\.`, escaped))
	return re.ReplaceAllString(text, "$1∯")
}
