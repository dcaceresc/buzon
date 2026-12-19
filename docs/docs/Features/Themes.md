# Temas

[Documentación](../index.md) · [English](../en/Features/Themes.md)

Ve a **Configuración → Tema**, recorre las opciones para ver la vista previa y pulsa `Enter` para aplicar una. El ajuste se guarda en `config.json`.

![Selector de temas](../assets/features/theme_settings.png)

Buzón incluye **Buzón**, **Native**, **Rose**, **Lavender**, **Ocean**, **Peach**, **Catppuccin Mocha** y **Dracula**. Native usa el color de acento del sistema en macOS.

## Crear un tema

Guarda un archivo JSON en `~/.config/buzon/themes/`. Los colores aceptan valores hexadecimales o códigos ANSI de 256 colores.

```json
{
  "name": "Violeta",
  "accent": "#BD93F9",
  "accent_dark": "#6272A4",
  "accent_text": "#F8F8F2",
  "secondary": "#6272A4",
  "subtle_text": "#6272A4",
  "muted_text": "#6272A4",
  "dim_text": "#F8F8F2",
  "danger": "#FF5555",
  "warning": "#FFB86C",
  "tip": "#F1FA8C",
  "link": "#8BE9FD",
  "directory": "#BD93F9",
  "contrast": "#282A36"
}
```

- `accent` resalta el foco, el cursor de lista y los mensajes sin leer. `accent_dark` forma parte del degradado del logo y de los bloques de código.
- `accent_text` y `contrast` controlan el texto sobre colores de acento. `secondary` controla ayudas, citas y separadores.
- `subtle_text` se usa para puntuación en código, `muted_text` en correo leído y `dim_text` en campos sin foco.
- `danger` y `warning` identifican errores y avisos. `link` colorea enlaces y `directory` distingue carpetas.
- `border`, `selection_bg` y `hover_bg` son opcionales. Si faltan, Buzón los deriva del tema y del fondo de la terminal.
