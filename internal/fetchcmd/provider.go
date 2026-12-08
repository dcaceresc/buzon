package fetchcmd

import (
	"github.com/dcaceresc/buzon/backend"
	"github.com/dcaceresc/buzon/config"
)

// ProviderResolver resolves a backend provider for a given account.
// It is the caller's responsibility (e.g. mainModel) to look up the
// cached or live provider and to handle any locking needed.
type ProviderResolver func(*config.Account) backend.Provider
