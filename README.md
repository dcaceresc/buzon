# Mailrail

<img src="assets/logo.png" width="96" height="96" alt="Mailrail">

[Read in English](README.en.md)

Mailrail es un cliente de correo para la terminal, desarrollado en Go con Bubble Tea. Es un fork de [Matcha](https://github.com/floatpane/matcha) con su propio comando y configuración. La primera función prevista es **Google Chat integrado en la terminal**, con avisos en segundo plano en los sistemas compatibles.

## Instalar

Usa la versión de Go indicada en [go.mod](go.mod) y un compilador C. En Linux también necesitas los encabezados PC/SC. Consulta la [guía de instalación](docs/docs/installation.md) para elegir los paquetes de tu sistema.

```sh
go install github.com/dcaceresc/mailrail@latest
mailrail --version
```

Si el comando no aparece, agrega el directorio que muestra `go env GOBIN` a tu `PATH`. Cuando esté vacío, usa la carpeta `bin` de `go env GOPATH`.

También puedes descargar el binario de tu sistema desde [GitHub Releases](https://github.com/dcaceresc/mailrail/releases). Actualiza con `mailrail update`.

## Leer y enviar correo

- Agrega una cuenta desde **Configuración** para leer, redactar y enviar correos.
- Ejecuta `./mailrail daemon start` para seguir sincronizando el correo con la interfaz cerrada. Usa `./mailrail daemon status` para comprobar el estado del servicio.
- Las notificaciones de escritorio para el correo están disponibles en Linux y macOS. En Linux, Mailrail usa `notify-send`.

Mailrail usa sus propios identificadores de configuración y credenciales. Configura tus cuentas al abrirlo por primera vez.

## Google Chat

Google Chat está previsto. El [plan de integración](docs/google-chat-plan.md) abarca la autorización de cuentas, las conversaciones, las respuestas y los avisos con la interfaz cerrada.

## Documentación y licencia

- [Uso y atajos](docs/docs/usage.md)
- [Configuración de cuentas](docs/docs/Configuration.md)
- [Desarrollo y contribuciones](CONTRIBUTING.md)
- [Licencia MIT y aviso de copyright original](LICENSE)
