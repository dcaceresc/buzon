# Parches de Git por correo

[Documentación](../index.md) · [English](../en/for-developers/patch-email.md)

Buzón lee y envía correos producidos por `git format-patch`. El lector destaca el diff de los mensajes que contienen un parche.

| Acción | Interfaz | CLI |
| --- | --- | --- |
| Enviar un parche | `P` desde el lector | `buzon send-patch` |
| Aplicar un parche recibido | `p` desde el mensaje del parche | `buzon apply` |
| Ver el diff | El lector lo muestra al detectar el parche | — |
| Previsualizar antes de enviar | `Ctrl+P` en el formulario de envío | — |

## Recibir y aplicar

El lector busca diferencias `diff --git` en texto plano. Etiquetas de asunto como `[PATCH]`, `[RFC PATCH]` y `[PATCH v2 1/3]` aportan metadatos. Se muestran archivos, hunks y números de línea con los colores del tema.

Pulsa `p`, selecciona el repositorio y revisa el resultado antes de confirmar el commit. Para verificar sin aplicar, usa:

```sh
buzon apply --check cambio.patch --repo ~/proyectos/repositorio
```

La CLI aplica al árbol de trabajo sin mover `HEAD`. Admite series mbox con `--series` y aplicación inversa con `--reverse`. Consulta [las opciones de aplicación](../Features/CLI.md#buzon-apply).

## Enviar

Pulsa `P`, selecciona repositorio y rango, y completa los destinatarios. Buzón genera la serie con Git y la envía con la cuenta seleccionada. Desde la CLI:

```sh
buzon send-patch --to lista@example.org --range origin/main..HEAD --version 2
```

Si la identidad del autor difiere de la cuenta que envía, Buzón conserva el autor del parche en su contenido. Consulta [las opciones de envío](../Features/CLI.md#buzon-send-patch).

## Implementación

`gitmail/gitmail.go` integra [go-mailpatch](https://github.com/floatpane/go-mailpatch) para leer correos y [go-patchapply](https://github.com/floatpane/go-patchapply) para aplicar diffs. `view/patch.go` detecta y prepara el contenido. `view/diffview/` dibuja el diff. `tui/patch_send.go` implementa el formulario. Las rutas de envío y aplicación se coordinan en `internal/send/` y `app/`.
