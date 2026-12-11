# Plugins Lua

[Documentación](../index.md) · [English](../en/Features/Plugins.md)

Los plugins se cargan al iniciar Buzón desde `~/.config/buzon/plugins/`. Puedes instalar un archivo `.lua` o una carpeta con `init.lua`. El [catálogo](../marketplace.md) contiene ejemplos y el comando `buzon config <nombre>` abre la configuración de un plugin.

## Primer plugin

Crea `~/.config/buzon/plugins/hello.lua` y reinicia Buzón.

```lua
local buzon = require("buzon")

buzon.on("startup", function()
  buzon.log("Plugin iniciado")
end)
```

## API

| Función | Uso |
| --- | --- |
| `buzon.on(event, callback)` | Ejecutar una función cuando ocurre un evento |
| `buzon.log(message)` | Escribir en el registro de Buzón |
| `buzon.set_status(area, text)` | Mostrar texto de estado en una pantalla |
| `buzon.set_compose_field(field, value)` | Cambiar un campo del redactor |
| `buzon.bind_key(key, area, description, callback)` | Registrar un atajo con descripción |
| `buzon.http(options)` | Hacer solicitudes HTTP. La respuesta incluye estado, cabeceras y cuerpo |
| `buzon.prompt(placeholder, callback)` | Pedir un valor de texto |
| `buzon.mark_read(uid, account_id, folder)` | Marcar un mensaje como leído |
| `buzon.mark_unread(uid, account_id, folder)` | Marcar un mensaje como no leído |
| `buzon.suppress_auto_read()` | Evitar el marcado automático en el contexto actual |
| `buzon.notify(message [, seconds])` | Mostrar un aviso |
| `buzon.store_set(key, value)` y `store_get(key)` | Guardar y leer datos del plugin |
| `buzon.store_delete(key)` y `store_keys()` | Eliminar una entrada o enumerar sus claves |

Consulta los [parámetros y ejemplos detallados](../en/Features/Plugins.md#api-reference) antes de implementar un plugin que haga solicitudes de red o modifique mensajes.

## Eventos

| Evento | Cuándo ocurre |
| --- | --- |
| `startup` y `shutdown` | Al iniciar y cerrar Buzón |
| `email_received` | Cuando llega correo. Incluye UID, remitente, destinatarios, asunto, fecha, cuenta y carpeta |
| `email_viewed` | Al abrir un mensaje |
| `email_send_before` y `email_send_after` | Antes y después de un envío |
| `folder_changed` | Al cambiar de carpeta |
| `composer_updated` | Al editar un borrador. Incluye asunto, destinatarios y cuerpo |
| `email_body_render` | Al preparar el cuerpo para el lector. Permite aportar elementos y atributos de estilo |

## Publicar y revisar plugins

Prueba el plugin localmente, documenta sus permisos y ajustes y presenta su entrada al [catálogo](../marketplace.md). Los archivos de ejemplo están en [`plugins/`](../../../plugins). Entre ellos hay avisos de GitHub, contadores de mensajes, atajos de lectura y [reescritura con IA](../setup-guides/ai-rewrite.md).

Revisa el código de los plugins que instales, especialmente si usan la red o procesan contenido de correos. Usa direcciones ficticias y valores de ejemplo en las pruebas.

## Contexto y formatos de la API

### Estado, redactor y atajos

`set_status` muestra texto adicional junto a la ayuda de la pantalla. Pasar una cadena vacía retira ese texto. `set_compose_field` actúa sobre el redactor abierto. Las claves de campo incluyen `body`, `subject`, `to`, `cc` y `bcc`. Declara los atajos con un área y una descripción para que Buzón pueda mostrarlos en la ayuda.

```lua
local buzon = require("buzon")

buzon.bind_key("ctrl+r", "composer", "Pedir texto para el asunto", function()
  buzon.prompt("Asunto", function(value)
    if value then
      buzon.set_compose_field("subject", value)
    end
  end)
end)
```

### Solicitudes HTTP

`buzon.http(options)` acepta `url`, `method`, `headers` y `body`. La respuesta contiene `status`, `headers` y `body`. En la respuesta, las claves de `headers` se devuelven en minúsculas y el cuerpo se limita a 1 MB.

```lua
local buzon = require("buzon")
local response = buzon.http({
  method = "GET",
  url = "https://example.com/"
})
if response then
  buzon.log(tostring(response.status))
end
```

### Lectura y datos del plugin

`mark_read` y `mark_unread` identifican un correo mediante su UID, cuenta y carpeta. Usa los valores de contexto del evento en lugar de una cuenta fija. `suppress_auto_read` se puede usar al abrir un mensaje para conservar su estado.

El almacenamiento de `store_set` y `store_get` es propio de cada plugin. `store_keys` permite enumerar las claves y `store_delete` eliminarlas. Usa el almacenamiento para preferencias del plugin o estados pequeños.

## Argumentos de eventos

| Evento | Datos |
| --- | --- |
| `email_received` | `uid`, `from`, `to`, `subject`, `date`, `is_read`, `account_id` y `folder` |
| `email_send_before` | `to`, `cc`, `subject` y `account_id` |
| `composer_updated` | `body`, `body_len`, `subject`, `to`, `cc` y `bcc` |
| `email_body_render` | Contenido y contexto del mensaje para preparar elementos del lector |

El estilo de `email_body_render` admite `color`, `bg`, `bold`, `italic`, `underline`, `strikethrough`, `faint`, `blink` y `reverse`. Los colores admiten nombres, valores hexadecimales o índices ANSI 256.

### Ejemplos incluidos

| Archivo | Función |
| --- | --- |
| `hello.lua` | Registra el inicio y el cierre |
| `notify_github.lua` | Avisa al recibir correo de GitHub |
| `send_logger.lua` | Registra información del correo saliente |
| `folder_announcer.lua` | Notifica el cambio de carpeta |
| `unread_counter.lua` | Muestra el contador de mensajes sin leer |
| `char_counter.lua` | Cuenta los caracteres del borrador |
| `webhook_notify.lua` | Envía avisos a un webhook |
| `weather_status.lua` | Muestra el tiempo en la bandeja |
| `ai_rewrite.lua` | Reescribe borradores |
| `toggle_read.lua` | Alterna el estado de lectura |
| `prevent_auto_read.lua` | Conserva el estado de lectura al abrir mensajes |
