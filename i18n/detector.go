package i18n

import (
	"strings"

	"github.com/dcaceresc/buzon/config"
)

// DetectLanguage applies the saved interface preference or the app default.
func DetectLanguage(cfg *config.Config) string {
	if cfg == nil {
		return config.DefaultLanguage
	}
	return normalizeLanguageCode(cfg.GetLanguage())
}

// normalizeLanguageCode converts various language code formats to a standard form.
// Examples:
//   - "en_US.UTF-8" -> "en"
//   - "en-US" -> "en"
//   - "pt_BR" -> "pt"
func normalizeLanguageCode(code string) string {
	if code == "" {
		return ""
	}

	// Remove encoding (e.g., ".UTF-8")
	if idx := strings.Index(code, "."); idx != -1 {
		code = code[:idx]
	}

	// Replace underscore with hyphen
	code = strings.ReplaceAll(code, "_", "-")

	// Split on hyphen and take base language
	parts := strings.Split(code, "-")
	if len(parts) > 0 {
		base := strings.ToLower(parts[0])

		// Validate it's a known language
		if HasLanguage(base) {
			return base
		}
	}

	return code
}
