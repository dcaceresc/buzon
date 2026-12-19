# Configuración

[Documentación](index.md) · [English](en/Configuration.md)

Buzón guarda los ajustes en `~/.config/buzon/config.json`. Puedes editar las preferencias desde el menú **Configuración**. Los cambios directos en el archivo se aplican al reiniciar. En Linux y otros Unix compatibles, Buzón usa `$XDG_CONFIG_HOME/buzon` si la variable contiene una ruta absoluta. Si ya existe `~/.config/buzon`, se sigue usando hasta que exista el directorio XDG de Buzón.

## Ejemplo

```json
{
  "accounts": [
    {
      "id": "personal",
      "name": "Ana",
      "email": "ana@example.com",
      "service_provider": "custom",
      "fetch_email": "ana@example.com",
      "send_as_email": "ana@alias.example",
      "imap_server": "imap.example.com",
      "imap_port": 993,
      "smtp_server": "smtp.example.com",
      "smtp_port": 587,
      "smtp_username": "ana"
    }
  ],
  "mailing_lists": [
    {"name": "Equipo", "addresses": ["luis@example.com", "maria@example.com"]}
  ],
  "theme": "Buzón",
  "enable_split_pane": true,
  "enable_detailed_dates": true,
  "date_format": "DD/MM/YYYY HH:MM",
  "auto_load_remote_images": false,
  "mouse_enabled": true,
  "body_cache_threshold_mb": 100,
  "undo_delay_seconds": 5
}
```

`send_as_email` cambia el encabezado `From` del mensaje saliente. `smtp_username` permite usar un identificador distinto al correo para autenticar SMTP. Si existe una contraseña SMTP específica, el llavero la guarda bajo `<email>:smtp-password`. De lo contrario, se utiliza la contraseña principal de la cuenta. Puedes introducir las credenciales SMTP en los campos de servidor del alta manual o al editar una cuenta. Deja la contraseña SMTP vacía para conservar la guardada.

## Preferencias

| Clave | Qué controla |
| --- | --- |
| `theme` | Tema de la [interfaz](Features/Themes.md) |
| `enable_split_pane` | Vista del mensaje junto a la lista |
| `enable_detailed_dates` y `date_format` | Fechas absolutas en la bandeja y su formato |
| `disable_images` | Visualización de imágenes |
| `auto_load_remote_images` | Carga de [imágenes remotas](Features/Images.md#remote-images) al abrir correo. Predeterminado: `false` |
| `hide_tips` | Ayuda contextual en los formularios |
| `disable_notifications` | Desactiva los avisos de escritorio de correo nuevo de la aplicación y del daemon. La sincronización sigue activa |
| `suggest_contacts_from_all_accounts` | Sugiere contactos de todas las cuentas al redactar, con prioridad para la cuenta remitente. Predeterminado: `false` |
| `disable_spellcheck` | Desactiva por completo el [corrector](Features/Spellcheck.md) |
| `disable_spell_suggestions` | Oculta las sugerencias y conserva el subrayado |
| `show_cc_bcc_by_default` | Muestra Cc y Cco al redactar. Predeterminado: `false` |
| `mouse_enabled` | Activa el [ratón](Features/UI.md#mouse-support). Predeterminado: `false` |
| `body_cache_threshold_mb` | Límite de la caché de cuerpos con descarte por antigüedad de acceso. Predeterminado: `100` MB |
| `undo_delay_seconds` | Segundos para deshacer envíos, archivados, eliminaciones y movimientos. Si falta o es menor o igual a cero, se usan `5` segundos |

Si Cc y Cco están ocultos, puedes mostrarlos desde la paleta (`Ctrl+K`) o pulsando **Cc · Cco** con el ratón. La paleta omite esa opción cuando el mensaje original se muestra al lado de una respuesta.

## Ubicación de los datos

- En el directorio de configuración están `config.json`, `keybinds.json`, `signatures/`, `pgp/`, `plugins/`, `themes/` y `dicts/`. `secure.meta` solo se crea con el cifrado activado.
- En `~/.cache/buzon/` se guardan `email_cache.json`, `contacts.json`, `drafts.json`, `folder_cache.json`, `folder_emails/` y `email_bodies/`. Buzón sincroniza la caché con el servidor al arrancar y al actualizar.

## Credenciales y cifrado

Por defecto, las contraseñas de las cuentas se guardan en el llavero del sistema. Al activar el [cifrado de la aplicación](Features/Encryption.md), las contraseñas quedan en el archivo de configuración cifrado. Si quieres resolver una contraseña mediante una herramienta externa, configura [`pass_cmd`](Features/PassCmd.md). Para certificados, consulta [S/MIME](Features/SMIME.md).
