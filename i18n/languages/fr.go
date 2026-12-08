package languages

import (
	"github.com/dcaceresc/mailrail/i18n"
	"golang.org/x/text/language"
)

func init() {
	i18n.RegisterLanguage(&i18n.Locale{
		Tag:        language.French,
		Code:       "fr",
		Name:       "French",
		NativeName: "Français",
		Direction:  "ltr",
		PluralFunc: i18n.FrenchPlural,
	})
}
