# ByteSerix Env (`serixenv`)

[![CI](https://github.com/byteserix/byteserix-env/actions/workflows/ci.yml/badge.svg)](https://github.com/byteserix/byteserix-env/actions/workflows/ci.yml)

Local-first developer environment doctor, terminal dashboard, port inspector, dotenv auditor, and snapshot drift tool built with **100% Go standard library** (zero external Go dependencies).

Companion Web Inspector (client-side only, zero uploads): **[https://byteserix-env.vercel.app](https://byteserix-env.vercel.app)**

## Features

- **Zero external Go dependencies** — single static binary compiled purely from the Go 1.24 standard library.
- **Environment doctor** — inspects OS/WSL2 status, systemd, `/mnt/c` mount, RAM/disk headroom, Git identity, SSH key presence (never reads key contents), 15 core developer tools, and `PATH` shadowing.
- **Pure-Go interactive TUI** — ANSI truecolor dashboard in the ByteSerix Carbon Bench + Signal Vermilion palette (`Doctor`, `Ports`, `Resources`, `Snapshot JSON` tabs) with automatic non-TTY fallback.
- **Listening port scanner** — reads `/proc/net/{tcp,tcp6,udp}` and maps socket inodes to owning PID/process via `/proc/<pid>/fd`.
- **Safe dotenv auditing & diffing** — checks `.env.example` parity and diffs two dotenv files with values **always redacted** (`<redacted:Nch>`).
- **Deterministic `serixenv/v1` snapshots** — export JSON or Obsidian-flavored Markdown reports and diff snapshots across machines or over time.
- **Declarative manifests** — capture a baseline toolchain with `init` and enforce it in CI or onboarding with `check`.

## Build & Install

Requires Go 1.24+ on Linux/WSL2.

```bash
# Install to ~/.local/bin/serixenv
make install

# Or build directly
go build -ldflags "-s -w" -o bin/serixenv ./cmd/serixenv
```

## Commands

| Command | Description |
| --- | --- |
| `serixenv doctor [--json] [--redact] [--no-color]` | Audit OS/WSL2, resources, toolchain versions, `PATH` shadowing, and diagnostic checks. |
| `serixenv ports [--json] [--filter <q>] [--no-color]` | List active listening TCP/UDP sockets with PID and process name. |
| `serixenv env audit [dir] [--json]` | Compare `.env.example` against `.env` (or `.env.local` fallback) in `dir` (default `.`). |
| `serixenv env diff <a.env> <b.env> [--json]` | Diff two dotenv files at key level. Values are **always redacted**. |
| `serixenv snapshot [--json\|--md] [--redact] [--out <file>]` | Export a deterministic `serixenv/v1` JSON snapshot or Obsidian Markdown report. Parent directories for `--out` are created automatically. |
| `serixenv diff <snapA.json> <snapB.json> [--json] [--no-color]` | Compare two `serixenv/v1` snapshots and report health, memory, disk, and tool drift. |
| `serixenv init [--out serixenv.json]` | Generate a declarative `serixenv-manifest/v1` file from the current machine. |
| `serixenv check [--manifest serixenv.json]` | Validate the current machine against a manifest (`0` pass, `1` drift). |
| `serixenv tui [--redact]` | Launch the interactive terminal dashboard (prints a static summary when non-TTY). |
| `serixenv version` | Print CLI version. |
| `serixenv help` | Show CLI usage help. |

**Exit codes:** `0` success / manifest pass · `1` manifest drift or runtime error · `2` usage or flag error.

Respects the [`NO_COLOR`](https://no-color.org/) environment variable.

### TUI Controls

- `1`–`4` — switch tabs (`[1] Doctor`, `[2] Ports`, `[3] Resources`, `[4] Snapshot JSON`)
- `Tab` — cycle to the next tab
- `r` — refresh live environment snapshot
- `q` / `Ctrl-C` — quit cleanly and restore terminal state

## Privacy & Redaction

`serixenv` runs 100% locally and never transmits data over the network.

- Passing `--redact` to `doctor`, `snapshot`, or `tui` scrubs:
  - `system.hostname` → `wsl-host`
  - `system.user` → `user`
  - `/home/<username>` and username tokens across shell, tool paths, shadow paths, and check details
  - Git email addresses → `[redacted]`
- `serixenv env diff` **always** replaces non-empty values with length-only placeholders (`<redacted:Nch>`) — zero secret characters are ever emitted.
- SSH checks inspect file existence only (`~/.ssh/id_ed25519`, `~/.ssh/id_rsa`) and never read key contents.

## Web Inspector

The companion Next.js app in `web/` inspects `serixenv/v1` snapshots and computes diffs directly in the browser with zero backend uploads.

Live deployment: [https://byteserix-env.vercel.app](https://byteserix-env.vercel.app)

## Development & Verification

```bash
# Go CLI / TUI
go vet ./...
go test -race ./...
go build -ldflags "-s -w" -o bin/serixenv ./cmd/serixenv

# Web Inspector
cd web
pnpm typecheck
pnpm lint
pnpm test
pnpm build
```

## License

[MIT](LICENSE)
