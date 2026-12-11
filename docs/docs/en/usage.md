---
title: Usage
sidebar_position: 3
---

# Usage

[Documentation](index.md) · [Español](../usage.md)

## First Launch

Buzón starts by asking for your email address. Follow the [account setup guide](Features/ACCOUNTS.md) to select a provider and sign-in method. Use **Other** or press `F2` to enter server settings manually.

## Keyboard Shortcuts

### Main Menu

- `↑/↓` or `j/k` - Navigate menu items
- `Enter` - Select option
- `1`, `2`, … - Open the option with that number
- `Ctrl+C` - Quit application

### Inbox View

- `↑/↓` or `j/k` - Navigate emails
- `←/→` or `h/l` - Switch between account tabs
- `Enter` - Open selected email
- `/` - Search emails
- `f` - Filter the list
- `r` - Refresh inbox
- `[` / `]` - Switch focus between inbox and split pane (when split pane is enabled)
- `d` - Delete selected email
- `a` - Archive selected email
- `v` - Enter visual mode (multi-select)
- `Esc` - Back to main menu

#### Visual Mode (Multi-Select)

Visual mode allows you to select multiple emails and perform batch operations, similar to Vim's visual mode:

- `v` - Enter visual mode (selects current email)
- `↑/↓` or `j/k` - Expand/contract selection
- `d` - Delete all selected emails
- `a` - Archive all selected emails
- `m` - Move all selected emails to a folder
- `v` or `Esc` - Exit visual mode

**Visual indicators:**
- `▌` - Cursor position
- `✓` - Selected email (the whole row is highlighted)
- `✓ N` at the right of the list's top border - Number of selected emails

**Features:**
- Efficient batch operations using single IMAP commands
- Automatic prevention of cross-account selections
- Works in both inbox and folder views
- Visual mode disabled during search/filtering for safety

### Email View

- `↑/↓` or `j/k` - Scroll email content
- `r` - Reply to email
- `d` - Delete email
- `a` - Archive email
- `Tab` - Focus attachments
- `Esc` - Back to inbox
- `i` - Toggle images

### Attachment View (when focused)

- `↑/↓` or `j/k` - Navigate attachments
- `Enter` - Download and open attachment
- `Tab` or `Esc` - Back to email body

### Composer

- `Tab` / `Shift+Tab` - Navigate fields
- `Enter` -
  - On "From" field: Select account (if multiple)
  - On the attachments row (`+ Attach`): Open the file picker
  - On "Send" button: Send email
- `↑/↓` - Navigate contact suggestions (when typing in "To" field)
- `Esc` - Save draft and exit (a dialog asks first; `y` confirms)

## CLI Commands

Buzón includes several CLI subcommands that work without launching the TUI.

### Send Email

Send an email directly from the command line:

```bash
buzon send --to user@example.com --subject "Hello" --body "Hi there"
```

This is useful for scripts, automation, and [AI agent integration](./Features/AI_AGENTS.md). See the full [CLI reference](./Features/CLI.md) for all options.

### Update

Check for updates and install the latest version:

```bash
buzon update
```

Buzón downloads the latest stable binary for your platform from GitHub Releases and verifies its checksum before replacing the executable.

### Gmail OAuth2

Manage Gmail OAuth2 authorization:

```bash
buzon gmail auth <email>     # Authorize a Gmail account
buzon gmail token <email>    # Print a fresh access token
buzon gmail revoke <email>   # Revoke stored tokens
```
