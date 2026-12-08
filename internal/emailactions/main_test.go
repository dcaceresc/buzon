package emailactions

import (
	"testing"

	"github.com/dcaceresc/buzon/internal/testhome"
)

// TestMain keeps the tests away from the developer's real buzon config and
// caches.
func TestMain(m *testing.M) {
	testhome.Main(m)
}
