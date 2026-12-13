# Connect Google Chat to Buzón

[Documentation](../index.md) · [Español](../../setup-guides/google-chat.md)

Open **Google Chat** to start the setup wizard if Buzón cannot find a valid desktop OAuth client. Press **Enter** to proceed, **←** to go back, **↑/↓** to scroll, and **o** to open the official guide. Use **p** on the last step to copy the path.

1. Create or select a Google Cloud project. Under **APIs & Services → Library**, enable **Google Chat API**.
2. Set up **Branding** in **Google Auth Platform**. Under **Audience**, choose **Internal** for your Workspace organization or **External**. For an external app in testing, add your account as a test user.
3. Add the scopes below under **Data Access**. Buzón requests all of these permissions when you connect your account.
4. To send messages and add reactions, open **Google Chat API → Configuration** in the same project. Set the app name, an HTTPS avatar URL, and a description. Keep interactive features off. Reading conversations only requires enabling the API and creating the OAuth client. [Google Chat API configuration](https://developers.google.com/workspace/chat/configure-chat-api)
5. Under **Clients → Create client**, choose **Desktop app** and download the JSON containing the client ID and client secret. [OAuth for Google Chat users](https://developers.google.com/workspace/chat/authenticate-authorize-chat-user)
6. Save the JSON at the path shown in Buzón, typically `google-chat-client.json` in the configuration directory. Choose **Verify and Connect**, select your Google account in the browser, and approve access.

| Scope | Use |
| --- | --- |
| `openid` | Identify your Google account |
| `https://www.googleapis.com/auth/userinfo.email` | Read your email address |
| `https://www.googleapis.com/auth/chat.messages` | Read, send, edit and delete messages and manage reactions |
| `https://www.googleapis.com/auth/chat.spaces` | Manage conversations, spaces and pinned messages |
| `https://www.googleapis.com/auth/chat.memberships` | Manage space members |
| `https://www.googleapis.com/auth/chat.delete` | Delete a space where your role allows it |
| `https://www.googleapis.com/auth/chat.users.readstate` | Synchronize read state |
| `https://www.googleapis.com/auth/chat.users.sections` | Manage your chat sections |
| `https://www.googleapis.com/auth/chat.users.availability` | Manage your availability and status |

For a Google Workspace Developer Preview project, start Buzón with `BUZON_GOOGLE_CHAT_PREVIEW=1` before connecting. Add `chat.users.spacesettings` and `chat.customemojis` in Google Auth Platform to enable space notification settings and custom emoji management.

Accounts linked with earlier permissions can renew access when opening Chat. Cancelling keeps the existing authorization. You can also renew with **Authorize** in the command palette.

Keep the JSON out of version control. To use a different location, set `BUZON_GOOGLE_CHAT_CLIENT` before launching Buzón.

## Read and reply

Chat uses your mail key bindings. These are the defaults.

| View | Action | Keys |
| --- | --- | --- |
| Conversations | Move the selection | `↑` / `↓` or `k` / `j` |
| Conversations | Switch accounts | `←` / `→` or `h` / `l` |
| Conversations | Read the selection or focus the current history | `Enter` or `]`, respectively |
| Conversations | Refresh | `r` |
| Conversations | Filter by name or address | `f`, then `Enter` to apply and `Esc` to clear |
| Conversations | Search messages | `/`, then `Tab` to switch between the account and current conversation |
| History | Reply | `r` |
| History | View received files or open the selected message’s attachments | `Tab` or `Enter`, respectively |
| History | Return to conversations | `[` or `Esc` |
| Reply | Switch between editor and history | `Ctrl+]` |
| Reply | Cycle through message, Attach, Emojis and Send | `Tab` / `Shift+Tab` |
| Reply | Insert a line break or activate the focused button | `Enter` |
| Attach | Select and remove a draft attachment | `↑` / `↓` then `d` |
| Reply | Confirm exit and save the draft | `Esc`, then `y` |

Starting with 0.2.0, `Enter` opens history. Press `r` to write. To react, select the message and choose **React** in the command palette (`Ctrl+K`). The palette also offers **Authorize**, **Disconnect** and actions hidden on narrow terminals. The `d` key no longer disconnects your account.

The bar marks the selected row, `›` indicates the open conversation and `●` marks unread activity detected by Buzón.

![Mail and a Google Chat reply at the same terminal size and theme](../../assets/features/mail-chat.png)

Open the command palette to start a DM, group chat or space, manage members and sections, search with filters, and set your status. While reading, select a message to act on its thread, quote, forward, pin or remove your reaction. For your own messages, the palette also offers edit and delete. The search filters accept dates in `YYYY-MM-DD` format.

To create a group chat, enter at least two other people’s email addresses separated by commas, spaces, or semicolons. Google adds your account automatically.

To open a thread, select the message and choose **Open thread** in the command palette. The thread appears under its conversation with the `↳` icon. Select that row and press `Enter` to return to it.

## Shortcuts

Open **Commands** with `Ctrl+K` to see the available actions and their shortcuts on the right, just like in Mail. Each shortcut works directly in its pane.

| View | Actions |
| --- | --- |
| List | `Ctrl+N` starts a direct message, `Alt+G` starts a group chat and `Alt+N` creates a space. |
| History | `f` forwards, `d` asks for delete confirmation, `t` opens the thread, `c` quotes, `e` edits and `g` reacts. `v` shows who reacted and `u` marks as unread. |
| Composer | `Alt+A` attaches files, `Alt+E` opens emojis, `Alt+M` opens mentions and `Alt+S` sends. |
