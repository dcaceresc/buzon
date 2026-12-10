# Buzón

<p align="center">
  <img src="assets/banner.png" alt="Buzón. A postal box with a letter slot.">
</p>

[Leer en español](README.md)

Buzón is a terminal email client built in Go with Bubble Tea. It is a fork of [Matcha](https://github.com/floatpane/matcha) with its own command and settings. Its first planned feature is **Google Chat inside the terminal interface**, with background notifications for supported desktops.

## Install

Use the Go version in [go.mod](go.mod) and a C compiler. On Linux, you also need the PC/SC headers. See the [installation guide](docs/docs/installation.md) for platform prerequisites.

```sh
go install github.com/dcaceresc/buzon@latest
buzon --version
```

If the command is missing, add the directory shown by `go env GOBIN` to your `PATH`. If that value is empty, use the `bin` directory under `go env GOPATH`.

You can also download a binary for your platform from [GitHub Releases](https://github.com/dcaceresc/buzon/releases). Run `buzon update` to update it.

## Email workflow

- Add an account from **Settings** to read, compose and send email.
- Run `./buzon daemon start` to keep mail syncing when the terminal interface is closed. Use `./buzon daemon status` to check the service.
- Desktop mail notifications are available on Linux and macOS. On Linux, the notifier uses `notify-send`.

Buzón uses its own configuration and credential identifiers. Set up your accounts in Buzón on first launch.

## Notification sounds

Buzón plays a sound for new mail, including when the interface is closed and the daemon is still running. Google Chat alerts you to new messages while the interface is open. On Linux, install `pw-play` (PipeWire) or `paplay` (PulseAudio). Use `disable_notifications` to silence external alerts.

When you open Buzón inside Herdr 0.6.9 or later, it uses the session's `done` sound. In Herdr's configuration, choose `herdr`, `terminal`, or `system` for `[ui.toast] delivery` and turn on `[ui.sound] enabled` to hear it.

## Google Chat

Google Chat is planned. The [integration plan](docs/google-chat-plan.md) covers account authorization, conversations, replies and notifications while the interface is closed.

## Documentation and license

- [Usage and shortcuts](docs/docs/usage.md)
- [Account configuration](docs/docs/Configuration.md)
- [Developing and contributing](CONTRIBUTING.md)
- [MIT license and original copyright notice](LICENSE)
