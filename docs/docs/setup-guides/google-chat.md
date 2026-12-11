# Conectar Google Chat a Buzón

[Documentación](../index.md) · [English](../en/setup-guides/google-chat.md)

Al abrir **Google Chat**, Buzón muestra esta guía si aún no encuentra un cliente OAuth de escritorio válido. Pulsa **Enter** para avanzar, **←** para retroceder, **↑** y **↓** para desplazarte, y **o** para abrir la documentación oficial. En el último paso, pulsa **p** para copiar la ruta.

1. **Habilita la API.** Crea o selecciona un proyecto en Google Cloud Console. En **APIs y servicios → Biblioteca**, busca **Google Chat API** y selecciona **Habilitar**.
2. **Configura el consentimiento.** Abre **Google Auth Platform** y completa **Branding**. En **Público**, elige **Interno** para cuentas de tu organización de Workspace o **Externo**. Si eliges **Externo** y la app está en modo de prueba, agrega tu cuenta en **Usuarios de prueba**.
3. **Declara los permisos.** En **Acceso a datos**, agrega los permisos de la tabla. Buzón solicita el permiso opcional de reacciones cuando intentas agregar una por primera vez.
4. **Configura el envío.** Para enviar mensajes y agregar reacciones, abre **Google Chat API → Configuración** en el mismo proyecto. Guarda el nombre de la app, una URL HTTPS para el avatar y una descripción. Deja desactivadas las funciones interactivas. Para leer conversaciones solo necesitas habilitar la API y crear el cliente OAuth. [Configuración de Google Chat API](https://developers.google.com/workspace/chat/configure-chat-api)
5. **Descarga el JSON.** En **Google Auth Platform → Clientes → Crear cliente**, elige **Aplicación de escritorio**, ponle un nombre y descarga el JSON. Ese archivo contiene el `client_id` y el `client_secret`. [Instrucciones de OAuth de Google Chat](https://developers.google.com/workspace/chat/authenticate-authorize-chat-user)
6. **Conecta la cuenta.** Guarda el JSON en la ruta que muestra Buzón. Normalmente se llama `google-chat-client.json` y está en el directorio de configuración. Si hace falta, crea la carpeta. Vuelve a Buzón y pulsa **Verificar y conectar**. En el navegador, selecciona la cuenta de Google, revisa los permisos y vuelve a la terminal.

| Permiso | Uso |
| --- | --- |
| `openid` | Identificar tu cuenta de Google |
| `https://www.googleapis.com/auth/userinfo.email` | Obtener tu correo |
| `https://www.googleapis.com/auth/chat.spaces.readonly` | Listar conversaciones |
| `https://www.googleapis.com/auth/chat.memberships.readonly` | Identificar participantes |
| `https://www.googleapis.com/auth/chat.messages.readonly` | Leer mensajes y reacciones |
| `https://www.googleapis.com/auth/chat.messages.create` | Enviar mensajes |
| `https://www.googleapis.com/auth/chat.messages.reactions.create` | Agregar reacciones (opcional) |

Mantén el JSON fuera del control de versiones. Si ya lo guardaste en otra carpeta, puedes indicar su ruta con `BUZON_GOOGLE_CHAT_CLIENT` antes de iniciar Buzón.
