# Architecture

## Components

- `cmd/ticketing/main.go` — thin entrypoint calling `internal/ticketing.Run()`.
- `internal/ticketing/server.go` — HTTP API (`/api/*`, `/files/*`), markdown report parser, filesystem ticket store, status state machine, screenshot dedupe/cleanup, and Git auto-commit/push.
- `internal/ticketing/ctf.go` — CSV bank loader, hint/scoring logic, and `/api/ctf/*` endpoints.
- `internal/writeup/writeup.go` — regenerates `docs/WRITEUP.md` (assignments) and `docs/CTF_WRITEUP.md` (CTF) from ticket files and non-sensitive question metadata; receives no answers or hint text.
- `cmd/writeup/main.go` — standalone CLI to regenerate both write-ups on demand.
- `web/embed.go` — embeds `web/index.html` into the binary with `go:embed`, so the app is a single self-contained Go binary with no external dependencies.
- `samples/ctf/` — synthetic CSV bank with fake flags for public demos and tests.

## Request flow

```text
Browser (localhost only, X-Requested-With guard)
   │
   ├── GET  /                     → embedded UI
   ├── GET  /api/tickets          → scan tickets/level-0?/*
   ├── POST /api/import|save|status|screenshot|report|delete
   ├── GET  /files/<level>/<id>/screenshots/<nn.ext>
   └── /api/ctf/questions|question|hint|flag|reset
                                   │
                                   ├── CSV bank (read-only, server memory)
                                   ├── tickets/ctf/qNNN/ (.ctf, .status, report.md, screenshots)
                                   └── gitCommitTicket → git add/commit/push
```

## Design decisions

- **Server-side grading.** Flags and hint text stay in server memory; `/api/ctf/questions` and `/api/ctf/question` never return answers or unpurchased hints. Flag comparison is exact (trimmed, case-sensitive).
- **Hint economy.** Each purchased hint deducts `HintCost` (10% / 25% / 40% of base points in the official bank) from that question's potential score; score never goes below zero.
- **Optional report + bonus.** Solving requires only the flag. The 5-point technique bonus is awarded only when the saved report contains an SPL query or a technique explanation, so empty reports are never created or committed.
- **Filesystem as source of truth.** Each ticket/question is a directory of plain files, so reports and evidence remain readable and diffable outside the app. Legacy combined `report.md` files are tolerated for backward compatibility.
- **Git automation & live write-ups.** `gitCommitTicket` holds `gitMu`, refreshes `docs/WRITEUP.md` and `docs/CTF_WRITEUP.md` when tickets live in the code repo, stages only the ticket path plus any changed write-ups, commits, and pushes the current branch (`GIT_TERMINAL_PROMPT=0`). Failures are returned to the client as `git_warning` rather than aborting the request.
- **Local-only binding.** The server listens on `127.0.0.1` and rejects non-local `Host` headers and CSRF-style cross-site POSTs.
