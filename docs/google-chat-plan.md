# Integrate Google Chat into Mailrail

Mailrail will provide a Google Chat view inside the terminal client. Users will be able to read and reply to conversations, then close the interface while the Mailrail service keeps delivering desktop notifications on supported systems.

## 1. Verify account access and connect Google Chat

- Enable the Google Chat API in a dedicated Google Cloud project. Use a desktop OAuth client and validate a real supported Google Workspace account before relying on send support. Record the result for personal Gmail accounts and for organizations that restrict third-party apps.
- Add a Google Chat sign-in flow in Mailrail settings. Request `chat.spaces.readonly` and `chat.messages.readonly` for reading. Request `chat.messages.create` when enabling replies. Use user authorization so the account is shown as the sender.
- Keep the Chat authorization separate from mail authorization. Use a loopback redirect with state verification and PKCE, store refresh credentials in the system credential store, and provide a disconnect action. The sign-in browser can be closed after consent.

## 2. Add conversations and replies to the terminal interface

- Add **Google Chat** to the main navigation and command palette. Show direct messages, group conversations, and spaces, with paginated history, loading progress, and actionable account or network errors.
- Start with text replies to existing conversations. Keep unsent text on error, show where a reply will go, and use a Google Chat request ID for retries so an uncertain response cannot cause duplicate posts. Respect whether a conversation supports thread replies.
- Use a dedicated Chat service in Go and route UI operations through asynchronous commands. Share the configured authorization with the background service and keep Gmail, IMAP, and JMAP behavior intact.

## 3. Deliver desktop notifications in the background

- Add an optional watcher to the existing Mailrail service. Start with periodic polling for enabled conversations. Deduplicate by message ID, persist the last processed position, suppress the initial backlog and messages sent by the signed-in user, and back off after quota or connectivity errors.
- Use the desktop notification mechanism on Linux and macOS. Treat Windows desktop notifications as platform work with a separate acceptance check. Let users disable alerts and mute individual conversations.
- Consider Workspace Events and Cloud Pub/Sub if polling fails the latency or quota measurements. That option adds a Cloud resource and expiring subscriptions that Mailrail must renew.

## Acceptance checks

| Scenario | Expected behavior |
| --- | --- |
| First sign-in and restart | Chat connects after consent, works with the browser closed, and refreshes authorization after a restart. |
| Reading and replying | Direct messages and spaces open in Mailrail. A text reply appears under the user's identity in the correct conversation or thread. |
| Retry and reconnect | A failed reply preserves its text. A retry or service restart does not create a second post or duplicate an alert. |
| Interface closed on Omarchy | The service shows a desktop alert for a new message. Opening Mailrail lets the user find the conversation. |
| Mail regression | Reading, sending and receiving mail alerts still work with Chat disconnected or unavailable. |

Test API behavior with a fake HTTP transport, UI behavior with simulated messages, and authorization and notifications with a real permitted account on each supported desktop. Measure idle memory and notification delay on Omarchy before deciding whether to keep polling.

## Google API references

- [Configure the Google Chat API](https://developers.google.com/workspace/chat/configure-chat-api)
- [Authenticate as a Google Chat user](https://developers.google.com/workspace/chat/authenticate-authorize-chat-user)
- [List messages](https://developers.google.com/workspace/chat/list-messages)
- [Create a message](https://developers.google.com/workspace/chat/api/reference/rest/v1/spaces.messages/create)
- [Subscribe to Google Workspace events](https://developers.google.com/workspace/events)
