# Install Buzón

[Documentation](index.md) · [Español](../installation.md)

## Install with Go

Use the version in [go.mod](../../../go.mod). Buzón builds with CGO.

| Platform | Build prerequisites |
| --- | --- |
| Linux | A C compiler, `pkg-config`, and the PC/SC development headers (`libpcsclite-dev` on Debian and Ubuntu, `pcsclite` on Arch). |
| macOS | Xcode Command Line Tools (`xcode-select --install`). |
| Windows | A C compiler available on `PATH` that supports CGO, such as MinGW-w64 GCC. |

Enable CGO if your Go environment disables it, then install and check the version.

```sh
go install github.com/dcaceresc/buzon@latest
buzon --version
```

If the command is missing, add the directory shown by `go env GOBIN` to your `PATH`. If it is empty, use the `bin` directory under `go env GOPATH`. To install a specific release, replace `@latest` with its tag, for example `@v0.1.0`.

## Download a binary

Download the archive for your OS and architecture from [GitHub Releases](https://github.com/dcaceresc/buzon/releases). Extract it and put `buzon` or `buzon.exe` in a directory on your `PATH`. The release includes SHA-256 checksums. On Linux, the binary uses the system PC/SC runtime for hardware tokens.

## Update

Run `buzon update` to download and verify the latest stable binary from GitHub Releases. If you use `go install` to keep a locally compiled binary, rerun that installation command instead.

Open **Settings** on first launch to add an account. See [Usage and shortcuts](usage.md).
