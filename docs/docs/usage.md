# Uso de Buzón

[Documentación](index.md) · [English](en/usage.md)

## Primer inicio

Buzón te pide la dirección de correo para identificar el proveedor. Consulta [cuentas de correo](Features/ACCOUNTS.md) para elegir el método de autenticación. Si tu proveedor no está en la lista, usa **Otro** o `F2` para configurar la cuenta manualmente.

## Atajos de teclado

Los atajos de esta guía son los predeterminados. La barra inferior muestra las acciones disponibles para la pantalla y la selección actuales. Para personalizarlos, consulta [Atajos configurables](Features/Keybinds.md).

### Menú principal

- `↑/↓` o `j/k` recorren las opciones.
- `Enter` abre la opción resaltada. También puedes usar el número visible junto a la opción.
- `Ctrl+C` cierra Buzón.

### Bandeja de entrada

| Tecla | Acción |
| --- | --- |
| `↑/↓` o `j/k` | Recorrer mensajes |
| `←/→` o `h/l` | Cambiar de pestaña de cuenta |
| `Enter` | Abrir el mensaje |
| `/` | Buscar en el correo |
| `f` | Filtrar la lista |
| `r` | Actualizar la bandeja |
| `[` y `]` | Mover el foco entre la lista y la vista dividida |
| `d` y `a` | Eliminar y archivar, respectivamente |
| `v` | Entrar al modo visual |
| `Esc` | Volver al menú principal |

<a id="visual-mode-multi-select"></a>

#### Modo visual y selección múltiple

Pulsa `v` para marcar el mensaje actual. Usa `↑/↓` o `j/k` para ampliar o reducir la selección. Pulsa `d` para eliminar, `a` para archivar o `m` para mover los mensajes seleccionados. `v` o `Esc` salen del modo visual.

La marca `✓` identifica los mensajes seleccionados y el contador `✓ N` aparece en el borde superior. La selección se limita a una cuenta y está disponible en la bandeja y en las carpetas, con la lista fuera del modo de búsqueda o filtro.

### Lector de correo

Usa `↑/↓` o `j/k` para desplazarte por el mensaje. `r` responde, `d` elimina y `a` archiva. `i` alterna la visualización de imágenes y `Esc` vuelve a la bandeja. Pulsa `Tab` para enfocar los adjuntos. Con el adjunto enfocado, `Enter` lo descarga y abre, y `Tab` o `Esc` devuelven el foco al texto.

### Redactor

- `Tab` y `Mayús+Tab` cambian de campo.
- `Enter` en **De** permite elegir cuenta y en **Adjuntar** abre el selector de archivos.
- `↑/↓` permite elegir entre sugerencias de contactos cuando escribes un destinatario.
- `Enter` sobre **Enviar** envía el correo. `Esc` abre el diálogo para salir o guardar el borrador.

## Comandos

El modo de comandos funciona sin abrir la interfaz.

```sh
buzon send --to cliente@example.com --subject "Hola" --body "Recibido"
buzon update
buzon --version
```

Para autorizar o renovar el acceso a una cuenta, consulta las guías de [Gmail](setup-guides/gmail.md) y [Outlook](setup-guides/outlook.md). La [referencia completa](Features/CLI.md) incluye correo, contactos, plugins, diccionarios y parches.
