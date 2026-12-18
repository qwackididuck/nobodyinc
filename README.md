<div align="center">

<img src="desktop/build/appicon.png" alt="Nobody Inc logo" width="128" height="128">

# Nobody Inc

**Run a company of Claude Code agents. Supervise it from one control room.**

[![CI](https://github.com/qwackididuck/nobodyinc/actions/workflows/ci.yml/badge.svg)](https://github.com/qwackididuck/nobodyinc/actions/workflows/ci.yml)
[![Release](https://img.shields.io/github/v/release/qwackididuck/nobodyinc?display_name=tag&sort=semver)](https://github.com/qwackididuck/nobodyinc/releases)
[![License: MIT](https://img.shields.io/github/license/qwackididuck/nobodyinc)](LICENSE)
[![Go](https://img.shields.io/badge/Go-1.27-00ADD8?logo=go&logoColor=white)](go.mod)
[![Next.js](https://img.shields.io/badge/Next.js-16-000000?logo=nextdotjs&logoColor=white)](web/)
[![Platforms](https://img.shields.io/badge/platforms-macOS%20%7C%20Linux-lightgrey)](#install)

[Install](#install) &middot; [Features](#features) &middot; [Getting started](#getting-started) &middot; [Documentation](#documentation) &middot; [Contributing](#development)

</div>

---

## What is Nobody Inc?

Nobody Inc turns Claude Code into an organisation. Instead of one agent in one terminal, you run teams of agents that write to each other, split work into tickets, deliver in isolated git worktrees and report to a director, while you watch and decide from a single control room.

It is built around a few ideas:

- **Agents are real Claude Code sessions.** Each one runs `claude` in its own terminal, with your project's `CLAUDE.md`, skills, commands, subagents and MCP servers. Nothing is emulated.
- **The structure is yours.** Teams, roles and sending rules live in the project's `.nobody/` directory, as plain markdown and YAML, committed with the code.
- **You stay in control.** Permission requests, proposals, budgets and merges wait for you, or for the director when you are away.
- **Structured data comes from hooks, not from scraping terminals.** Status, spend and mail delivery are driven by Claude Code's hooks and OpenTelemetry events.

## Features

### Teams and messaging

- Teams of agents, each defined by a markdown file: role, expertise, model, permissions, preloaded skills, excluded MCP servers.
- Inter-agent messaging with normal and urgent mailboxes, threads, and a hop cap against runaway conversations.
- Open flows between teams, which each team can restrict with a block list.
- A catalog of agent templates, built in or your own in `~/.nobody/catalog/`.

### The director

- A single leader agent that talks with you, turns requests into features and tickets, builds and staffs teams, and follows the work.
- Proposals (features, schedules, budgets) show up as cards you accept, edit or refuse.
- Destructive actions, such as deleting a team or cleaning the board, wait for your agreement.

### Tickets, features and workspaces

- Kanban with dependencies, acceptance criteria, deliverables, comments and per-team queues.
- Features run on their own branch, with one git worktree per team, and are finished by merging back from the control room.
- Import the project's existing `.claude/agents` subagents as full team members.

### Supervision

- A live office view, per-agent chat, embedded terminals and plain shells, all in the control room.
- Permission requests appear as cards, with the same "allow and..." choices Claude Code offers.
- Costs and budgets per agent, team, feature and month, with gauges; agents stop at the end of their turn when a budget is reached.
- A knowledge base: a folder of markdown pages in the project, with links, backlinks and full-text search, available to every agent.

### Automation

- Scheduled tasks, by interval or cron, handed to an agent as a ticket or a message.
- **Automatic mode**: permission requests are allowed by the daemon so agents work unattended. Claude Code's deny rules still apply.
- **Nobody mode**: on top of automatic mode, the director answers the questions agents would ask you and records each decision, with its rationale and impact, in a report you review when you return.

### Projects and desktop

- Several projects, one window each, started and stopped with their window.
- A native desktop app (macOS, Linux), or the launcher alone in your browser.
- Sessions resume where they left off after a restart.
- Agents are isolated from your global Claude Code settings, hooks and plugins; only what you choose reaches them.

## How it works

```
        Control room (Next.js, embedded in the binaries)
        office / chat / terminals / kanban / staff / budgets
                      |  REST + SSE
                      v
   nobodyd launcher  ->  one project daemon per open project
                      |        mailboxes, tickets, budgets, scheduler (SQLite)
                      |
        +-------------+--------------+
        v                            v
   claude (one per agent)  <--  nobody-hook (hooks, statusLine)
        ^
        +---- MCP: send_message, tickets, director tools
```

The full picture, including the journey of a message, is in [`docs/architecture.md`](docs/architecture.md).

## Install

Download the latest build from the [releases](https://github.com/qwackididuck/nobodyinc/releases). Nobody Inc starts Claude Code agents, so [Claude Code](https://claude.com/claude-code) must be installed and authenticated (`claude` on your `PATH`).

### Desktop app

| Platform | File | Notes |
|---|---|---|
| macOS 13+ (Apple silicon, Intel) | `NobodyInc_<version>_macos_universal.dmg` | Open it, drag Nobody Inc to Applications. The app is not signed by Apple: the first time, allow it in System Settings > Privacy & Security > **Open Anyway** (or `xattr -dr com.apple.quarantine "/Applications/Nobody Inc.app"`). |
| Linux (amd64, arm64) | `NobodyInc_<version>_linux_<arch>.tar.gz` | Needs GTK 3 and WebKitGTK 4.1 (Debian/Ubuntu: `sudo apt install libgtk-3-0 libwebkit2gtk-4.1-0`). |

On Linux:

```bash
mkdir -p ~/.local/opt && tar -C ~/.local/opt -xzf NobodyInc_<version>_linux_amd64.tar.gz
mkdir -p ~/.local/bin && ln -sf ~/.local/opt/NobodyInc/nobody-desktop ~/.local/bin/nobody-desktop
nobody-desktop
```

The three binaries in the archive (`nobody-desktop`, `nobodyd`, `nobody-hook`) must stay side by side. For an entry in your applications menu, copy `nobody-inc.desktop` to `~/.local/share/applications/` and `nobody-inc.png` to `~/.local/share/icons/`.

### Launcher alone (macOS, Linux)

`nobodyd_<version>_<os>_<arch>.tar.gz` holds `nobodyd` and `nobody-hook`, with the control room embedded. Extract it, keep both side by side, and run `nobodyd`: the control room is at http://127.0.0.1:7420.

### Verify a download

Each release has a `checksums.txt`: `sha256sum -c --ignore-missing checksums.txt` (`shasum -a 256` on macOS).

## Build from source

Requirements: Go 1.27+, Node 22+, pnpm, [Task](https://taskfile.dev), golangci-lint v2. The Linux desktop app also needs `libgtk-3-dev` and `libwebkit2gtk-4.1-dev`.

```bash
task web:install
task desktop:build        # macOS: desktop/build/bin/Nobody Inc.app
task desktop:build:linux  # Linux: desktop/build/bin/NobodyInc_linux_<arch>.tar.gz
```

The launcher alone, in a browser:

```bash
task web:install
task web:export     # embeds the control room in the binaries
task build          # bin/nobodyd and bin/nobody-hook
bin/nobodyd         # then open http://127.0.0.1:7420
```

For development, `task dev:daemon` (the launcher, on 127.0.0.1:7420) and `task dev:web` (the control room on http://localhost:3000, reloaded as you edit).

## Quick start

1. Install Nobody Inc and make sure `claude` is on your `PATH` and authenticated.
2. Launch the desktop app, or run `nobodyd` and open http://127.0.0.1:7420.
3. Open a folder or create a project: Nobody Inc sets up `.nobody/` with the director.
4. Talk to the director, describe what you want, and accept the feature it proposes.
5. Watch the teams work, and answer what needs you.

## Getting started

From the control room, open a folder (Nobody Inc sets it up: `.nobody/` with the director, and Claude Code's trust) or create a new project, then build the teams. Each window shows one project, which runs while the window is open: closing it stops the project's agents (see [`docs/projects.md`](docs/projects.md)).

The organization lives in the project's `.nobody/` directory, committed with it: teams (with the teams each one blocks) and one markdown file per agent (see [`docs/agents.md`](docs/agents.md)). Your own agent templates go in `~/.nobody/catalog/`. Agents get the project's Claude Code configuration (`CLAUDE.md`, skills, commands, subagents), every MCP server of the project's `.mcp.json` and of your own Claude Code configuration, and your personal skills; each agent can exclude some, and preload skills it always needs. Recurring work (watch a dashboard every 10 minutes, a daily report) is a scheduled task in `.nobody/schedules.yaml`, handed to an agent while the project is open (see [`docs/schedules.md`](docs/schedules.md)).

Features (branches and worktrees) need the project to be a git repository. Agents work there with the default permission mode: their permission requests show up in the control room, where you allow or deny them.

## Documentation

| Topic | Page |
|---|---|
| Architecture and the journey of a message | [`docs/architecture.md`](docs/architecture.md) |
| Projects and windows | [`docs/projects.md`](docs/projects.md) |
| Agents, teams and the prompt cascade | [`docs/agents.md`](docs/agents.md) |
| The director | [`docs/god.md`](docs/god.md) |
| Tickets and features | [`docs/tickets.md`](docs/tickets.md) |
| Workspaces (branches and worktrees) | [`docs/workspaces.md`](docs/workspaces.md) |
| Approvals | [`docs/approvals.md`](docs/approvals.md) |
| Automatic and Nobody modes | [`docs/automation.md`](docs/automation.md) |
| Budgets | [`docs/budgets.md`](docs/budgets.md) |
| Scheduled tasks | [`docs/schedules.md`](docs/schedules.md) |
| Knowledge base | [`docs/knowledge.md`](docs/knowledge.md) |
| Hooks | [`docs/hooks.md`](docs/hooks.md) |
| Desktop app | [`docs/desktop.md`](docs/desktop.md) |
| Updates | [`docs/updates.md`](docs/updates.md) |
| Architecture decisions | [`docs/adr/`](docs/adr/) |

## Development

```bash
task check      # lint + tests, before every commit
task contract   # Claude Code behaviours we rely on, against the real CLI (a few cents)
```

## License

[MIT](LICENSE).
