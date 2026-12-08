package cli

import (
	_ "embed"
	"fmt"
	"io"
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"strings"

	"github.com/dcaceresc/mailrail/assets"
)

//go:embed macos_handler.swift
var macosHandlerSwift string

// SetupMailto registers mailrail as the default handler for mailto: links,
// printing progress to stdout.
func SetupMailto() error {
	return SetupMailtoTo(os.Stdout)
}

// SetupMailtoTo is SetupMailto with its progress output written to w. Use it
// (e.g. with io.Discard) while the TUI owns the terminal.
func SetupMailtoTo(w io.Writer) error {
	exe, err := os.Executable()
	if err != nil {
		return fmt.Errorf("could not find executable: %w", err)
	}
	exe, err = filepath.Abs(exe)
	if err != nil {
		return fmt.Errorf("could not resolve absolute path: %w", err)
	}

	switch runtime.GOOS {
	case "linux":
		return setupMailtoLinux(w, exe)
	case "darwin":
		return setupMailtoDarwin(w, exe)
	default:
		return fmt.Errorf("unsupported operating system: %s", runtime.GOOS)
	}
}

// SetupProtocolHandler registers mailrail as the handler for the mailrail: URL scheme
// (used for mailrail:install:<slug> deep links from the marketplace website),
// printing progress to stdout.
func SetupProtocolHandler() error {
	return SetupProtocolHandlerTo(os.Stdout)
}

// SetupProtocolHandlerTo is SetupProtocolHandler with its progress output
// written to w. Use it (e.g. with io.Discard) while the TUI owns the terminal.
func SetupProtocolHandlerTo(w io.Writer) error {
	exe, err := os.Executable()
	if err != nil {
		return fmt.Errorf("could not find executable: %w", err)
	}
	exe, err = filepath.Abs(exe)
	if err != nil {
		return fmt.Errorf("could not resolve absolute path: %w", err)
	}

	switch runtime.GOOS {
	case "linux":
		return setupProtocolLinux(w, exe)
	case "darwin":
		return setupProtocolDarwin(w, exe)
	default:
		return fmt.Errorf("unsupported operating system: %s", runtime.GOOS)
	}
}

func setupMailtoLinux(w io.Writer, exe string) error {
	desktopContent := fmt.Sprintf(`[Desktop Entry]
Name=Mailrail Email
Comment=Terminal-based email client
Exec=%s %%u
Terminal=true
Type=Application
Icon=mailrail
Categories=Network;Email;
MimeType=x-scheme-handler/mailto;
`, exe)

	home, err := os.UserHomeDir()
	if err != nil {
		return err
	}

	iconsDir := filepath.Join(home, ".local", "share", "icons", "hicolor", "512x512", "apps")
	if err := os.MkdirAll(iconsDir, 0750); err == nil {
		iconFile := filepath.Join(iconsDir, "mailrail.png")
		_ = os.WriteFile(iconFile, assets.Logo, 0644)
		_ = exec.Command("gtk-update-icon-cache", filepath.Join(home, ".local", "share", "icons", "hicolor")).Run() //nolint:noctx
	}

	appsDir := filepath.Join(home, ".local", "share", "applications")
	if err := os.MkdirAll(appsDir, 0750); err != nil {
		return err
	}

	desktopFile := filepath.Join(appsDir, "mailrail.desktop")
	if err := os.WriteFile(desktopFile, []byte(desktopContent), 0644); err != nil {
		return err
	}

	// Update desktop database (ignore error if command doesn't exist)
	_ = exec.Command("update-desktop-database", appsDir).Run() //nolint:noctx

	// Try to set xdg-mime default
	cmd := exec.Command("xdg-mime", "default", "mailrail.desktop", "x-scheme-handler/mailto") //nolint:noctx
	if err := cmd.Run(); err != nil {
		return fmt.Errorf("failed to run xdg-mime: %w", err)
	}

	_, _ = fmt.Fprintf(w, "Successfully registered %s as default mail handler on Linux\n", exe)
	return nil
}

func setupMailtoDarwin(w io.Writer, exe string) error {
	// For macOS, we need to create a tiny AppleScript/Swift app bundle to handle the URL event,
	// because standard terminal programs can't easily register as URL handlers without an app bundle.

	home, err := os.UserHomeDir()
	if err != nil {
		return err
	}

	appDir := filepath.Join(home, "Applications", "MailrailMail.app")
	// Cleanup old version to avoid conflicts
	os.RemoveAll(appDir) //nolint:errcheck,gosec

	contentsDir := filepath.Join(appDir, "Contents")
	macosDir := filepath.Join(contentsDir, "MacOS")
	resourcesDir := filepath.Join(contentsDir, "Resources")

	if err := os.MkdirAll(macosDir, 0750); err != nil {
		return err
	}
	if err := os.MkdirAll(resourcesDir, 0750); err != nil {
		return err
	}

	// Generate .icns from embedded logo
	tmpLogo := filepath.Join(os.TempDir(), "mailrail_logo.png")
	if err := os.WriteFile(tmpLogo, assets.Logo, 0644); err == nil {
		icnsPath := filepath.Join(resourcesDir, "MailrailMail.icns")
		_ = exec.Command("sips", "-s", "format", "icns", tmpLogo, "--out", icnsPath).Run() //nolint:noctx
		os.Remove(tmpLogo)                                                                 //nolint:errcheck,gosec
	}

	infoPlist := `<?xml version="1.0" encoding="UTF-8"?>
<!DOCTYPE plist PUBLIC "-//Apple//DTD PLIST 1.0//EN" "http://www.apple.com/DTDs/PropertyList-1.0.dtd">
<plist version="1.0">
<dict>
	<key>CFBundleExecutable</key>
	<string>MailrailMail</string>
	<key>CFBundleIconFile</key>
	<string>MailrailMail.icns</string>
	<key>CFBundleIdentifier</key>
	<string>io.github.dcaceresc.mailrail.mailto-handler</string>
	<key>CFBundleName</key>
	<string>MailrailMail</string>
	<key>CFBundlePackageType</key>
	<string>APPL</string>
	<key>CFBundleShortVersionString</key>
	<string>1.1</string>
	<key>CFBundleVersion</key>
	<string>1</string>
	<key>LSUIElement</key>
	<true/>
	<key>CFBundleURLTypes</key>
	<array>
		<dict>
			<key>CFBundleURLName</key>
			<string>Email Address</string>
			<key>CFBundleURLSchemes</key>
			<array>
				<string>mailto</string>
			</array>
			<key>LSHandlerRank</key>
			<string>Owner</string>
		</dict>
	</array>
</dict>
</plist>
`
	if err := os.WriteFile(filepath.Join(contentsDir, "Info.plist"), []byte(infoPlist), 0644); err != nil {
		return err
	}

	// Swift source code to handle URL event and launch Terminal.app running mailrail
	swiftCode := strings.ReplaceAll(macosHandlerSwift, "{{MAILRAIL_PATH}}", exe)

	tmpSwiftFile := filepath.Join(os.TempDir(), "mailrail_handler.swift")
	if err := os.WriteFile(tmpSwiftFile, []byte(swiftCode), 0644); err != nil {
		return err
	}
	defer os.Remove(tmpSwiftFile) //nolint:errcheck

	exeDest := filepath.Join(macosDir, "MailrailMail")

	// Compile the Swift file
	cmd := exec.Command("swiftc", "-O", tmpSwiftFile, "-o", exeDest) //nolint:noctx
	if err := cmd.Run(); err != nil {
		return fmt.Errorf("failed to compile Swift handler app: %w", err)
	}

	// Register the application
	lsregister := "/System/Library/Frameworks/CoreServices.framework/Versions/A/Frameworks/LaunchServices.framework/Versions/A/Support/lsregister"
	_ = exec.Command(lsregister, "-f", appDir).Run() //nolint:noctx

	// Set as default handler
	// macOS does not provide a straightforward CLI to change default handler without 3rd party tools (like duti).
	// We'll instruct the user on how to do it or try our best.
	// Actually, starting from macOS 12, there's no native Apple command for it. But registering it usually makes it show up in Apple Mail -> Preferences -> Default email reader.

	_, _ = fmt.Fprintf(w, "Successfully created %s.\n", appDir)
	_, _ = fmt.Fprintln(w, "To complete the setup on macOS:")
	_, _ = fmt.Fprintln(w, "1. Open Apple Mail.")
	_, _ = fmt.Fprintln(w, "2. Go to Mail -> Settings (or Preferences) -> General.")
	_, _ = fmt.Fprintln(w, "3. Select 'MailrailMail.app' from the 'Default email reader' dropdown.")

	return nil
}

func setupProtocolLinux(w io.Writer, exe string) error {
	desktopContent := fmt.Sprintf(`[Desktop Entry]
Name=Mailrail
Comment=Terminal-based email client
Exec=%s %%u
Terminal=true
Type=Application
Icon=mailrail
Categories=Network;Email;
MimeType=x-scheme-handler/mailrail;
`, exe)

	home, err := os.UserHomeDir()
	if err != nil {
		return err
	}

	appsDir := filepath.Join(home, ".local", "share", "applications")
	if err := os.MkdirAll(appsDir, 0750); err != nil {
		return err
	}

	desktopFile := filepath.Join(appsDir, "mailrail-protocol.desktop")
	if err := os.WriteFile(desktopFile, []byte(desktopContent), 0644); err != nil {
		return err
	}

	_ = exec.Command("update-desktop-database", appsDir).Run() //nolint:noctx

	cmd := exec.Command("xdg-mime", "default", "mailrail-protocol.desktop", "x-scheme-handler/mailrail") //nolint:noctx
	if err := cmd.Run(); err != nil {
		return fmt.Errorf("failed to run xdg-mime: %w", err)
	}

	_, _ = fmt.Fprintf(w, "Successfully registered %s as handler for mailrail: URLs\n", exe)
	return nil
}

func setupProtocolDarwin(w io.Writer, exe string) error {
	home, err := os.UserHomeDir()
	if err != nil {
		return err
	}

	appDir := filepath.Join(home, "Applications", "MailrailProtocol.app")
	os.RemoveAll(appDir) //nolint:errcheck,gosec

	contentsDir := filepath.Join(appDir, "Contents")
	macosDir := filepath.Join(contentsDir, "MacOS")
	resourcesDir := filepath.Join(contentsDir, "Resources")

	if err := os.MkdirAll(macosDir, 0750); err != nil {
		return err
	}
	if err := os.MkdirAll(resourcesDir, 0750); err != nil {
		return err
	}

	tmpLogo := filepath.Join(os.TempDir(), "mailrail_logo_protocol.png")
	if err := os.WriteFile(tmpLogo, assets.Logo, 0644); err == nil {
		icnsPath := filepath.Join(resourcesDir, "MailrailProtocol.icns")
		_ = exec.Command("sips", "-s", "format", "icns", tmpLogo, "--out", icnsPath).Run() //nolint:noctx
		os.Remove(tmpLogo)                                                                 //nolint:errcheck,gosec
	}

	infoPlist := `<?xml version="1.0" encoding="UTF-8"?>
<!DOCTYPE plist PUBLIC "-//Apple//DTD PLIST 1.0//EN" "http://www.apple.com/DTDs/PropertyList-1.0.dtd">
<plist version="1.0">
<dict>
	<key>CFBundleExecutable</key>
	<string>MailrailProtocol</string>
	<key>CFBundleIconFile</key>
	<string>MailrailProtocol.icns</string>
	<key>CFBundleIdentifier</key>
	<string>io.github.dcaceresc.mailrail.protocol-handler</string>
	<key>CFBundleName</key>
	<string>MailrailProtocol</string>
	<key>CFBundlePackageType</key>
	<string>APPL</string>
	<key>CFBundleShortVersionString</key>
	<string>1.0</string>
	<key>CFBundleVersion</key>
	<string>1</string>
	<key>LSUIElement</key>
	<true/>
	<key>CFBundleURLTypes</key>
	<array>
		<dict>
			<key>CFBundleURLName</key>
			<string>Mailrail Protocol</string>
			<key>CFBundleURLSchemes</key>
			<array>
				<string>mailrail</string>
			</array>
			<key>LSHandlerRank</key>
			<string>Owner</string>
		</dict>
	</array>
</dict>
</plist>`
	if err := os.WriteFile(filepath.Join(contentsDir, "Info.plist"), []byte(infoPlist), 0644); err != nil {
		return err
	}

	swiftCode := strings.ReplaceAll(macosHandlerSwift, "{{MAILRAIL_PATH}}", exe)

	tmpSwiftFile := filepath.Join(os.TempDir(), "mailrail_protocol_handler.swift")
	if err := os.WriteFile(tmpSwiftFile, []byte(swiftCode), 0644); err != nil {
		return err
	}
	defer os.Remove(tmpSwiftFile) //nolint:errcheck

	exeDest := filepath.Join(macosDir, "MailrailProtocol")

	cmd := exec.Command("swiftc", "-O", tmpSwiftFile, "-o", exeDest) //nolint:noctx
	if err := cmd.Run(); err != nil {
		return fmt.Errorf("failed to compile Swift handler app: %w", err)
	}

	lsregister := "/System/Library/Frameworks/CoreServices.framework/Versions/A/Frameworks/LaunchServices.framework/Versions/A/Support/lsregister"
	_ = exec.Command(lsregister, "-f", appDir).Run() //nolint:noctx

	_, _ = fmt.Fprintf(w, "Successfully registered mailrail: protocol handler at %s\n", appDir)
	return nil
}
