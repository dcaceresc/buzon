# Mailrail

[Read in English](README.en.md)

Mailrail es un cliente de correo para la terminal, desarrollado en Go con Bubble Tea. Es un fork de [Matcha](https://github.com/floatpane/matcha) con su propio comando y configuración. La primera función prevista es **Google Chat integrado en la terminal**, con avisos en segundo plano en los sistemas compatibles.

## Compilar y ejecutar

Usa la versión de Go indicada en [go.mod](go.mod).

```sh
git clone https://github.com/dcaceresc/mailrail.git
cd mailrail
go build -o mailrail .
./mailrail
```

En Windows, compila con `go build -o mailrail.exe .` y ejecuta `./mailrail.exe`.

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
