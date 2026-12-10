# Buzón

<p align="center">
  <img src="assets/banner.png" alt="Buzón. Un buzón postal con una ranura para cartas.">
</p>

[Read in English](README.en.md)

Buzón es un cliente de correo para la terminal, desarrollado en Go con Bubble Tea. Es un fork de [Matcha](https://github.com/floatpane/matcha) con su propio comando y configuración. La primera función prevista es **Google Chat integrado en la terminal**, con avisos en segundo plano en los sistemas compatibles.

## Instalar

Usa la versión de Go indicada en [go.mod](go.mod) y un compilador C. En Linux también necesitas los encabezados PC/SC. Consulta la [guía de instalación](docs/docs/installation.md) para elegir los paquetes de tu sistema.

```sh
go install github.com/dcaceresc/buzon@latest
buzon --version
```

Si el comando no aparece, agrega el directorio que muestra `go env GOBIN` a tu `PATH`. Cuando esté vacío, usa la carpeta `bin` de `go env GOPATH`.

También puedes descargar el binario de tu sistema desde [GitHub Releases](https://github.com/dcaceresc/buzon/releases). Actualiza con `buzon update`.

## Leer y enviar correo

- Agrega una cuenta desde **Configuración** para leer, redactar y enviar correos.
- Ejecuta `./buzon daemon start` para seguir sincronizando el correo con la interfaz cerrada. Usa `./buzon daemon status` para comprobar el estado del servicio.
- Las notificaciones de escritorio para el correo están disponibles en Linux y macOS. En Linux, Buzón usa `notify-send`.

Buzón usa sus propios identificadores de configuración y credenciales. Configura tus cuentas al abrirlo por primera vez.

## Avisos sonoros

Buzón reproduce un sonido al recibir correo nuevo, incluso con la interfaz cerrada si el daemon sigue activo. Google Chat avisa de mensajes nuevos mientras la interfaz está abierta. En Linux, instala `pw-play` (PipeWire) o `paplay` (PulseAudio). Usa `disable_notifications` para silenciar los avisos externos.

Si abres Buzón dentro de Herdr 0.6.9 o posterior, usa el sonido `done` de esa sesión. En la configuración de Herdr, elige `herdr`, `terminal` o `system` en `[ui.toast] delivery` y habilita `[ui.sound] enabled` para oírlo.

## Google Chat

Google Chat está previsto. El [plan de integración](docs/google-chat-plan.md) abarca la autorización de cuentas, las conversaciones, las respuestas y los avisos con la interfaz cerrada.

## Documentación y licencia

- [Uso y atajos](docs/docs/usage.md)
- [Configuración de cuentas](docs/docs/Configuration.md)
- [Desarrollo y contribuciones](CONTRIBUTING.md)
- [Licencia MIT y aviso de copyright original](LICENSE)
