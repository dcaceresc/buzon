# Set up Gmail and Google Workspace

[Documentation](../index.md) · [Español](../../setup-guides/gmail.md)

In **Add Account**, enter your Gmail address. For a work or school domain, choose **Google Workspace** when Buzón asks for the provider. Select **Authorize with Google (OAuth)** or **App password**.

![Gmail authentication options in Buzón](../../assets/setup-guides/account-flow/gmail-metodo-en.png)

## OAuth

You need Python 3 and a desktop OAuth client. In [Google Cloud](https://console.cloud.google.com/):

1. Create a project for Buzón and enable the Gmail API.
2. In **Google Auth Platform**, configure the app name, contact emails, and audience. For an external app in testing, add the account you will connect as a test user.
3. In **Data Access**, declare `https://mail.google.com/`, the scope required for [Gmail IMAP and SMTP](https://developers.google.com/workspace/gmail/imap/xoauth2-protocol).
4. In **Clients**, create a **Desktop app** client and copy the client ID and secret.

Save the values in `~/.config/buzon/oauth_client.json`.

```json
{
  "client_id": "YOUR_CLIENT_ID",
  "client_secret": "YOUR_CLIENT_SECRET"
}
```

Select **Authorize with Google (OAuth)** in Buzón and complete consent in the browser. You can also authorize from the terminal. Use `--provider gmail` for a Google Workspace account on a custom domain.

```sh
buzon oauth auth ana@example.org --provider gmail
```

![Gmail authorization in Buzón](../../assets/setup-guides/account-flow/gmail-oauth-en.png)

If the browser opens with a different account, use the same address you entered in Buzón. If access is blocked, check the audience, test users, and administrator restrictions. In testing mode, refresh tokens can expire after seven days. Run authorization again if needed.

```sh
buzon oauth token ana@example.org
buzon oauth revoke ana@example.org
```

## App password

1. Enable [2-Step Verification](https://support.google.com/accounts/answer/185839) if you haven't already.
2. Generate a password for Buzón in [App passwords](https://myaccount.google.com/apppasswords).
3. Select **App password** in Buzón, paste the generated password, and save.

![Gmail app password field in Buzón](../../assets/setup-guides/account-flow/gmail-password-en.png)

If Google doesn't offer this option, your organization or account security settings may restrict it. See [Google's help](https://support.google.com/accounts/answer/185833) or use OAuth. Treat the generated password as a credential and revoke it in Google if you expose it.
