# Corrector ortográfico

[Documentación](../index.md) · [English](../en/Features/Spellcheck.md)

El redactor subraya errores y muestra hasta cinco sugerencias cerca del cursor. Buzón carga una lista Hunspell `.dic` la primera vez que abres el redactor y descarga automáticamente el diccionario inglés si hace falta. Las palabras con caracteres que el diccionario activo no conoce se omiten.

## Diccionarios

Los diccionarios se guardan en `~/.config/buzon/dicts/<idioma>.dic`. Gestiona los archivos con el comando [`buzon dict`](CLI.md#buzon-dict):

```sh
buzon dict add es
buzon dict list
buzon dict remove fr
```

Cada redactor usa un diccionario a la vez. Si existe `en`, se elige primero. Consulta los identificadores en el [catálogo de diccionarios](https://github.com/wooorm/dictionaries/tree/main/dictionaries).

## Sugerencias y ajustes

| Tecla predeterminada | Acción | Clave de configuración |
| --- | --- | --- |
| `Ctrl+N` | Siguiente sugerencia | `composer.spell_next` |
| `Ctrl+P` | Sugerencia anterior | `composer.spell_prev` |
| `Tab` | Aceptar | `composer.spell_accept` |
| `Esc` | Cerrar | `composer.spell_dismiss` |

Las teclas de sugerencias actúan mientras el panel está abierto. Al salir de la palabra recuperan su función habitual. En **Configuración → General**, puedes desactivar el corrector con `disable_spellcheck` o solo las sugerencias con `disable_spell_suggestions`. Algunas terminales muestran un subrayado simple donde otras admiten el subrayado punteado con color.
