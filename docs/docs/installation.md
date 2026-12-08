---
title: Installation Guide
sidebar_position: 2
---

# Install Mailrail

Build from the fork with the Go version listed in its [module file](https://github.com/dcaceresc/mailrail/blob/master/go.mod). On Linux, install the PC/SC development headers if you build with CGO and want smart card support.

```sh
git clone https://github.com/dcaceresc/mailrail.git
cd mailrail
go build -o mailrail .
./mailrail
```

On Windows, build with `go build -o mailrail.exe .` and run `./mailrail.exe`.

When a packaged build is available, find it on the [Mailrail Releases page](https://github.com/dcaceresc/mailrail/releases). After launching, open **Settings** to add your first account.
