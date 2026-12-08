package emailactions

import (
	"testing"

	"github.com/dcaceresc/mailrail/internal/testhome"
)

// TestMain keeps the tests away from the developer's real mailrail config and
// caches.
func TestMain(m *testing.M) {
	testhome.Main(m)
}
