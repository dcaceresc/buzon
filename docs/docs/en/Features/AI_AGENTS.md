---
title: AI Agents
sidebar_position: 11
---

# AI Agent Integration

[Documentation](../index.md) · [Español](../../Features/AI_AGENTS.md)

Buzón can be used by AI coding agents (like Claude Code) to send emails on your behalf. This is powered by the [`buzon send`](./CLI.md) CLI command and an optional Claude Code skill.

## How It Works

```mermaid
sequenceDiagram
    participant A as AI Agent / Skill
    participant M as buzon send CLI
    participant C as Config
    participant S as Sender
    participant I as SMTP/IMAP Server

    A->>M: Construct buzon send command with --to, --subject, --body, etc.
    M->>C: Load accounts from ~/.config/buzon/config.json
    alt --from is provided
        M->>C: Get account by email address
    else no --from
        M->>C: Use first configured account
    end
    M->>M: Resolve credentials (keyring / PassCmd / OAuth2)
    opt Signing/Encryption requested
        M->>M: Sign with PGP/S-MIME or encrypt with S-MIME
    end
    M->>M: Convert Markdown body to HTML, inline images to CID
    M->>S: Build MIME message and send via SMTP
    S->>I: Transmit email
    I-->>S: Accept / bounce
    opt Account supports sent folder
        M->>I: Append copy to Sent mailbox (IMAP)
    end
    S-->>M: Result
    M-->>A: Return success / error
```

The `buzon send` command provides a non-interactive interface for sending emails. AI agents can construct and execute this command to send emails without launching the TUI.

```bash
buzon send --to alice@example.com --subject "Meeting notes" --body "Here are the notes from today."
```

The agent can:

- Send to one or multiple recipients (`--to`, `--cc`, `--bcc`)
- Choose which account to send from (`--from`)
- Attach files (`--attach`)
- Pipe in long message bodies from stdin (`--body -`)
- Control signing and encryption (`--sign-smime`, `--sign-pgp`, `--encrypt-smime`)

See the full [CLI reference](./CLI.md) for all available flags.

Buzón ships with a built-in skill at `SKILLS/send-email/`.

### What the Skill Does

When you ask an AI agent to send an email, the skill provides it with:

- The correct `buzon send` command syntax
- All available flags and their usage
- Instructions to confirm with you before sending
- Examples for common scenarios

### Usage

Just ask the agent naturally:

> "Send an email to alice@example.com about the project deadline"

> "Email the team the weekly report from my work account"

> "Send bob the meeting notes with the slides attached"

The agent will compose the appropriate `buzon send` command, show it to you for confirmation, and execute it.

### Installing the Skill Globally for Claude Code

The skill is included in the buzon repository at `./SKILLS/send-email/SKILL.md`. To make it available in all your projects, symlink it to your global Claude Code skills directory:

```bash
mkdir -p ~/.claude/skills
ln -s /path/to/buzon/.claude/skills/send-email ~/.claude/skills/send-email
```

After linking, the `send-email` skill will be available in any project where you use Claude Code.

## Scripting and Automation

Beyond AI agents, `buzon send` works in any automation context:

**Cron job for daily reports:**

```bash
# Send a daily digest at 9am
0 9 * * * cat /tmp/daily-report.md | buzon send --to team@company.com --subject "Daily Report" --body -
```

**Git hook for notifications:**

```bash
#!/bin/sh
buzon send --to reviewer@company.com --subject "New commit pushed" \
  --body "A new commit was pushed to the repository."
```

**CI/CD pipeline notifications:**

```bash
buzon send --to devops@company.com --subject "Deploy complete" \
  --body "Version $VERSION deployed to production." --signature=false
```

## Prerequisites

- At least one email account must be configured in buzon. Run `buzon` (the TUI) to set up an account if you haven't already.
- The account's password or OAuth2 tokens must be stored in the system keyring.
