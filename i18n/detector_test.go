package i18n_test

import (
	"testing"

	"github.com/dcaceresc/buzon/config"
	"github.com/dcaceresc/buzon/i18n"
	_ "github.com/dcaceresc/buzon/i18n/languages"
)

func TestDefaultInterfaceLanguage(t *testing.T) {
	t.Setenv("LANG", "en_US.UTF-8")
	for _, tc := range []struct {
		name string
		cfg  *config.Config
		want string
	}{
		{"before loading the settings", nil, "es"},
		{"fresh profile", &config.Config{}, "es"},
		{"saved language", &config.Config{Language: "en_US.UTF-8"}, "en"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			if got := i18n.DetectLanguage(tc.cfg); got != tc.want {
				t.Fatalf("language = %q, want %q", got, tc.want)
			}
		})
	}

	manager := i18n.GetManager()
	if got := manager.GetLanguage(); got != "es" {
		t.Fatalf("startup language = %q, want es", got)
	}
	if got := manager.T("choice.settings"); got != "Configuración" {
		t.Fatalf("startup settings label = %q, want Configuración", got)
	}
}
