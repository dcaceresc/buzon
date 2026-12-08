package cli

import (
	"io"
	"os"

	"github.com/dcaceresc/buzon/config"
	"github.com/dcaceresc/buzon/daemonclient"
)

// Package-level hookable variables for unit testing
var (
	configLoadConfig           = config.LoadConfig
	NewServiceFunc             = daemonclient.NewCLIClient
	Out              io.Writer = os.Stdout
	ErrOut           io.Writer = os.Stderr
)
