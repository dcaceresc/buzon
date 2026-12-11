# Configurar Outlook y Microsoft 365

[Documentación](../index.md) · [English](../en/setup-guides/outlook.md)

Outlook.com y Exchange Online [requieren OAuth para IMAP](https://support.microsoft.com/es-es/outlook/pop-imap-and-smtp-settings-for-outlook-com). Necesitas Python 3 y un cliente OAuth registrado en Microsoft Entra.

<a id="register-an-application"></a>

## Registrar un cliente OAuth

1. En [Microsoft Entra](https://entra.microsoft.com/), ve a **Registros de aplicaciones → Nuevo registro**.
2. Usa **Buzón** como nombre y elige **Cuentas de cualquier directorio organizativo y cuentas Microsoft personales**. Buzón usa el punto de conexión `common`.
3. En **Autenticación**, agrega la plataforma **Web** y registra `http://localhost:8189` como URI de redirección.
4. En **Permisos de API**, agrega los permisos delegados `IMAP.AccessAsUser.All` y `SMTP.Send` de **Office 365 Exchange Online**. Buzón también solicita `offline_access` para renovar el token. Consulta la [referencia de Microsoft](https://learn.microsoft.com/en-us/exchange/client-developer/legacy-protocols/how-to-authenticate-an-imap-pop-smtp-application-by-using-oauth/).
5. Copia el **ID de aplicación (cliente)**. En **Certificados y secretos**, crea un secreto de cliente y copia su **valor**, que es distinto del identificador del secreto.

Guarda los valores en `~/.config/buzon/oauth_client_outlook.json`.

```json
{
  "client_id": "ID_DEL_CLIENTE",
  "client_secret": "SECRETO_DEL_CLIENTE"
}
```

## Conectar la cuenta

En Outlook.com, habilita IMAP desde la configuración de correo, en **Reenvío e IMAP**. Si usas Microsoft 365, posiblemente tu administrador deba habilitar IMAP y SMTP AUTH o aprobar el cliente OAuth.

En **Agregar cuenta**, introduce tu dirección. Si tiene dominio propio, selecciona **Microsoft 365 / Outlook**. Elige **Autorizar con Microsoft (OAuth)** y completa el acceso en el navegador.

![Autorización de Outlook en Buzón](../assets/setup-guides/account-flow/outlook-oauth-es.png)

También puedes iniciar el flujo desde la terminal:

```sh
buzon oauth auth ana@example.org --provider outlook
buzon oauth token ana@example.org
buzon oauth revoke ana@example.org
```

Si falla la renovación del token, comprueba si el secreto del cliente caducó y vuelve a autorizar. Si el buzón rechaza la conexión después de autorizar, verifica que IMAP esté habilitado y que la aplicación tenga los permisos delegados.

<a id="app-password-compatibility"></a>

## Contraseña de aplicación

El formulario permite introducir una contraseña de aplicación cuando el servidor admite ese método. Para Outlook.com y Exchange Online, elige OAuth. [Requisitos de Outlook.com](https://support.microsoft.com/en-us/outlook/settings-for-imap4-access-to-microsoft-personal-email-accounts) · [Cambios de autenticación de Exchange Online](https://learn.microsoft.com/en-us/exchange/clients-and-mobile-in-exchange-online/deprecation-of-basic-authentication-exchange-online)
