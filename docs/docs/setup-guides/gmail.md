# Configurar Gmail y Google Workspace

[Documentación](../index.md) · [English](../en/setup-guides/gmail.md)

En **Agregar cuenta**, introduce tu dirección de Gmail. Para un dominio de trabajo o institución, elige **Google Workspace** cuando Buzón pregunte por el proveedor. Después selecciona **Autorizar con Google (OAuth)** o **Contraseña de aplicación**.

![Selector de autenticación de Gmail en Buzón](../assets/setup-guides/account-flow/gmail-metodo-es.png)

<a id="option-a-oauth2-recommended"></a>

## OAuth

Necesitas Python 3 y un cliente OAuth de escritorio. En [Google Cloud](https://console.cloud.google.com/):

1. Crea un proyecto para Buzón y habilita la API de Gmail.
2. En **Google Auth Platform**, configura el nombre de la aplicación, los correos de contacto y la audiencia. Si la aplicación es externa y está en modo de prueba, agrega la dirección que conectarás en **Usuarios de prueba**.
3. En **Acceso a datos**, declara el permiso `https://mail.google.com/` que requiere [Gmail para IMAP y SMTP](https://developers.google.com/workspace/gmail/imap/xoauth2-protocol).
4. En **Clientes**, crea un cliente de tipo **Aplicación de escritorio**. Copia el ID y el secreto.

Guarda ambos valores en `~/.config/buzon/oauth_client.json`. Los valores de ejemplo son marcadores.

```json
{
  "client_id": "ID_DEL_CLIENTE",
  "client_secret": "SECRETO_DEL_CLIENTE"
}
```

En Buzón, selecciona **Autorizar con Google (OAuth)** y sigue la autorización en el navegador. También puedes autorizar desde la terminal. Especificar `--provider gmail` permite usar una dirección de Workspace con dominio propio.

```sh
buzon oauth auth ana@example.org --provider gmail
```

![Pantalla de autorización de Gmail en Buzón](../assets/setup-guides/account-flow/gmail-oauth-es.png)

Si la autorización se abre con una cuenta distinta, selecciona la dirección que agregaste en Buzón. Si Google bloquea el acceso, revisa la audiencia, los usuarios de prueba y las restricciones del administrador. En modo de prueba, los tokens de actualización pueden caducar a los siete días. Vuelve a ejecutar la autorización en ese caso.

```sh
buzon oauth token ana@example.org
buzon oauth revoke ana@example.org
```

<a id="option-b-app-password"></a>

## Contraseña de aplicación

1. Activa la [verificación en dos pasos](https://support.google.com/accounts/answer/185839) si aún no la usas.
2. Genera una contraseña para Buzón en [Contraseñas de aplicación](https://myaccount.google.com/apppasswords).
3. Selecciona **Contraseña de aplicación** en Buzón, pega la contraseña generada y guarda.

![Campo de contraseña de aplicación de Gmail en Buzón](../assets/setup-guides/account-flow/gmail-password-es.png)

Si la opción no aparece en Google, tu organización o la configuración de seguridad de tu cuenta puede restringirla. Consulta [la ayuda de Google](https://support.google.com/accounts/answer/185833) o usa OAuth. Trata la contraseña generada como una credencial y revócala desde Google si la has expuesto.
