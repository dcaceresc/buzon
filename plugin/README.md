# plugin

Lua-based plugin system for extending Mailrail. Plugins are loaded from `~/.config/mailrail/plugins/` and run inside a sandboxed Lua VM (no `os`, `io`, or `debug` libraries).

## How it works

The `Manager` creates a Lua VM at startup, registers the `mailrail` module, and loads all plugins from the user's plugins directory. Plugins can be either a single `.lua` file or a directory with an `init.lua` entry point.

Plugins interact with Mailrail by registering callbacks on hooks:

```lua
local mailrail = require("mailrail")

mailrail.on("email_received", function(email)
    mailrail.log("New email from: " .. email.from)
    mailrail.notify("New mail!", 3)
end)
```

## Lua API (`mailrail` module)

| Function | Description |
|----------|-------------|
| `mailrail.on(event, callback)` | Register a callback for a hook event |
| `mailrail.log(msg)` | Log a message to stderr |
| `mailrail.notify(msg [, seconds])` | Show a temporary notification in the TUI (default 2s) |
| `mailrail.set_status(area, text)` | Set a persistent status string for a view area (`"inbox"`, `"composer"`, `"email_view"`) |
| `mailrail.set_compose_field(field, value)` | Set a compose field value (`"to"`, `"cc"`, `"bcc"`, `"subject"`, `"body"`) |
| `mailrail.bind_key(key, area, description, callback)` | Register a custom keyboard shortcut for a view area (`"inbox"`, `"email_view"`, `"composer"`) |
| `mailrail.http(options)` | Make an HTTP request (see below) |
| `mailrail.prompt(placeholder, callback)` | Open a text input overlay in the composer (see below) |
| `mailrail.store_set(key, value)` | Store a string value for this plugin |
| `mailrail.store_get(key)` | Retrieve a stored string value, or `nil` |
| `mailrail.store_delete(key)` | Delete a stored key for this plugin |
| `mailrail.store_keys()` | Return a table of stored keys for this plugin |
| `mailrail.style(text, opts)` | Wrap `text` in lipgloss styling and return an ANSI-styled string (see below) |
| `mailrail.settings(spec)` | Declare configurable settings; returns a read-only proxy table for live values (see below) |
| `mailrail.get_setting(key [, plugin])` | Look up a setting value by key (defaults to current plugin) |
| `mailrail.mark_read(uid, account_id, folder)` | Queue a mark-as-read operation; dispatched after the hook or keybinding returns |
| `mailrail.mark_unread(uid, account_id, folder)` | Queue a mark-as-unread operation; dispatched after the hook or keybinding returns |
| `mailrail.suppress_auto_read()` | Prevent the viewed email from being auto-marked as read; only effective inside an `email_viewed` callback |

## Hook events

| Event | Callback argument | Description |
|-------|-------------------|-------------|
| `startup` | — | Mailrail has started |
| `shutdown` | — | Mailrail is exiting |
| `email_received` | Lua table with `uid`, `from`, `to`, `subject`, `date`, `is_read`, `account_id`, `folder` | New email arrived |
| `email_viewed` | Same as `email_received` | User opened an email. Call `mailrail.suppress_auto_read()` here to prevent automatic mark-as-read. |
| `email_send_before` | Table with `to`, `cc`, `subject`, `account_id` | About to send an email |
| `email_send_after` | Same as `email_send_before` | Email sent successfully |
| `folder_changed` | Folder name (string) | User switched folders |
| `composer_updated` | Table with `body`, `body_len`, `subject`, `to`, `cc`, `bcc` | Composer content changed |
| `email_body_render` | `(email_table, rendered, raw)` — return a string to replace the rendered body, or `nil` to keep it | About to display an email body. `rendered` is the ANSI-styled display string; `raw` is the original message source (HTML or plain text). Use for recoloring, bold/italic, removing parts, or fully replacing the displayed body with parsed output |

## HTTP requests

`mailrail.http(options)` makes an HTTP request and returns `(response, err)`. Options is a table with:

- `url` (string, required) — only `http` and `https` schemes
- `method` (string, optional, default `"GET"`)
- `headers` (table, optional)
- `body` (string, optional)

The response table has `status` (number), `body` (string), and `headers` (table with lowercase keys).

Safety limits: 10s timeout, 1 MB response body cap.

```lua
local res, err = mailrail.http({
    url     = "https://api.example.com/webhook",
    method  = "POST",
    headers = { ["Content-Type"] = "application/json" },
    body    = '{"text":"hello"}',
})
if err then
    mailrail.log("error: " .. err)
    return
end
mailrail.log("status: " .. res.status)
```

## Persistent storage

Plugins can store string key-value data between sessions. Storage is scoped per plugin and written to `~/.config/mailrail/plugins/<plugin_name>/data.json`. Plugins that need structured values can encode them as strings.

```lua
local mailrail = require("mailrail")

-- Store a value
mailrail.store_set("api_key", "sk-...")

-- Retrieve a value
local key = mailrail.store_get("api_key")
```

Use `mailrail.store_delete("api_key")` to remove a value. `mailrail.store_keys()` returns a 1-indexed table of all keys stored by the current plugin, sorted lexicographically.

## User input prompts

`mailrail.prompt(placeholder, callback)` opens a text input overlay in the composer. When the user presses Enter, the callback receives their input string. Pressing Esc cancels without calling the callback.

Only works inside a `bind_key` callback for the `"composer"` area.

```lua
mailrail.bind_key("ctrl+r", "composer", "rewrite", function(state)
    mailrail.prompt("Enter instruction:", function(input)
        -- input is the user's text
        mailrail.log("User typed: " .. input)
    end)
end)
```

## Body rendering

`mailrail.on("email_body_render", function(email, rendered, raw) ... end)` runs
after the email body has been converted to its final ANSI-styled form and
before it is placed in the viewport. The callback receives:

- `email`: the same table as `email_viewed`
- `rendered`: the current display string (ANSI-styled, post-HTML→terminal)
- `raw`: the original message body (HTML or plain text) — useful for parsing
  the source instead of the rendered output

Return a new string to replace the rendered body, or `nil` to leave it
unchanged. Multiple registered callbacks chain in registration order; each
subsequent callback sees the previous callback's rendered output, but always
the same raw source.

`mailrail.style(text, opts)` wraps `text` in lipgloss styling. `opts` keys (all
optional):

- `color`, `bg`: string color (hex `"#rrggbb"`, named like `"red"`, or ANSI 256 number as string)
- `bold`, `italic`, `underline`, `strikethrough`, `faint`, `blink`, `reverse`: bool

```lua
local mailrail = require("mailrail")

mailrail.on("email_body_render", function(email, rendered, raw)
    -- highlight TODO in red bold (operates on rendered)
    rendered = rendered:gsub("TODO", function(m)
        return mailrail.style(m, { color = "#ff0000", bold = true })
    end)
    -- italicize anything in *asterisks*
    rendered = rendered:gsub("%*([^%*]+)%*", function(m)
        return mailrail.style(m, { italic = true })
    end)
    -- strip a tracking footer entirely
    rendered = rendered:gsub("%-%-%-%s*Sent via Tracker.*$", "")
    return rendered
end)

-- Parse the raw source and prepend a summary; works regardless of HTML markup.
mailrail.on("email_body_render", function(email, rendered, raw)
    local urls = {}
    for url in raw:gmatch("https?://[%w%-_%.~%?=&/%%#:]+") do
        urls[#urls + 1] = url
    end
    local header = mailrail.style("URLs: " .. #urls, { bold = true }) .. "\n\n"
    return header .. rendered
end)
```

Caveats:

- The `rendered` string already contains ANSI escape sequences from the
  HTML→terminal conversion. Patterns that straddle existing escapes will not
  match — match plain text spans for predictable behavior, or operate on `raw`.
- Returning a fully replaced string fully takes over the displayed body. To
  build styled output from scratch, compose with `mailrail.style` and join with
  newlines.

## User-configurable settings

`mailrail.settings(spec)` declares configurable options for a plugin. Call it
once at the top level of the plugin file. `spec` is a table mapping a setting
key to `{ type, default, label, description }`. Supported types:

- `"boolean"` — toggled in the TUI with a checkbox-style on/off selector
- `"number"` — edited with a numeric input
- `"string"` — edited with a text input

The function returns a read-only proxy table whose fields reflect the
currently saved value (or the default when unset). Read fields anywhere,
including inside hook callbacks:

```lua
local mailrail = require("mailrail")

local cfg = mailrail.settings({
    threshold  = { type = "number",  default = 5,    label = "Subject length threshold" },
    enabled    = { type = "boolean", default = true, label = "Enable warnings" },
    suffix     = { type = "string",  default = "!",  label = "Notification suffix" },
})

mailrail.on("email_received", function(email)
    if cfg.enabled and #email.subject > cfg.threshold then
        mailrail.notify("Long subject" .. cfg.suffix, 3)
    end
end)
```

Values are persisted in `~/.config/mailrail/config.json` under
`plugin_settings`. Edit them in **Settings → Plugins** in the TUI; booleans
toggle with `enter`/`space`, numbers and strings open a text editor.

## Flag management

Plugins can programmatically change the read/unread state of any email. The operations are queued and dispatched by the orchestrator after the hook or keybinding callback returns, so the UI and IMAP/backend stay in sync.

```lua
local mailrail = require("mailrail")

-- Mark as read from a keybinding
mailrail.bind_key("r", "inbox", "Mark read", function(email)
    if not email then return end
    mailrail.mark_read(email.uid, email.account_id, email.folder)
end)

-- Mark as unread from a keybinding
mailrail.bind_key("U", "inbox", "Mark unread", function(email)
    if not email then return end
    mailrail.mark_unread(email.uid, email.account_id, email.folder)
end)

-- Suppress auto-read for a specific sender
mailrail.on("email_viewed", function(email)
    if email.from:find("newsletter@") then
        mailrail.suppress_auto_read()
    end
end)
```

`mailrail.suppress_auto_read()` must be called inside an `email_viewed` callback. Any other call site is a no-op.

## Available plugins

The following example plugins ship in `~/.config/mailrail/plugins/`:

- `email_age.lua`
- `recipient_counter.lua`
- `toggle_read.lua` — toggle read/unread on a selected email (configurable keybind)
- `prevent_auto_read.lua` — suppress auto-mark-as-read when opening emails (on/off setting)

## Files

| File | Description |
|------|-------------|
| `plugin.go` | Plugin manager — Lua VM setup, plugin discovery and loading, notification/status state; `FlagOp` type and pending flag-ops queue |
| `hooks.go` | Hook definitions, callback registration, and hook invocation helpers |
| `api.go` | `mailrail` Lua module registration — all API functions including `mark_read`, `mark_unread`, `suppress_auto_read` |
| `http.go` | `mailrail.http()` implementation — HTTP client with timeout and body size limits |
| `prompt.go` | `mailrail.prompt()` implementation — user input overlay for the composer |
