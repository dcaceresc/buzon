# Servicio de correo en segundo plano

[Documentación](../index.md) · [English](../en/Features/DAEMON.md)

El daemon mantiene conexiones IMAP IDLE, sincroniza periódicamente las cuentas y puede enviar avisos cuando la interfaz está cerrada. La interfaz intenta conectarse por JSON-RPC a través de un socket local. Si el servicio no está disponible, se conecta al correo directamente.

## Comandos

```sh
buzon daemon start
buzon daemon status
buzon daemon stop
buzon daemon run
```

`status` muestra PID, tiempo activo y cuentas. `run` deja el proceso en primer plano para administrarlo con un gestor de servicios.

## Linux y systemd

Crea `~/.config/systemd/user/buzon-daemon.service` y ajusta la ruta al binario instalado.

```ini
[Unit]
Description=Servicio de correo de Buzón
After=network-online.target

[Service]
ExecStart=/usr/bin/buzon daemon run
Restart=on-failure
RestartSec=5

[Install]
WantedBy=default.target
```

```sh
systemctl --user enable --now buzon-daemon
```

## macOS y launchd

Crea el LaunchAgent `~/Library/LaunchAgents/io.github.dcaceresc.buzon.daemon.plist` y configura `ProgramArguments` con la ruta de `buzon`, `daemon` y `run` como elementos separados. Las claves `RunAtLoad` y `KeepAlive` permiten iniciar y mantener el servicio. Consulta el [ejemplo de LaunchAgent](../en/Features/DAEMON.md#launchd-macos).

| Sistema | Directorio del socket y del PID |
| --- | --- |
| Linux | `$XDG_RUNTIME_DIR/buzon/` |
| macOS | `~/Library/Caches/buzon/` |

Los archivos se llaman `daemon.sock` y `daemon.pid`. `daemonrpc/` define el protocolo, `daemon/` implementa el proceso y `daemonclient/` permite a la interfaz alternar entre servicio y modo directo.
