# Set up Outlook and Microsoft 365

[Documentation](../index.md) · [Español](../../setup-guides/outlook.md)

Outlook.com and Exchange Online [require OAuth for IMAP](https://support.microsoft.com/en-us/outlook/pop-imap-and-smtp-settings-for-outlook-com). You need Python 3 and an OAuth client registered in Microsoft Entra.

## Register an OAuth client

1. In [Microsoft Entra](https://entra.microsoft.com/), go to **App registrations → New registration**.
2. Name it **Buzón** and select **Accounts in any organizational directory and personal Microsoft accounts**. Buzón uses the `common` endpoint.
3. In **Authentication**, add the **Web** platform and register `http://localhost:8189` as the redirect URI.
4. In **API permissions**, add the delegated `IMAP.AccessAsUser.All` and `SMTP.Send` permissions for **Office 365 Exchange Online**. Buzón also requests `offline_access` to refresh tokens. See [Microsoft's protocol guide](https://learn.microsoft.com/en-us/exchange/client-developer/legacy-protocols/how-to-authenticate-an-imap-pop-smtp-application-by-using-oauth/).
5. Copy the **Application (client) ID**. Under **Certificates & secrets**, create a client secret and copy its **Value**.

Save the values in `~/.config/buzon/oauth_client_outlook.json`.

```json
{
  "client_id": "YOUR_CLIENT_ID",
  "client_secret": "YOUR_CLIENT_SECRET"
}
```

## Connect your account

For Outlook.com, enable IMAP in **Mail → Forwarding and IMAP**. For Microsoft 365, your administrator may need to enable IMAP and SMTP AUTH or approve the OAuth client.

Under **Add Account**, enter your address. If you use a custom domain, select **Microsoft 365 / Outlook**. Choose **Authorize with Microsoft (OAuth)** and complete sign-in in the browser.

![Outlook authorization in Buzón](../../assets/setup-guides/account-flow/outlook-oauth-en.png)

You can also start authorization from the terminal:

```sh
buzon oauth auth ana@example.org --provider outlook
buzon oauth token ana@example.org
buzon oauth revoke ana@example.org
```

If refresh fails, check whether the client secret has expired, then authorize again. If the mailbox rejects the connection after authorization, check that IMAP is enabled and the app has the delegated permissions.

## App password

The form accepts an app password when the server supports it. Select OAuth for Outlook.com and Exchange Online. [Outlook.com requirements](https://support.microsoft.com/en-us/outlook/settings-for-imap4-access-to-microsoft-personal-email-accounts) · [Exchange Online authentication changes](https://learn.microsoft.com/en-us/exchange/clients-and-mobile-in-exchange-online/deprecation-of-basic-authentication-exchange-online)
