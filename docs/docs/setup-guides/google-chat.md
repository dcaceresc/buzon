# Conectar Google Chat a Buzón

[Documentación](../index.md) · [English](../en/setup-guides/google-chat.md)

Al abrir **Google Chat**, Buzón muestra esta guía si aún no encuentra un cliente OAuth de escritorio válido. Pulsa **Enter** para avanzar, **←** para retroceder, **↑** y **↓** para desplazarte, y **o** para abrir la documentación oficial. En el último paso, pulsa **p** para copiar la ruta.

1. **Habilita la API.** Crea o selecciona un proyecto en Google Cloud Console. En **APIs y servicios → Biblioteca**, busca **Google Chat API** y selecciona **Habilitar**.
2. **Configura el consentimiento.** Abre **Google Auth Platform** y completa **Branding**. En **Público**, elige **Interno** para cuentas de tu organización de Workspace o **Externo**. Si eliges **Externo** y la app está en modo de prueba, agrega tu cuenta en **Usuarios de prueba**.
3. **Declara los permisos.** En **Acceso a datos**, agrega los permisos de la tabla. Buzón solicita todos estos permisos al conectar la cuenta.
4. **Configura el envío.** Para enviar mensajes y agregar reacciones, abre **Google Chat API → Configuración** en el mismo proyecto. Guarda el nombre de la app, una URL HTTPS para el avatar y una descripción. Deja desactivadas las funciones interactivas. Para leer conversaciones solo necesitas habilitar la API y crear el cliente OAuth. [Configuración de Google Chat API](https://developers.google.com/workspace/chat/configure-chat-api)
5. **Descarga el JSON.** En **Google Auth Platform → Clientes → Crear cliente**, elige **Aplicación de escritorio**, ponle un nombre y descarga el JSON. Ese archivo contiene el `client_id` y el `client_secret`. [Instrucciones de OAuth de Google Chat](https://developers.google.com/workspace/chat/authenticate-authorize-chat-user)
6. **Conecta la cuenta.** Guarda el JSON en la ruta que muestra Buzón. Normalmente se llama `google-chat-client.json` y está en el directorio de configuración. Si hace falta, crea la carpeta. Vuelve a Buzón y pulsa **Verificar y conectar**. En el navegador, selecciona la cuenta de Google, revisa los permisos y vuelve a la terminal.

| Permiso | Uso |
| --- | --- |
| `openid` | Identificar tu cuenta de Google |
| `https://www.googleapis.com/auth/userinfo.email` | Obtener tu correo |
| `https://www.googleapis.com/auth/chat.messages` | Leer, enviar, editar y eliminar mensajes y gestionar reacciones |
| `https://www.googleapis.com/auth/chat.spaces` | Gestionar conversaciones, espacios y mensajes fijados |
| `https://www.googleapis.com/auth/chat.memberships` | Gestionar los miembros de un espacio |
| `https://www.googleapis.com/auth/chat.delete` | Eliminar espacios cuando tu rol lo permita |
| `https://www.googleapis.com/auth/chat.users.readstate` | Sincronizar el estado de lectura |
| `https://www.googleapis.com/auth/chat.users.sections` | Gestionar tus secciones de Chat |
| `https://www.googleapis.com/auth/chat.users.availability` | Gestionar tu disponibilidad y estado |

Si tu proyecto está inscrito en Google Workspace Developer Preview, inicia Buzón con `BUZON_GOOGLE_CHAT_PREVIEW=1` antes de conectar. Agrega `chat.users.spacesettings` y `chat.customemojis` en Google Auth Platform para gestionar los avisos por espacio y los emojis personalizados.

Las cuentas vinculadas con permisos anteriores pueden renovar el acceso al abrir Chat. Si cancelas, Buzón conserva la autorización que ya tenía. También puedes renovar desde **Autorizar** en la paleta de comandos.

Mantén el JSON fuera del control de versiones. Si ya lo guardaste en otra carpeta, puedes indicar su ruta con `BUZON_GOOGLE_CHAT_CLIENT` antes de iniciar Buzón.

## Leer y responder

Chat utiliza los atajos configurados para Correo. Estos son los valores predeterminados.

| Vista | Acción | Teclas |
| --- | --- | --- |
| Conversaciones | Mover la selección | `↑` / `↓` o `k` / `j` |
| Conversaciones | Cambiar de cuenta | `←` / `→` o `h` / `l` |
| Conversaciones | Leer la selección o enfocar el historial abierto | `Enter` o `]`, respectivamente |
| Conversaciones | Actualizar | `r` |
| Conversaciones | Filtrar por nombre o dirección | `f`, después `Enter` para aplicar y `Esc` para quitar |
| Conversaciones | Buscar mensajes | `/`, después `Tab` para alternar entre la cuenta y la conversación |
| Historial | Responder | `r` |
| Historial | Ver adjuntos recibidos o abrir los del mensaje seleccionado | `Tab` o `Enter`, respectivamente |
| Historial | Volver a la lista | `[` o `Esc` |
| Respuesta | Alternar entre el editor y el historial | `Ctrl+]` |
| Respuesta | Recorrer mensaje, Adjuntar, Emojis y Enviar | `Tab` / `Shift+Tab` |
| Respuesta | Insertar una línea o activar el botón enfocado | `Enter` |
| Adjuntar | Elegir un archivo del borrador y quitarlo | `↑` / `↓` y `d` |
| Respuesta | Confirmar la salida y guardar el borrador | `Esc`, después `y` |

Desde la versión 0.2.0, `Enter` abre el historial. Pulsa `r` para escribir. Para reaccionar, selecciona el mensaje y elige **Reaccionar** en la paleta (`Ctrl+K`). También encontrarás allí **Autorizar**, **Desconectar** y las acciones que no caben en una terminal estrecha. La tecla `d` dejó de desconectar la cuenta.

La barra marca la fila seleccionada, `›` indica la conversación abierta y `●` señala actividad pendiente detectada por Buzón.

![Correo y respuesta en Google Chat con el mismo tema y tamaño de terminal](../assets/features/mail-chat.png)

Desde la paleta puedes iniciar un DM, un grupo o un espacio, gestionar miembros y secciones, buscar con filtros y cambiar tu estado. Al leer, selecciona un mensaje para abrir su hilo, citarlo, reenviarlo, fijarlo o quitar tu reacción. Sobre tus propios mensajes también puedes editar o eliminar. Los filtros de fecha aceptan `AAAA-MM-DD`.

Para crear un chat grupal, introduce los correos de al menos dos personas separándolos con comas, espacios o punto y coma. Google añade tu cuenta automáticamente.

Para abrir un hilo, selecciona el mensaje y elige **Abrir hilo** en la paleta. El hilo aparece debajo de su conversación con el icono `↳`. Selecciona su fila y pulsa `Enter` para volver a él.

## Accesos rápidos

Abre **Comandos** con `Ctrl+K` para ver las acciones disponibles con sus teclas a la derecha, igual que en Correo. Cada atajo funciona directamente en su panel.

| Vista | Acciones |
| --- | --- |
| Lista | `Ctrl+N` inicia un mensaje directo, `Alt+G` inicia un chat grupal y `Alt+N` crea un espacio. |
| Historial | `f` reenvía, `d` pide confirmación para borrar, `t` abre el hilo, `c` cita, `e` edita y `g` reacciona. `v` muestra quién reaccionó y `u` marca como no leído. |
| Redacción | `Alt+A` adjunta, `Alt+E` abre emojis, `Alt+M` abre menciones y `Alt+S` envía. |
