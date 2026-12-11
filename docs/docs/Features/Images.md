# Protocolos de imagen

[Documentación](../index.md) · [English](../en/Features/Images.md)

El lector admite imágenes incrustadas en correos HTML mediante CID, direcciones remotas y URI `data:`. Si la terminal no admite imágenes, muestra enlaces. En Linux, la decodificación usa un subproceso aislado mediante [termimage](https://github.com/floatpane/termimage).

| Protocolo | Terminales compatibles |
| --- | --- |
| Kitty Graphics Protocol | Kitty, Ghostty, WezTerm, Wayst y Konsole |
| Sixel | Foot, mlterm y Zellij. También puede habilitarse con `SIXEL=1` en terminales con `TERM` que contiene `xterm` |
| iTerm2 | iTerm2 y Warp |

Pulsa `i` para alternar las imágenes de un correo. Puedes deshabilitarlas de forma general desde **Configuración → General**.

<a id="remote-images"></a>

## Imágenes remotas

Buzón bloquea por defecto las imágenes que el correo solicita por Internet. Pulsa `I` o selecciona **Cargar imágenes remotas** en la paleta para cargar las del mensaje actual. Para cambiar el valor general, usa la opción del mismo nombre en **Configuración → General** o añade `"auto_load_remote_images": true` a la [configuración](../Configuration.md).

La carga remota puede avisar al remitente cuándo abriste el correo. Los mensajes cifrados con PGP o S/MIME requieren autorización manual mediante `I`. Si la visualización está desactivada, usa `i` primero. Las imágenes remotas solo se cargan en terminales capaces de mostrarlas.

## Diagnóstico

```sh
export DEBUG_IMAGE_PROTOCOL=1
export DEBUG_IMAGE_PROTOCOL_LOG=/tmp/buzon-images.log
buzon
```

Consulta el registro para ver el protocolo detectado y errores de renderizado.
