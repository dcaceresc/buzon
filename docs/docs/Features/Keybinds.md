# Atajos de teclado configurables

[Documentación](../index.md) · [English](../en/Features/Keybinds.md)

Los atajos se guardan en `~/.config/buzon/keybinds.json`, que se crea al iniciar Buzón. Edítalo y reinicia para aplicar los cambios.

## Valores predeterminados

| Área | Teclas principales |
| --- | --- |
| General | `Ctrl+C` para salir, `Esc` para volver, `j/k` para navegar, `Ctrl+K` para abrir la paleta y `x` para cerrar avisos |
| Bandeja | `v` selección visual, `T` conversaciones, `U` solo no leídos, `d` eliminar, `a` archivar, `r` actualizar, `/` buscar, `f` filtrar, `Enter` abrir, `h/l` cambiar pestaña |
| Lector | `r` responder, `Mayús+R` responder a todos, `f` reenviar, `i` mostrar imágenes, `I` cargar imágenes remotas, `Tab` adjuntos, `p/P` aplicar o enviar parches |
| Redactor | `Ctrl+E` editor externo, `Tab` y `Mayús+Tab` cambiar de campo, `Ctrl+N/P` recorrer sugerencias, `u` deshacer |
| Carpetas | `Tab` y `Mayús+Tab` recorrer carpetas, `m` mover, `[` enfocar lista, `]` enfocar vista previa |
| Borradores | `Enter` abrir, `d` eliminar |

Pulsa `U` en la bandeja o en una carpeta para alternar el filtro de no leídos de la cuenta actual. En el lector, abre **Exportar como…** en la paleta para guardar el correo. La opción **Texto plano** guarda el cuerpo legible en un archivo `.txt`.

## Personalizar

Usa nombres de tecla como `enter`, `tab`, `esc`, `up` y `down`. Escribe combinaciones como `ctrl+e` y `shift+tab`. Una letra sola distingue mayúsculas de minúsculas.

```json
{
  "global": { "command_palette": "ctrl+k" },
  "inbox": { "search": "ctrl+s", "visual_mode": "v" },
  "composer": {
    "spell_next": "down",
    "spell_prev": "up",
    "spell_accept": "enter"
  }
}
```

Las áreas del archivo son `global`, `inbox`, `email`, `composer`, `folder`, `drafts` y `chat`. La paleta lista las acciones disponibles en la pantalla actual. La barra de ayuda refleja los cambios y, con [el ratón habilitado](UI.md#mouse-support), los indicadores interactivos ejecutan el mismo atajo al hacer clic.

El texto que escribes en un campo tiene prioridad sobre los atajos de letras. Las combinaciones fijas del editor de texto o de la terminal se comportan según su propio contexto. Si dos acciones comparten una tecla en la misma área, revisa la advertencia de Buzón y ajusta alguna de ellas. Para volver a los valores predeterminados, guarda una copia del archivo y renómbralo antes de reiniciar.

## Sintaxis y conflictos

El archivo admite signos como `/`, `[` y `]`, caracteres de una sola tecla y modificadores `ctrl`, `alt` y `shift`. Usa la clave específica del área para cambiar solo un contexto. Por ejemplo, `email.reply` y `inbox.refresh` pueden usar `r` porque actúan en pantallas distintas.

Si cambias los atajos globales de navegación, las flechas siguen disponibles donde el componente las admite. Los campos de texto reciben primero las teclas de edición. Los atajos fijos de ciertos componentes se documentan en su barra inferior.

### Navegación al estilo Emacs

```json
{
  "global": { "nav_up": "ctrl+p", "nav_down": "ctrl+n" },
  "composer": { "next_field": "ctrl+j", "prev_field": "ctrl+k" }
}
```

Comprueba los conflictos con la paleta y el corrector después de cambiar los atajos. Puedes cambiar también las teclas de sugerencias para conservar el comportamiento esperado.

Para personalizar Chat, añade una sección `chat` con las claves `new_conversation`, `new_group`, `new_space`, `open_thread`, `quote`, `edit`, `react`, `reaction_people`, `mark_unread`, `attach`, `emoji`, `mention`, `send`. Chat comparte las teclas de Correo para responder, reenviar, borrar y abrir adjuntos. Si hay un conflicto en el mismo panel, prevalece el atajo compartido.
