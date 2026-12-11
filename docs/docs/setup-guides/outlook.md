---
title: Outlook
sidebar_position: 3
---

# Microsoft Email

If you have a personal Outlook or legacy Hotmail account, you won't be able to authenticate with Buzón normally using OAuth without some special configuration. In this guide, we will create a [Microsoft Entra][1] App, give that app the required scopes and permissions, and then authenticate to that app with Buzón's OAuth tool.

[1]: https://www.microsoft.com/en-us/security/business/microsoft-entra

# Microsoft Entra

In this section, we will create a Microsoft Entra App with the required scopes and permissions.

### Azure Account

First, create a [free](https://azure.microsoft.com/free/?WT.mc_id=A261C142F) Azure account affiliated with your personal Outlook account. You will have to enter credit card details, but your account will not be charged.

### Tenant

A tenant is a collection of user identities, apps, and groups that are managed by Microsoft Entra ID. It's a secure boundary that controls access to an organization's resources. Once your Azure account is created, a default tenant called **Default Directory** will be created in your Entra Portal.

You can check your Tenants by going to the top-right of the [Microsoft Entra Admin Center](https://entra.microsoft.com/#home) and seeing the name of the tenant right below your username.

### Register an Application

Now, we will [register an app][3] with the Microsoft Identity platform.

[3]: https://learn.microsoft.com/en-us/entra/identity-platform/quickstart-register-app?tabs=certificate

1. Sign in to the **Microsoft Entra admin center** as at least a *Cloud Application Administrator*.
2. If you have access to multiple tenants, use the Settings icon in the top menu to switch to the tenant in which you want to register the application from the Directories + subscriptions menu.
3. Browse to **Identity > Applications > App registrations** and select **New registration**.
4. Enter a display Name for your application -- call it something like `Buzón{YourUsername}`.
5. Under **Who can use this application or access this API?**, select **Accounts in any organizational directory (Any Microsoft Entra ID tenant - Multitenant) and personal Microsoft accounts (e.g. Skype, Xbox)** -- this will allow your application to use the `common` tenant when authenticating later.

### Giving the App Scopes

We must give our App the required scope permissions to access user's email through IMAP and SMTP.

In the left menu, go to **App Registrations > All Applications > Your App**. Then, under the **Api Permissions** menu...

1. Select **Add a Permission > Microsoft Graph API** and select the following scopes under **Delegated permissions**:

   - `email`
   - `offline_access`
   - `User.Read`
   - `Mail.ReadWrite`
   - `Mail.Send`
   - `IMAP.AccessAsUser.All`
   - `SMTP.Send`

2. Click **Grant admin consent for Default Directory** to grant consent for the scopes being added to the app.

### Platform Configuration

Now, we will register our app as a Web application to be able to use it as an authentication endpoint later.

At the left App Menu, go to **Authentication > Platform Configurations > Add a platform** and select the `Web` platform. This is important because it will enable us to pass in a client secret to our app's endpoint.

#### Redirect URIs

Add the following Redirect URI to the Web platform:

- `http://localhost:8189`

### Setting Up a Client Secret

We need a Client Secret in order to use OAuth. Click on **Certificates and Secrets > Client Secrets > New Client Secret** and follow the directives to create a new client secret.

Record the value of your client secret and keep it safe, because it won't be shown to you later. Your client secret will also expire on the date that you set it to, so you will have to repeat this process at that time.

Finally, go to **Overview** and record the value of your **Application (client) ID**.

# Using Buzón

We are now ready to authenticate to our newly-created App.

### 1. Save your client credentials

Create the file `~/.config/buzon/oauth_client_outlook.json`:

```json
{
  "client_id": "YOUR_APPLICATION_CLIENT_ID",
  "client_secret": "YOUR_CLIENT_SECRET_VALUE"
}
```

### 2. Authentication

Run `buzon oauth auth yourname@email.com` and go to the `http://localhost:8189` as prompted. Authenticate with your personal Outlook account, and authorize your Entra app to access your account.

Once authorized, you'll see "Authorization complete!" in your terminal. A token will be stored that lets you authenticate via XOauth2.

Or, if you don't want to create the JSON file, run with inline credentials:

```bash
buzon oauth auth your@outlook.com --provider outlook --client-id YOUR_ID --client-secret YOUR_SECRET
```

### Enabling IMAP in Outlook

We are almost ready to connect with Buzón. First, we must enable IMAP access in Outlook if you have not done so already.

Go to [outlook.com](https://outlook.com) and access your personal Inbox. Then:

1. Select **Settings > Mail > Forwarding and IMAP**.
2. Under POP and IMAP, toggle the slider for **Let devices and apps use IMAP**.
3. Select Save.

### 3. Add your account in Buzón

Choose **Add Account**, enter your Outlook address, and choose **Continue**. Select **Authorize with Microsoft (OAuth)** to start the OAuth flow with the client credentials you configured above. Use **Advanced setup** if you want to enter a display name or a separate sending address.

If you use Microsoft 365 with a work or school address, choose **Microsoft 365 / Outlook** when asked for the provider. Depending on your organization's settings, an administrator may need to approve the OAuth application or enable IMAP and SMTP AUTH for your mailbox.

### Managing OAuth tokens

```bash
# Get a fresh access token (auto-refreshes if expired)
buzon oauth token your@outlook.com

# Revoke and delete stored tokens
buzon oauth revoke your@outlook.com

# Re-authorize
buzon oauth auth your@outlook.com
```

---

## App password compatibility

[Outlook.com](https://support.microsoft.com/en-us/outlook/settings-for-imap4-access-to-microsoft-personal-email-accounts) and [Exchange Online](https://learn.microsoft.com/en-us/exchange/clients-and-mobile-in-exchange-online/deprecation-of-basic-authentication-exchange-online) require OAuth for IMAP, even when the account offers app passwords for other uses.

For a server that supports this method, choose **App password** in Buzón and paste the generated password. The form links to the relevant Microsoft help page.

---

## Troubleshooting

| Issue | Solution |
|-------|----------|
| **Authentication error with parser message** | Outlook's IMAP error responses can trip up some IMAP parsers. Use OAuth2 instead of app passwords if you see wire-parsing errors. |
| **OAuth2: consent screen not showing permissions** | Ensure you added the correct API permissions (IMAP.AccessAsUser.All, SMTP.Send, offline_access) in Azure. |
| **OAuth2: token expired** | Run `buzon oauth auth your@outlook.com` to re-authorize. |
| **OAuth2: refresh failed** | Your client secret may have expired. Create a new one in Azure and update `oauth_client_outlook.json`. |
| **"python3 not found"** | OAuth2 requires Python 3. Install it via your package manager. |
| **App password not available** | App passwords require two-step verification to be enabled on your Microsoft account. |
