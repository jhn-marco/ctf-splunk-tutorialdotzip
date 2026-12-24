# Architecture

## Components

- `cmd/ticketing/main.go` — thin entrypoint calling `internal/ticketing.Run()`.
- `internal/ticketing/server.go` — process startup, configuration, and HTTP route wiring for the UI, embedded assets, screenshot files, and API.
- `internal/ticketing/api.go` — `/api/*` assignment handlers and localhost/CSRF guard.
- `internal/ticketing/report.go` — block-based report model, legacy markdown parsing/rendering, and screenshot-reference cleanup helpers.
- `internal/ticketing/store.go` — filesystem ticket store, metadata parsing, status normalization, and ticket loading.
- `internal/ticketing/git.go` — Git auto-commit/push automation and write-up refresh hooks.
- `internal/ticketing/writeup_api.go` — `/api/writeups` reader exposing the generated `docs/WRITEUP.md` and `docs/CTF_WRITEUP.md` for the in-app viewer.
- `internal/ticketing/ctf_bank.go` / `ctf_api.go` — CTF CSV bank loading, hint/scoring logic, and `/api/ctf/*` endpoints.
- `internal/writeup/writeup.go` — regenerates `docs/WRITEUP.md` (assignment progress plus per-assignment deep dives with report narrative and all screenshots) and `docs/CTF_WRITEUP.md` (scoreboard with solved points, hint spend, and available balance) from ticket files and non-sensitive question metadata; receives no answers or hint text.
- `cmd/writeup/main.go` — standalone CLI to regenerate both write-ups on demand.
- `web/embed.go` — embeds `web/index.html` and `web/assets/*` into the binary with `go:embed`, so the app is a single self-contained Go binary with no external dependencies.
- `web/index.html` + `web/assets/` — HTML shell, stylesheet, and small classic scripts grouped by concern (`core.js`, `report.js`, `screenshots.js`, `ctf.js`, `tickets.js`, `app.js`).
- `samples/ctf/` — synthetic CSV bank with fake flags for public demos and tests.

## Request flow

```text
Browser (localhost only, X-Requested-With guard)
   │
   ├── GET  /                     → embedded UI shell
   ├── GET  /assets/*             → embedded CSS/JS assets
   ├── GET  /api/writeups         → generated assignment/CTF write-ups for viewer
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
- **Hint economy.** Each purchased hint deducts `HintCost` (10% / 25% / 40% of base points in the official bank) from that question's potential score; score never goes below zero. A hint can only be bought when available earned points (`earned − hintSpent`) cover its cost.
- **Optional report + bonus.** Solving requires only the flag. The 5-point technique bonus is awarded only when the saved report contains an SPL query or a technique explanation, so empty reports are never created or committed.
- **Filesystem as source of truth.** Each ticket/question is a directory of plain files, so reports and evidence remain readable and diffable outside the app. Legacy combined `report.md` files are tolerated for backward compatibility.
- **Git automation & live write-ups.** `gitCommitTicket` holds `gitMu`, refreshes `docs/WRITEUP.md` and `docs/CTF_WRITEUP.md` when tickets live in the code repo, stages only the ticket path plus any changed write-ups, commits, and pushes the current branch (`GIT_TERMINAL_PROMPT=0`). Failures are returned to the client as `git_warning` rather than aborting the request.
- **Local-only binding.** The server listens on `127.0.0.1` and rejects non-local `Host` headers and CSRF-style cross-site POSTs.
