package tui

import (
	"os"
	"testing"

	"github.com/dcaceresc/buzon/i18n"
	"github.com/dcaceresc/buzon/internal/testhome"
	"github.com/floatpane/termimage"
)

// TestMain handles image decoder workers spawned by remote image tests and
// keeps tests that save settings, drafts or caches away from the
// developer's real buzon config and caches.
func TestMain(m *testing.M) {
	termimage.MaybeRunWorker()
	// Tests provide their own terminal identity and multiplexer environment.
	for _, key := range []string{"TMUX", "TMUX_PANE", "TERM_PROGRAM"} {
		_ = os.Unsetenv(key)
	}
	// These UI assertions use English text.
	if err := i18n.Init("en"); err != nil {
		panic(err)
	}
	testhome.Main(m)
}
