# Connect Google Chat to Buzón

[Documentation](../index.md) · [Español](../../setup-guides/google-chat.md)

Open **Google Chat** to start the setup wizard if Buzón cannot find a valid desktop OAuth client. Press **Enter** to proceed, **←** to go back, **↑/↓** to scroll, and **o** to open the official guide. Use **p** on the last step to copy the path.

1. Create or select a Google Cloud project. Under **APIs & Services → Library**, enable **Google Chat API**.
2. Set up **Branding** in **Google Auth Platform**. Under **Audience**, choose **Internal** for your Workspace organization or **External**. For an external app in testing, add your account as a test user.
3. Add the scopes below under **Data Access**. Buzón requests the optional reactions scope when you first add a reaction.
4. To send messages and add reactions, open **Google Chat API → Configuration** in the same project. Set the app name, an HTTPS avatar URL, and a description. Keep interactive features off. Reading conversations only requires enabling the API and creating the OAuth client. [Google Chat API configuration](https://developers.google.com/workspace/chat/configure-chat-api)
5. Under **Clients → Create client**, choose **Desktop app** and download the JSON containing the client ID and client secret. [OAuth for Google Chat users](https://developers.google.com/workspace/chat/authenticate-authorize-chat-user)
6. Save the JSON at the path shown in Buzón, typically `google-chat-client.json` in the configuration directory. Choose **Verify and Connect**, select your Google account in the browser, and approve access.

| Scope | Use |
| --- | --- |
| `openid` | Identify your Google account |
| `https://www.googleapis.com/auth/userinfo.email` | Read your email address |
| `https://www.googleapis.com/auth/chat.spaces.readonly` | List conversations |
| `https://www.googleapis.com/auth/chat.memberships.readonly` | Identify participants |
| `https://www.googleapis.com/auth/chat.messages.readonly` | Read messages and reactions |
| `https://www.googleapis.com/auth/chat.messages.create` | Send messages |
| `https://www.googleapis.com/auth/chat.messages.reactions.create` | Add reactions (optional) |

Keep the JSON out of version control. To use a different location, set `BUZON_GOOGLE_CHAT_CLIENT` before launching Buzón.
