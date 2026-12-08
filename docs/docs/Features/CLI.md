---
title: CLI
sidebar_position: 10
---

# CLI Commands

Mailrail provides several subcommands for non-interactive use. These work without launching the TUI and are ideal for scripts, cron jobs, and AI agent integration.

## mailrail send

Send an email directly from the command line.

```bash
mailrail send --to <recipients> --subject <subject> [flags]
```

### Flags

| Flag | Description |
|------|-------------|
| `--to` | Recipient(s), comma-separated **(required)** |
| `--subject` | Email subject **(required)** |
| `--body` | Email body (Markdown supported). Use `"-"` to read from stdin |
| `--from` | Sender account email. Defaults to first configured account |
| `--cc` | CC recipient(s), comma-separated |
| `--bcc` | BCC recipient(s), comma-separated |
| `--attach` | Attachment file path. Can be repeated for multiple files |
| `--signature` | Append default signature (default: `true`). Use `--signature=false` to disable |
| `--sign-smime` | Sign with S/MIME. Uses account default if not set |
| `--encrypt-smime` | Encrypt with S/MIME |
| `--sign-pgp` | Sign with PGP. Uses account default if not set |

### Examples

**Simple email:**

```bash
mailrail send --to alice@example.com --subject "Meeting tomorrow" --body "Can we meet at 2pm?"
```

**Send from a specific account:**

```bash
mailrail send --from work@company.com --to client@example.com --subject "Invoice" \
  --body "Please find the invoice attached." --attach ~/Documents/invoice.pdf
```

**Multiple recipients with CC:**

```bash
mailrail send --to alice@example.com,bob@example.com --cc manager@example.com \
  --subject "Project update" --body "The project is on track."
```

**Read body from stdin (useful for piping):**

```bash
cat ~/notes/report.md | mailrail send --to team@example.com --subject "Weekly Report" --body -
```

**Multiple attachments:**

```bash
mailrail send --to alice@example.com --subject "Files" --body "Here are the files." \
  --attach report.pdf --attach data.csv
```

**Without signature:**

```bash
mailrail send --to alice@example.com --subject "Quick note" --body "Thanks!" --signature=false
```

### Account Selection

The `--from` flag matches against both the login email and fetch email of your configured accounts. If omitted, the first configured account is used.

```bash
# Use your work account
mailrail send --from work@company.com --to someone@example.com --subject "Hi" --body "Hello"
```

### Exit Codes

| Code | Meaning |
|------|---------|
| `0` | Email sent successfully |
| `1` | Error (missing flags, bad config, send failure) |

## mailrail apply

Apply a patch you received by email — the output of `git format-patch` /
`git send-email` — to a local working tree. This is mailrail's "git-mail"
workflow: review a patch in your inbox, then apply it without leaving the
terminal.

```bash
mailrail apply [patch-file] [flags]
```

The patch is read from `patch-file`, or from **stdin** when no file is given
(or when the file is `-`). Mailrail **never runs git** — it parses the email and
writes the file changes directly, confined to the target directory.

### Flags

| Flag | Description |
|------|-------------|
| `--repo` | Working tree to apply into (default: current directory) |
| `--check` | Validate only — report what would change, write nothing (dry run) |
| `--reverse` | Unapply the patch instead of applying it |
| `--series` | Treat the input as an mbox and apply the whole patch series in order |
| `-h` | Show help |

### Examples

**Apply a saved patch to a project:**

```bash
mailrail apply fix.patch --repo ~/src/myproject
```

**Pipe a patch straight from git:**

```bash
git format-patch -1 --stdout | mailrail apply --repo .
```

**Dry-run before committing to it:**

```bash
mailrail apply --check fix.patch --repo ~/src/myproject
```

**Apply a whole series from an mbox:**

```bash
mailrail apply series.mbox --series --repo ~/src/myproject
```

**Undo a patch you applied:**

```bash
mailrail apply --reverse fix.patch --repo ~/src/myproject
```

### How it behaves

- **Transactional (per patch).** Every hunk is matched in memory before
  anything is written. If a hunk does not apply, the file is left untouched and
  the command exits non-zero — you never get a half-applied file.
- **Offset-tolerant, context-exact.** A patch still applies when surrounding
  edits have shifted the target lines, but the context itself must match —
  mailrail will not silently patch the wrong place.
- **Path-confined.** Patches whose paths try to escape `--repo` (via `../` or
  an absolute path) are rejected before any file is touched.
- **Series caveat.** `--series` is transactional per patch, not across the
  whole series: if patch 3 of 5 conflicts, patches 1–2 are already written.
  Use `--check --series` first to validate the whole set.

Mailrail does **not** create a git commit, move `HEAD`, or touch the index — it
only edits files. Commit the result yourself once you are happy with it.

> Under the hood, `mailrail apply` uses the standalone
> [`go-mailpatch`](https://github.com/floatpane/go-mailpatch) (parsing) and
> [`go-patchapply`](https://github.com/floatpane/go-patchapply) (applying)
> libraries, extracted from mailrail.

### Exit Codes

| Code | Meaning |
|------|---------|
| `0` | Patch applied (or, with `--check`, would apply) cleanly |
| `1` | Error (parse failure, hunk conflict, unsafe path, missing/existing file) |

## mailrail send-patch

Generate a patch from a local git repository and send it via email —
mailrail's replacement for `git send-email`. It runs `git format-patch --stdout`
to produce the patch, then sends the resulting RFC 5322 message through your
configured SMTP account.

```bash
mailrail send-patch [flags]
```

### Flags

| Flag | Description |
|------|-------------|
| `--to` | Recipient email address **(required)** |
| `--repo` | Path to the git repository (default: current directory) |
| `--range` | Git commit range (default: `HEAD~1..HEAD`; e.g. `origin/main..HEAD`) |
| `--cc` | CC recipient(s), comma-separated |
| `--subject` | Override the patch subject. Defaults to the commit subject |
| `--version` | Patch series version (e.g. `2` for `[PATCH v2]`) |
| `--from` | Sender account email. Defaults to first configured account |
| `-h` | Show help |

### Examples

**Send the latest commit as a patch:**

```bash
mailrail send-patch --to reviewer@example.com
```

**Send a range of commits from a specific repo:**

```bash
mailrail send-patch --to reviewer@example.com --repo ~/src/myproject \
  --range origin/main..HEAD
```

**Send a v2 patch series with CC:**

```bash
mailrail send-patch --to list@example.org --cc maintainer@example.org \
  --version 2 --range HEAD~3..HEAD
```

**Override the subject:**

```bash
mailrail send-patch --to reviewer@example.com --subject "Fix critical bug" \
  --range HEAD~1..HEAD
```

**Send from a specific account:**

```bash
mailrail send-patch --from work@company.com --to reviewer@example.com
```

### How it behaves

- **Patch generation.** Mailrail runs `git format-patch --stdout` on the
  specified `--range` inside `--repo`. The output is a standard RFC 5322 email
  containing the commit message and unified diff.
- **From rewriting.** The `From:` header is rewritten to your configured
  account's sending identity so the SMTP server accepts it. The original git
  author is preserved in the patch body's `From:` line, as `git format-patch`
  always includes it.
- **Recipient collection.** Recipients are merged from the patch's own `To:`
  and `Cc:` headers, the `--cc` flag, and the `--to` flag (deduplicated).
- **Sent folder.** The sent message is appended to your Sent folder
  automatically, except for Gmail (which auto-appends sent messages).

> Under the hood, `mailrail send-patch` uses the standalone
> [`go-patchapply`](https://github.com/floatpane/go-patchapply) library to
> generate the patch and mailrail's built-in SMTP sender to deliver it. See the
> [patch email guide](../for-developers/patch-email.md) for the full
> architecture.

### Exit Codes

| Code | Meaning |
|------|---------|
| `0` | Patch sent successfully |
| `1` | Error (missing flags, git failure, config error, send failure) |

## mailrail marketplace

Open the interactive plugin marketplace in the terminal. Fetches the plugin registry from GitHub and displays a browsable list of available plugins.

```bash
mailrail marketplace
```

Use `j/k` or arrow keys to navigate, `Enter` to install a plugin, and `q` to quit. Installed plugins are marked with an `[installed]` badge.

You can also access the marketplace from Mailrail's main menu, or browse the [plugin catalog](https://github.com/dcaceresc/mailrail/blob/master/docs/docs/marketplace.md).

## mailrail install

Install a plugin from a URL or a local file.

```bash
mailrail install <url_or_file>
```

### Examples

**Install from the official plugin repository:**

```bash
mailrail install https://raw.githubusercontent.com/dcaceresc/mailrail/master/plugins/hello.lua
```

**Install from a third-party URL:**

```bash
mailrail install https://raw.githubusercontent.com/someone/repo/main/my_plugin.lua
```

**Install from a local file:**

```bash
mailrail install ~/Downloads/custom_plugin.lua
```

Plugins are saved to `~/.config/mailrail/plugins/` and loaded automatically on next startup. The file must have a `.lua` extension.

## mailrail contacts export

Export your contacts cache to JSON or CSV format.

```bash
mailrail contacts export [flags]
```

### Flags

| Flag | Description |
|------|-------------|
| `-f` | Output format: `json` or `csv` (default: `json`) |
| `-o` | Output file path. If omitted, prints to stdout |
| `--no-header` | Omit CSV header row (CSV format only) |
| `-h` | Show help |

### Examples

**Export as JSON to stdout:**

```bash
mailrail contacts export
```

**Export as CSV to stdout:**

```bash
mailrail contacts export -f csv
```

**Export to a file:**

```bash
mailrail contacts export -o ~/contacts.json
mailrail contacts export -f csv -o ~/contacts.csv
```

**Export CSV without headers:**

```bash
mailrail contacts export -f csv --no-header
```

If encryption is enabled, you will be prompted for your password before the contacts can be read.

### Output Format

**JSON** exports an array of contact objects with `name`, `email`, `last_used`, and `use_count` fields.

**CSV** exports a header row (`name,email,last_used,use_count`) followed by one row per contact. Use `--no-header` to omit the header row.

## mailrail dict

Manage spellcheck dictionaries. Dictionaries are downloaded from the
[wooorm/dictionaries](https://github.com/wooorm/dictionaries) Hunspell
repository and stored in `~/.config/mailrail/dicts/<lang>.dic`.

```bash
mailrail dict add <language-code>      # download and install a dictionary
mailrail dict remove <language-code>   # delete an installed dictionary
mailrail dict list                     # show installed dictionaries
```

The English dictionary (`en`) is downloaded automatically the first time
you open the composer — `mailrail dict add` is only needed for additional
languages.

### Examples

```bash
mailrail dict add en-GB     # British English
mailrail dict add de        # German
mailrail dict add fr        # French
mailrail dict add es        # Spanish
mailrail dict add ru        # Russian
mailrail dict list
mailrail dict remove fr
```

Language codes match the directory names under
[`dictionaries/`](https://github.com/wooorm/dictionaries/tree/main/dictionaries)
in the upstream repository.

## mailrail config

Open a configuration file in your `$EDITOR` (falls back to `vi`).

```bash
mailrail config [plugin_name]
```

### Examples

**Open the main config file:**

```bash
mailrail config
```

Opens `~/.config/mailrail/config.json`.

**Open a plugin for configuration:**

```bash
mailrail config ai_rewrite
```

Opens `~/.config/mailrail/plugins/ai_rewrite.lua` so you can edit settings like API keys or model names.

## mailrail update

Check for and install the latest version of Mailrail.

```bash
mailrail update
```

Downloads the latest stable binary for your platform from [GitHub Releases](https://github.com/dcaceresc/mailrail/releases), verifies its checksum, and replaces the current executable.

## mailrail oauth

Manage OAuth2 authorization for Gmail and Outlook.

```bash
mailrail oauth auth <email>                        # Authorize an account (opens browser, auto-detects provider)
mailrail oauth auth <email> --provider outlook     # Specify provider explicitly
mailrail oauth token <email>                       # Print a fresh access token
mailrail oauth revoke <email>                      # Revoke and delete stored tokens
```

`mailrail gmail` is kept as an alias for backwards compatibility.

Client credentials are stored per provider:
- Gmail: `~/.config/mailrail/oauth_client.json` — see the [Gmail setup guide](../setup-guides/gmail.md)
- Outlook: `~/.config/mailrail/oauth_client_outlook.json` — see the [Outlook setup guide](../setup-guides/outlook.md)

## mailrail version

Print the current version.

```bash
mailrail --version
mailrail -v
mailrail version
```
