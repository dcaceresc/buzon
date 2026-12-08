# Mailrail

[Leer en español](README.md)

Mailrail is a terminal email client built in Go with Bubble Tea. It is a fork of [Matcha](https://github.com/floatpane/matcha) with its own command and settings. Its first planned feature is **Google Chat inside the terminal interface**, with background notifications for supported desktops.

## Build and launch

Use the Go version in [go.mod](go.mod). To build from this repository:

```sh
git clone https://github.com/dcaceresc/mailrail.git
cd mailrail
go build -o mailrail .
./mailrail
```

On Windows, build with `go build -o mailrail.exe .` and launch with `./mailrail.exe`.

## Email workflow

- Add an account from **Settings** to read, compose and send email.
- Run `./mailrail daemon start` to keep mail syncing when the terminal interface is closed. Use `./mailrail daemon status` to check the service.
- Desktop mail notifications are available on Linux and macOS. On Linux, the notifier uses `notify-send`.

Mailrail uses its own configuration and credential identifiers. Set up your accounts in Mailrail on first launch.

## Google Chat

Google Chat is planned. The [integration plan](docs/google-chat-plan.md) covers account authorization, conversations, replies and notifications while the interface is closed.

## Documentation and license

- [Usage and shortcuts](docs/docs/usage.md)
- [Account configuration](docs/docs/Configuration.md)
- [Developing and contributing](CONTRIBUTING.md)
- [MIT license and original copyright notice](LICENSE)
