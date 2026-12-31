# epos

A task and issue tracker for AI agents and their humans.

[![CI](https://github.com/php-workx/epos/actions/workflows/ci.yml/badge.svg?branch=main)](https://github.com/php-workx/epos/actions/workflows/ci.yml)
[![Release](https://img.shields.io/github/v/release/php-workx/epos)](https://github.com/php-workx/epos/releases/latest)
[![Go Reference](https://pkg.go.dev/badge/github.com/php-workx/epos.svg)](https://pkg.go.dev/github.com/php-workx/epos)
[![License: MIT](https://img.shields.io/badge/license-MIT-blue.svg)](LICENSE)

epos provides a canonical ticket model, a file-based store with YAML frontmatter Markdown storage, and a CLI for creating, querying, and managing tickets. It is designed as the single source of truth for task tracking with claim/release functionality.

Available as a CLI and Go library. See [releases](https://github.com/php-workx/epos/releases) for prebuilt binaries.

## Quickstart

```bash
brew install php-workx/tap/epos
# From your project directory:
id=$(epos new "Implement auth module" --type feature)
epos show "$id"
epos ready
epos claim "$id" --owner agent-1
epos release "$id" --owner agent-1
epos close "$id"
```

Tickets are stored locally under `.tickets/`. See [the agent skill contract](docs/skill-contract.md) for automation integration and [the implementation plan](IMPLEMENTATION_PLAN.md) for data-model and compatibility decisions.

## Architecture

```text
┌──────────────────────────────────────────────────────────────┐
│                        CLI (cmd/epos)                        │
│  new · edit · show · claim · release · close · reopen ·     │
│  ready · blocked · validate · lint · export · tui            │
└─────────────────────┬────────────────────────────────────────┘
                      │
          ┌───────────┴───────────┐
          │       ticket/          │
          │  Ticket · Status       │
          │  Validate · Errors     │
          │  RuntimeState          │
          └───┬───────┬───────┬───┘
              │       │       │
   ┌──────────┐ ┌─────┴────┐ ┌────────────┐
   │ store/   │ │ runtime/  │ │  graph/    │
   │FileStore │ │Claim·Lease│ │Ready·Blocked│
   │CRUD·ID   │ │Sidecars   │ │Cycles·Children│
   └────┬─────┘ └──────────┘ └────────────┘
        │
   ┌────┴─────┐
   │ markdown/│
   │YAML FM   │
   │Marshal   │
   │Unmarshal │
   └──────────┘
```

**Storage layout:**

```text
<repo-root>/
└── .tickets/
    ├── <ticket-id>.md          # Ticket with YAML frontmatter + body
    └── .claims/
        └── <ticket-id>.json    # Sidecar runtime state (claim, lease, heartbeat)
```

**Key design decisions:**

- **D1:** Tickets are stored as Markdown files with YAML frontmatter, compatible with the `tk` CLI format.
- **D6:** Claims and leases live in sidecar `.claims/<id>.json` files, not in the ticket frontmatter.
- **D7:** Dependencies use `deps` (directional) and `parent` (hierarchy). `links` (symmetric) are preserved but inert in MVP.

## Packages

| Package | Purpose |
|---------|---------|
| `ticket` | Core types: `Ticket`, `Status`, errors, validation |
| `ticket/markdown` | YAML frontmatter marshal/unmarshal, Markdown body handling |
| `ticket/store` | `FileStore`: CRUD, atomic writes, ID generation, partial ID resolution |
| `ticket/runtime` | Claim/lease sidecar read/write with file locking |
| `ticket/graph` | Pure dependency-graph functions (no I/O) |
| `ticket/testutil` | Shared test helpers (`NewTestStore`, `NewTestTicket`, `MustCreateTicket`) |
| `cmd/epos` | CLI binary |

## Installation

Install the latest release with Homebrew:

```bash
brew install php-workx/tap/epos
```

Install with Mise from GitHub Releases:

```bash
mise use --global github:php-workx/epos
```

Install with the shell script on macOS or Linux:

```bash
curl -fsSL https://raw.githubusercontent.com/php-workx/epos/main/scripts/install.sh | bash
```

Install with PowerShell on Windows:

```powershell
irm https://raw.githubusercontent.com/php-workx/epos/main/install.ps1 | iex
```

Or install from source with Go:

```bash
go install github.com/php-workx/epos/cmd/epos@latest
```

## Usage

### Create a ticket

```bash
epos new "Implement auth module" --type feature --priority 3
# Output: epo-implement-auth-module-a1b2
```

Create a ticket with rich content:

```bash
epos new "Atomic writes" \
  --type task --priority 3 \
  --body "Implement fsync+rename in ticket/store/atomic.go" \
  --ac "grep -r 'os.WriteFile' ticket/store/store.go returns no matches" \
  --ac "go test ./ticket/store/... exits 0" \
  --note "gofrs/flock is already in go.mod" \
  --assignee agent-1 \
  --tags "store,reliability" \
  --intent "prevent partial writes on crash"
```

Or via JSON stdin (useful for programmatic ticket creation):

```bash
echo '{
  "type": "task",
  "body": "Created from stdin",
  "acceptance_criteria": ["criterion one", "criterion two"],
  "assignee": "agent-1",
  "tags": ["backend", "api"]
}' | epos new "JSON-created ticket" --stdin
```

**`epos new` flags:**

| Flag | Description |
|------|-------------|
| `--type` | Ticket type: `epic`, `task`, `issue`, `feature`, `bug`, `chore`, `spike`, `doc` (default: `task`) |
| `--priority` | Priority integer, higher = more important (default: 0) |
| `--parent` | Parent ticket ID |
| `--deps` | Comma-separated dependency ticket IDs |
| `--body` | Narrative description |
| `--body-file` | Path to file whose content becomes the body |
| `--ac` | Acceptance criterion (repeatable; one value per flag) |
| `--note` | Initial note (repeatable) |
| `--assignee` | Assignee name or identifier |
| `--tags` | Comma-separated tags |
| `--intent` | High-level intent for the ticket |
| `--stdin` | Read ticket spec as JSON from stdin (flags override stdin values) |

### Edit a ticket

Update fields on an existing ticket without touching its body content:

```bash
epos edit epo-auth --priority 5 --assignee agent-2
epos edit epo-auth --ac "new acceptance criterion" --note "follow-up note"
```

Or via JSON stdin:

```bash
echo '{"description": "updated narrative", "acceptance_criteria": ["new criterion"]}' \
  | epos edit epo-auth --stdin
```

**`epos edit` flags:** same as `epos new` except `--type` (type cannot change after creation).

### Show a ticket

```bash
epos show epo-implement-auth-module-a1b2
# Or use a partial ID:
epos show epo-implement
```

### Query tickets

```bash
# List unclaimed tickets ready to work (no open dependencies)
epos ready

# Include tickets with active claim sidecars
epos ready --include-claimed

# List tickets blocked by open dependencies
epos blocked

# Export all tickets as JSON
epos export --json

# Export children of a specific parent
epos export epo-parent-id --json
```

### Interactive TUI

```bash
# Open the grouped ticket operator UI
epos tui

# Limit the view to children of a parent ticket
epos tui epo-parent-id

# Set the owner used by claim/release actions
epos tui --owner agent-1

# Change polling refresh interval; 0 disables polling
epos tui --refresh 10s
```

The TUI shows grouped ticket lists (`ready`, `blocked`, `claimed`, `open`, `closed`, `all`) with a detail pane. Use `j`/`k` or arrows to move, `tab`/`shift+tab` to switch groups, `/` to search, `r` to refresh, `enter` for detail, `n` to add a note, `c`/`u` to claim/release, `x`/`o` to close/reopen, and `q` to quit.

For claim/release actions, `--owner` wins over `EPOS_OWNER`, then `USER`, then `USERNAME`. `epos tui` is interactive and rejects the global `--json` flag.

### Claim and release

```bash
# Claim a ticket for an agent
epos claim epo-auth --owner agent-1

# Release a ticket
epos release epo-auth --owner agent-1
```

### Transition status

```bash
# Close a ticket
epos close epo-auth

# Reopen a closed ticket
epos reopen epo-auth --reason "regression found"
```

### Validate

```bash
# Validate a single ticket
epos validate epo-auth

# Lint all tickets for errors and cycles
epos lint
```

### Global flags

```bash
--dir string   Directory containing the .tickets folder (default ".")
--json         Output in JSON format for supported commands; rejected by epos tui
```

### Exit codes

| Code | Error type |
|------|-----------|
| 0 | Success |
| 1 | Generic error |
| 2 | `ValidationError` |
| 3 | `TicketNotFoundError` |
| 4 | `AmbiguousIDError` |
| 5 | `CycleDetectedError` |
| 6 | `AlreadyClaimedError`, `NotClaimedError`, `NotClaimOwnerError` |

## Requirements

- Go 1.26.2+
- `gofumpt` for formatting (`go install mvdan.cc/gofumpt@latest`)

## Module

```text
github.com/php-workx/epos
```

## Contributing

See [CONTRIBUTING.md](CONTRIBUTING.md) to build, test, and submit changes, and [SECURITY.md](SECURITY.md) for security reports. Release notes are in the [changelog](CHANGELOG.md).

## License

[MIT](LICENSE).
