package config

import (
	"os"
	"path/filepath"
	"runtime"
	"testing"

	"github.com/dcaceresc/buzon/internal/testhome"
)

// xdgHonoured reports whether this platform reads XDG_CONFIG_HOME. macOS
// and Windows keep ~/.config/buzon whatever it is set to.
func xdgHonoured() bool {
	return runtime.GOOS != "windows" && runtime.GOOS != "darwin"
}

// TestConfigDirUsesXDGConfigHome checks that an absolute XDG_CONFIG_HOME
// moves the config directory, and with it config.json, to
// $XDG_CONFIG_HOME/buzon on Linux, while macOS and Windows keep
// ~/.config/buzon.
func TestConfigDirUsesXDGConfigHome(t *testing.T) {
	home := t.TempDir()
	xdg := t.TempDir()
	testhome.Use(t, home)
	t.Setenv("XDG_CONFIG_HOME", xdg)

	want := filepath.Join(home, ".config", "buzon")
	if xdgHonoured() {
		want = filepath.Join(xdg, "buzon")
	}
	got, err := GetConfigDir()
	if err != nil {
		t.Fatal(err)
	}
	if got != want {
		t.Errorf("GetConfigDir() = %q, want %q", got, want)
	}
	file, err := configFile()
	if err != nil {
		t.Fatal(err)
	}
	if file != filepath.Join(want, "config.json") {
		t.Errorf("configFile() = %q, want it in %q", file, want)
	}
}

// TestConfigDirDefaultsToDotConfig checks the fallback: with XDG_CONFIG_HOME
// unset, or set to a relative path (which the XDG spec says to ignore), the
// config directory is ~/.config/buzon.
func TestConfigDirDefaultsToDotConfig(t *testing.T) {
	for name, value := range map[string]string{"unset": "", "relative": filepath.Join("relative", "config")} {
		t.Run(name, func(t *testing.T) {
			home := t.TempDir()
			testhome.Use(t, home)
			t.Setenv("XDG_CONFIG_HOME", value)

			got, err := GetConfigDir()
			if err != nil {
				t.Fatal(err)
			}
			if want := filepath.Join(home, ".config", "buzon"); got != want {
				t.Errorf("GetConfigDir() = %q, want %q", got, want)
			}
		})
	}
}

// TestConfigDirKeepsExistingDotConfig checks that an installation that
// already keeps its config in ~/.config/buzon is not orphaned when
// XDG_CONFIG_HOME points elsewhere and has no buzon directory yet, and that
// $XDG_CONFIG_HOME/buzon wins once it exists.
func TestConfigDirKeepsExistingDotConfig(t *testing.T) {
	if !xdgHonoured() {
		t.Skip("XDG_CONFIG_HOME is not read on " + runtime.GOOS)
	}
	home := t.TempDir()
	xdg := t.TempDir()
	testhome.Use(t, home)
	t.Setenv("XDG_CONFIG_HOME", xdg)

	legacy := filepath.Join(home, ".config", "buzon")
	if err := os.MkdirAll(legacy, 0o700); err != nil {
		t.Fatal(err)
	}
	got, err := GetConfigDir()
	if err != nil {
		t.Fatal(err)
	}
	if got != legacy {
		t.Errorf("with only %q present, GetConfigDir() = %q, want it kept", legacy, got)
	}

	xdgDir := filepath.Join(xdg, "buzon")
	if err := os.MkdirAll(xdgDir, 0o700); err != nil {
		t.Fatal(err)
	}
	got, err = GetConfigDir()
	if err != nil {
		t.Fatal(err)
	}
	if got != xdgDir {
		t.Errorf("with %q present, GetConfigDir() = %q, want it", xdgDir, got)
	}
}
