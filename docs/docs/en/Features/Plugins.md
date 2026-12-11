# Plugins

[Documentation](../index.md) · [Español](../../Features/Plugins.md)

Buzón supports Lua plugins for extending functionality. Plugins can react to events like receiving emails, sending messages, switching folders, and more.

## Architecture

```mermaid
flowchart TD
    subgraph PM["Plugin Manager"]
        L["gopher-lua VM"]
        API["buzon.* API bindings"]
        REG["registeredHook registry"]
    end

    subgraph PLUGS["~/.config/buzon/plugins/"]
        P1["hello.lua"]
        P2["notify_github.lua"]
        P3["my_plugin/init.lua"]
    end

    subgraph TUI["Buzón Core"]
        E["Event Bus"]
        C["Composer"]
        I["Inbox"]
        S["Storage"]
    end

    P1 -->|"loaded on startup"| L
    P2 -->|"loaded on startup"| L
    P3 -->|"loaded on startup"| L
    L --> API
    API --> REG
    REG --> E
    E -->|"startup / shutdown"| L
    E -->|"email_received / email_viewed"| I
    E -->|"composer_updated"| C
    API --> S
    S -->|"per-plugin data.json"| PLUGS
```

## Getting Started

### Plugin Location

Place your plugins in `~/.config/buzon/plugins/`. Buzón loads them automatically on startup.

A plugin can be either:

- A single `.lua` file (e.g. `my_plugin.lua`)
- A directory with an `init.lua` entry point (e.g. `my_plugin/init.lua`)

```
~/.config/buzon/plugins/
├── hello.lua
├── notify_github.lua
└── my_plugin/
    └── init.lua
```

### Your First Plugin

Create `~/.config/buzon/plugins/hello.lua`:

```lua
local buzon = require("buzon")

buzon.on("startup", function()
  buzon.log("hello plugin loaded")
end)
```

Restart Buzón and check the log output. You should see `hello plugin loaded`.

## API Reference

All plugin functions are accessed through the `buzon` module:

```lua
local buzon = require("buzon")
```

### buzon.on(event, callback)

Register a function to be called when an event occurs.

```lua
buzon.on("email_received", function(email)
  buzon.log("New email from: " .. email.from)
end)
```

### buzon.log(message)

Write a message to Buzón's log output (stderr). Useful for debugging.

```lua
buzon.log("something happened")
```

### buzon.set_status(area, text)

Set a persistent status string displayed in a specific part of the UI. Pass an empty string to clear it.

**Available areas:**

| Area           | Where it appears                          |
| -------------- | ----------------------------------------- |
| `"inbox"`      | Inbox help bar, at its right end          |
| `"composer"`   | Composer help bar at the bottom           |
| `"email_view"` | Email viewer help bar at the bottom       |

```lua
buzon.set_status("inbox", "5 unread")      -- shows at the right of the inbox help bar
buzon.set_status("composer", "420 chars")  -- shows in composer help bar
buzon.set_status("inbox", "")              -- clears the inbox status
```

### buzon.set_compose_field(field, value)

Set a compose field value from a plugin. Only works when the composer is active (e.g. inside a `composer_updated` callback). The change is applied after the hook returns.

**Available fields:**

| Field       | Description              |
| ----------- | ------------------------ |
| `"to"`      | Recipient(s)             |
| `"cc"`      | CC recipient(s)          |
| `"bcc"`     | BCC recipient(s)         |
| `"subject"` | Subject line             |
| `"body"`    | Email body               |

```lua
-- Auto-add a BCC on every new email
buzon.on("composer_updated", function(state)
  if state.bcc == "" then
    buzon.set_compose_field("bcc", "archive@example.com")
  end
end)
```

### buzon.bind_key(key, area, description, callback)

Register a custom keyboard shortcut. The shortcut is scoped to a specific view area and shows up in the help bar. The callback receives a context table when the key is pressed.

**Parameters:**

| Parameter     | Type     | Description                                                    |
| ------------- | -------- | -------------------------------------------------------------- |
| `key`         | string   | Key string (e.g. `"ctrl+k"`, `"g"`, `"ctrl+shift+a"`)         |
| `area`        | string   | View area: `"inbox"`, `"email_view"`, or `"composer"`          |
| `description` | string   | Short text shown in the help bar                               |
| `callback`    | function | Called when the key is pressed; receives a context table        |

**Context tables by area:**

- **inbox / email_view**: Same email table as `email_viewed` (`uid`, `from`, `to`, `subject`, `date`, `is_read`, `account_id`, `folder`)
- **composer**: Same state table as `composer_updated` (`body`, `body_len`, `subject`, `to`, `cc`, `bcc`)

```lua
-- Add a shortcut to show email subject in inbox
buzon.bind_key("ctrl+i", "inbox", "info", function(email)
  if email then
    buzon.notify("Subject: " .. email.subject, 3)
  end
end)

-- Add a shortcut to insert a greeting in the composer
buzon.bind_key("ctrl+g", "composer", "greeting", function(state)
  buzon.set_compose_field("body", "Hi there,\n\n" .. state.body)
end)
```

### buzon.http(options)

Make an HTTP request. Takes a single options table and returns two values: a response table on success, or `nil` plus an error string on failure.

**Options table:**

| Field     | Type   | Required | Description                              |
| --------- | ------ | -------- | ---------------------------------------- |
| `url`     | string | yes      | Request URL (http or https only)         |
| `method`  | string | no       | HTTP method (default `"GET"`)            |
| `headers` | table  | no       | Request headers as key-value pairs       |
| `body`    | string | no       | Request body                             |

**Response table:**

| Field     | Type   | Description                                  |
| --------- | ------ | -------------------------------------------- |
| `status`  | number | HTTP status code (e.g. 200)                  |
| `body`    | string | Response body (capped at 1 MB)               |
| `headers` | table  | Response headers (lowercase keys)            |

**Limits:** Requests time out after 10 seconds. Response bodies are capped at 1 MB. Only `http://` and `https://` URLs are allowed.

```lua
-- GET request
local res, err = buzon.http({ url = "https://api.example.com/status" })
if err then
  buzon.log("error: " .. err)
  return
end
buzon.log("status: " .. res.status)

-- POST request with headers and body
local res, err = buzon.http({
  url     = "https://hooks.slack.com/services/xxx",
  method  = "POST",
  headers = { ["Content-Type"] = "application/json" },
  body    = '{"text":"New email received!"}',
})
```

### buzon.prompt(placeholder, callback)

Open a text input overlay in the composer. When the user presses Enter, the callback is called with their input string. If the user presses Esc, the prompt is cancelled and the callback is not called.

This function only works inside a `bind_key` callback for the `"composer"` area.

```lua
buzon.bind_key("ctrl+r", "composer", "rewrite", function(state)
  buzon.prompt("Enter instruction:", function(input)
    buzon.log("User typed: " .. input)
    -- Use buzon.http() + buzon.set_compose_field() to process and update the body
  end)
end)
```

### buzon.mark_read(uid, account_id, folder)

Mark an email as read. The change is applied after the hook or keybinding callback returns — both the local UI and the server (IMAP/JMAP/Maildir) are updated.

```lua
buzon.bind_key("r", "inbox", "Mark read", function(email)
    if email then
        buzon.mark_read(email.uid, email.account_id, email.folder)
    end
end)
```

### buzon.mark_unread(uid, account_id, folder)

Mark an email as unread. Same dispatch behaviour as `mark_read`.

```lua
buzon.bind_key("U", "inbox", "Mark unread", function(email)
    if email then
        buzon.mark_unread(email.uid, email.account_id, email.folder)
    end
end)
```

### buzon.suppress_auto_read()

Prevent the currently viewed email from being automatically marked as read. Must be called inside an `email_viewed` callback; calling it elsewhere is a no-op.

```lua
-- Keep newsletter emails unread after opening them
buzon.on("email_viewed", function(email)
    if email.from:find("newsletter@") then
        buzon.suppress_auto_read()
    end
end)
```

### buzon.notify(message [, seconds])

Show a notification box in the top-right corner of Buzón (see [Notifications](UI.md#notifications)). The optional second argument sets how long it stays (default 2 seconds).

```lua
buzon.notify("You have new mail!")       -- shows for 2 seconds
buzon.notify("Important!", 5)            -- shows for 5 seconds
buzon.notify("Quick flash", 0.5)         -- shows for half a second
```

### buzon.store_set(key, value)

Store a string value persistently for this plugin. Each plugin has its own isolated key/value space, so different plugins cannot read or overwrite each other's keys.

```lua
buzon.store_set("api_key", "sk-...")
buzon.store_set("last_seen_uid", "12345")
```

### buzon.store_get(key)

Retrieve a previously stored string value, or `nil` if the key does not exist.

```lua
local key = buzon.store_get("api_key")
if key then
  buzon.log("found api key")
end
```

### buzon.store_delete(key)

Remove a key from this plugin's storage. Calling `store_delete` on a key that does not exist is a no-op. When called from outside a plugin context (matching `store_get`'s behavior), it is also a silent no-op — only `store_set` raises an error in that case, so missing-context writes are surfaced loudly.

```lua
buzon.store_delete("api_key")
```

### buzon.store_keys()

Return a 1-indexed table of all keys currently stored by this plugin, sorted lexicographically. Useful for iterating over plugin state on startup with a stable order.

```lua
for _, key in ipairs(buzon.store_keys()) do
  buzon.log("stored key: " .. key)
end
```

## Events

### startup

Fired once when Buzón starts, after all plugins are loaded.

```lua
buzon.on("startup", function()
  buzon.log("plugin ready")
end)
```

### shutdown

Fired when Buzón exits.

```lua
buzon.on("shutdown", function()
  buzon.log("goodbye")
end)
```

### email_received

Fired for each email when a folder's email list is fetched. Receives an email table.

```lua
buzon.on("email_received", function(email)
  buzon.log(email.from .. ": " .. email.subject)
end)
```

**Email table fields:**

| Field        | Type    | Description                    |
| ------------ | ------- | ------------------------------ |
| `uid`        | number  | Unique email ID                |
| `from`       | string  | Sender address                 |
| `to`         | table   | List of recipient addresses    |
| `subject`    | string  | Email subject line             |
| `date`       | string  | ISO 8601 date string           |
| `is_read`    | boolean | Whether the email has been read |
| `account_id` | string  | ID of the account              |
| `folder`     | string  | Folder name (e.g. "INBOX")     |

### email_viewed

Fired when you open an email to read it. Receives the same email table as `email_received`.

Call `buzon.suppress_auto_read()` inside this callback to prevent Buzón from automatically marking the email as read.

```lua
buzon.on("email_viewed", function(email)
  buzon.log("Reading: " .. email.subject)
end)

-- Keep all emails unread after viewing
buzon.on("email_viewed", function(email)
  buzon.suppress_auto_read()
end)
```

### email_send_before

Fired just before an email is sent. Receives a send table.

```lua
buzon.on("email_send_before", function(email)
  buzon.log("Sending to: " .. email.to)
end)
```

**Send table fields:**

| Field        | Type   | Description            |
| ------------ | ------ | ---------------------- |
| `to`         | string | Recipient(s)           |
| `cc`         | string | CC recipient(s)        |
| `subject`    | string | Email subject line     |
| `account_id` | string | Sending account ID     |

### email_send_after

Fired after an email is sent successfully. No arguments.

```lua
buzon.on("email_send_after", function()
  buzon.notify("Email sent!")
end)
```

### folder_changed

Fired when you switch to a different folder. Receives the folder name as a string.

```lua
buzon.on("folder_changed", function(folder)
  buzon.log("Now viewing: " .. folder)
end)
```

### composer_updated

Fired on every keystroke while the composer is active. Receives a state table with the current composer content.

```lua
buzon.on("composer_updated", function(state)
  buzon.set_status("composer", state.body_len .. " chars")
end)
```

**State table fields:**

| Field      | Type   | Description                          |
| ---------- | ------ | ------------------------------------ |
| `body`     | string | Current body text                    |
| `body_len` | number | Length of the body in bytes           |
| `subject`  | string | Current subject line                 |
| `to`       | string | Current recipient(s)                 |
| `cc`       | string | Current CC recipient(s)              |
| `bcc`      | string | Current BCC recipient(s)             |

### email_body_render

Fired right before an email body is displayed in the email view. Receives `(email, rendered, raw)`:

- `email`: same table as `email_viewed`
- `rendered`: the ANSI-styled display string (post HTML→terminal conversion)
- `raw`: the original message body (HTML or plain text) — parse this when you need the source instead of the rendered output

Return a new string to replace the rendered body, or `nil` to leave it unchanged. You can recolor, bold/italicize, remove parts, or fully replace the displayed body with parsed output.

```lua
buzon.on("email_body_render", function(email, rendered, raw)
  -- highlight TODO red bold
  rendered = rendered:gsub("TODO", function(m)
    return buzon.style(m, { color = "#ff0000", bold = true })
  end)
  -- italicize *asterisked* spans
  rendered = rendered:gsub("%*([^%*]+)%*", function(m)
    return buzon.style(m, { italic = true })
  end)
  -- strip a tracking footer entirely
  rendered = rendered:gsub("%-%-%-%s*Sent via Tracker.*$", "")
  return rendered
end)

-- Full replacement: parse raw source, prepend a URL summary.
buzon.on("email_body_render", function(email, rendered, raw)
  local urls = {}
  for url in raw:gmatch("https?://[%w%-_%.~%?=&/%%#:]+") do
    urls[#urls + 1] = url
  end
  if #urls == 0 then return rendered end
  local header = buzon.style("URLs: " .. #urls, { bold = true })
  return header .. "\n\n" .. rendered
end)
```

`buzon.style(text, opts)` wraps `text` in lipgloss styling. `opts` is a table with optional keys:

| Key                                                                  | Type   | Description                                                  |
| -------------------------------------------------------------------- | ------ | ------------------------------------------------------------ |
| `color`, `bg`                                                        | string | Hex (`"#rrggbb"`), name (`"red"`), or ANSI 256 number string |
| `bold`, `italic`, `underline`, `strikethrough`, `faint`, `blink`, `reverse` | bool   | Toggle the corresponding attribute                           |

Caveat: the body string already contains ANSI escape sequences from the HTML→terminal conversion. Patterns that straddle existing escapes will not match. Match plain text spans for predictable behavior.

## Marketplace

Buzón bundles a [plugin catalog](../marketplace.md) that you can browse and install from the terminal.

### Browse Plugins

Open the interactive TUI marketplace:

```bash
buzon marketplace
```

Use `j/k` or arrow keys to navigate, `Enter` to install a plugin, and `q` to quit. You can also access it from Buzón's main menu.

### Install a Plugin

Install a bundled plugin by name:

```bash
buzon install plugin hello
```

Install from a local file:

```bash
buzon install path/to/my_plugin.lua
```

Plugins are saved to `~/.config/buzon/plugins/` and loaded on next startup.

### Configure a Plugin

Open an installed plugin in your editor to change its settings:

```bash
buzon config hello          # opens ~/.config/buzon/plugins/hello.lua
buzon config                # opens ~/.config/buzon/config.json
```

### Submit Your Plugin

Anyone can add their plugin to the Buzón marketplace by submitting a pull request to the [buzon repository](https://github.com/dcaceresc/buzon).

1. Write your plugin as a `.lua` file following the API documented on this page.

2. Add an entry to [`plugins/registry.json`](https://github.com/dcaceresc/buzon/blob/master/plugins/registry.json):

   ```json
   {
     "name": "my_plugin",
     "title": "My Plugin",
     "description": "A short description of what your plugin does.",
     "file": "my_plugin.lua",
     "url": "https://raw.githubusercontent.com/YOUR_USER/YOUR_REPO/main/my_plugin.lua"
   }
   ```

   The `url` field points to where your plugin file is hosted. If you include the `.lua` file directly in the Buzón repo, you can omit `url` and it will default to the `plugins/` directory.

3. Submit your pull request. Once merged, your plugin will appear in the TUI marketplace and CLI in the next release.

**Guidelines:**
- Keep plugins focused — one plugin, one purpose.
- Include a comment header in your `.lua` file with a description.
- Test your plugin with the latest version of Buzón before submitting.
- Plugins run in a sandboxed environment — no external dependencies are available.

## Example Plugins

The repository includes 35+ example plugins. Here are a few to get started:

| Plugin               | Description                                  |
| -------------------- | -------------------------------------------- |
| `hello.lua`          | Minimal example that logs startup/shutdown   |
| `notify_github.lua`  | Notifies when GitHub emails arrive           |
| `send_logger.lua`    | Logs outgoing email details                  |
| `folder_announcer.lua` | Shows a notification on folder switch      |
| `unread_counter.lua` | Displays the unread count at the right of the inbox help bar |
| `char_counter.lua`   | Live character count in the composer         |
| `webhook_notify.lua` | Posts to a webhook when emails arrive        |
| `weather_status.lua` | Shows the current weather at the right of the inbox help bar |
| `ai_rewrite.lua`   | AI-powered email rewriting in the composer     |
| `toggle_read.lua`  | Toggle read/unread on the selected email (configurable keybind) |
| `prevent_auto_read.lua` | Prevent emails from being auto-marked as read when opened |

See how to browse plugins in the [Plugin Marketplace guide](../marketplace.md) or run `buzon marketplace`.

## Security

Plugins run in a sandboxed Lua 5.1 environment. The following standard libraries are available:

- `base` (print, type, tostring, pairs, ipairs, etc.)
- `string`
- `table`
- `math`
- `package` (for `require`)

The `os`, `io`, and `debug` libraries are **not** available. Plugins cannot access the filesystem or execute system commands.

Plugins can make HTTP requests via `buzon.http()`, with built-in safety limits: 10-second timeout, 1 MB response cap, and only `http`/`https` schemes.
