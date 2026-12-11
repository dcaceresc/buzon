# Traducir Buzón

[Documentación](index.md) · [English](en/localization.md)

La interfaz se abre en español para perfiles nuevos. Puedes cambiarla en **Configuración → General → Idioma** o con `"language": "en"` en `~/.config/buzon/config.json`.

## Editar mensajes de interfaz

Los archivos están en `i18n/locales/`. `en.json` es la referencia de las claves y de los mensajes que aún no tienen traducción. `es.json` contiene el español de la interfaz. Las reglas de plural se definen en `i18n/languages/`.

1. Para un idioma nuevo, copia `en.json` a `<idioma>.json` y actualiza su campo `language`.
2. Traduce los valores, conserva las claves JSON, los comandos y las rutas.
3. Mantén intactos los marcadores como `{count}`, `{latest}` y `{current}`. Pueden cambiar de posición en la oración.
4. Ajusta los plurales con las formas que corresponden al idioma. Cuando falte una forma específica, se usa `other`.
5. Si el idioma requiere reglas particulares, registra sus metadatos en `i18n/languages/` y prueba la selección.

```json
{
  "address_count": {
    "one": "{count} dirección",
    "other": "{count} direcciones"
  }
}
```

El español, inglés y portugués suelen usar `one` y `other`. Idiomas como ruso o polaco necesitan distinguir más cantidades, y el árabe también distingue cero y dos. Consulta la [referencia de plurales](en/localization.md#plural-rules-reference) para revisar ejemplos.

## Verificar los cambios

Ejecuta `go test ./i18n/...`. Abre Buzón, cambia el idioma y revisa menús, formularios, mensajes de error y plurales. Si una clave aparece en inglés, coteja el nombre exacto y la estructura del JSON con `en.json`. Revisa también los textos largos en una terminal estrecha.

## Traducir las guías

La documentación en español está bajo `docs/docs/`. Su versión inglesa conserva la misma ruta relativa bajo `docs/docs/en/`. Actualiza ambas versiones cuando cambie un procedimiento. Las guías enlazan a su equivalente en el otro idioma y comparten imágenes cuando no contienen texto localizado.

## Plurales y pruebas

| Idioma | Formas habituales |
| --- | --- |
| Español, inglés y portugués | `one`, `other` |
| Francés y alemán | `one`, `other`, según sus reglas |
| Ruso, ucraniano y polaco | `one`, `few`, `many`, `other` |
| Árabe | `zero`, `one`, `two`, `few`, `many`, `other` |
| Japonés y chino | `other` |

Comprueba cantidades de cero, uno, dos y valores mayores, según el idioma. Revisa también las variables sustituidas, la navegación por teclado y la longitud de las etiquetas. Si aparece una clave sin traducir, comprueba el código de idioma y que el archivo de mensajes se carga correctamente. Si un plural sale con una forma distinta a la esperada, revisa las reglas de `i18n/languages/`. Si cambias un mensaje existente, revisa sus usos para mantener el sentido y los marcadores.

Las traducciones de interfaz y de documentación se revisan por separado. Conserva identificadores como `smtp_server`, palabras de protocolo como IMAP y nombres de comandos como `buzon update` en ambos idiomas.
