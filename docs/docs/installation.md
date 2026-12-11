# Instalar Buzón

[Documentación](index.md) · [English](en/installation.md)

<a id="install-with-go"></a>

## Instalar con Go

Usa la versión de Go indicada en [go.mod](../../go.mod). Buzón usa CGO, por lo que necesita un compilador C.

- **Debian y Ubuntu**: instala `build-essential`, `pkg-config` y `libpcsclite-dev`.
- **Fedora**: instala `gcc`, `pkgconf-pkg-config` y `pcsc-lite-devel`.
- **Arch Linux**: instala `base-devel`, `pkgconf` y `pcsclite`.
- **macOS**: instala las herramientas de línea de comandos de Xcode con `xcode-select --install`.
- **Windows**: instala un compilador GCC compatible con CGO, como el de MinGW-w64, y agrégalo al `PATH`.

```sh
go install github.com/dcaceresc/buzon@latest
buzon --version
```

Si no encuentras el ejecutable, agrega al `PATH` el directorio que devuelve `go env GOBIN`. Si está vacío, usa `bin` dentro de `go env GOPATH`. Para instalar una versión específica, sustituye `@latest` por su etiqueta, por ejemplo `@v0.1.0`.

<a id="download-a-binary"></a>

## Descargar un binario

Descarga el archivo para tu sistema y arquitectura desde [GitHub Releases](https://github.com/dcaceresc/buzon/releases). Extráelo y coloca `buzon` o `buzon.exe` en un directorio del `PATH`. La publicación incluye sumas SHA-256. En Linux, el binario usa PC/SC para acceder a llaves de hardware.

<a id="update"></a>

## Actualizar

```sh
buzon update
buzon --version
```

El actualizador descarga la última versión estable, verifica la suma SHA-256 y sustituye el ejecutable en uso.

Si prefieres conservar un binario compilado localmente, vuelve a ejecutar `go install github.com/dcaceresc/buzon@latest`.
