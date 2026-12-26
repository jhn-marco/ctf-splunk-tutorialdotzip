# Architecture

## Components

- `cmd/ticketing/main.go` — thin entrypoint calling `internal/server.Run()`.
- `cmd/writeup/main.go` — standalone CLI that loads `app.Config` and calls `App.RefreshWriteup()`.
- `cmd/syncportfolio/main.go` — standalone CLI that loads `app.Config` and calls `App.SyncPortfolio()`.
- `internal/app/` — the modular monolith core; all workspace state and file management live here.
  - `app.go` — `Config`, environment/path resolution (`LoadConfig`), `App` constructor (`New`), and CTF bank load status. No mutable package globals.
  - `tickets.go` — owns `tickets/level-0?/*` files: ticket paths, metadata parsing, status, reports, SPL files, screenshots, imports/exports, and ticket operations.
  - `report.go` — block-based report model, legacy markdown parsing/rendering, and screenshot-reference cleanup.
  - `spl.go` — SPL extraction from report blocks and `.spl` files.
  - `ctf.go` — owns CTF bank loading, hints, scoring, `.ctf` progress, question views, and CTF operations.
  - `writeup.go` — renders assignment/CTF markdown from data read through the shared ticket/CTF readers.
  - `publish.go` / `git.go` — owns `PORTFOLIO_DIR` mirroring/hydration, write-up publishing, and Git auto-commit/push.
  - `writeup_api.go` — loads generated write-up documents for the in-app viewer.
- `internal/server/` — HTTP transport only.
  - `server.go` — startup status logging, route wiring, embedded UI/assets, screenshot file serving, localhost/CSRF guard.
  - `api.go` / `ctf_api.go` — JSON handlers that parse requests and delegate operations to `app.App`.
- `web/` — embedded single-page UI (`index.html`, CSS/JS grouped by concern) exposed through `web/embed.go`.
- `docs/templates/` — write-up framing templates and the public portfolio viewer template.
- `docs/templates/portfolio/` — public-facing `index.html` viewer, `README.md`, and intro/outro framing for the published writeups repo.
- `ctf/` — real BOTSv3 question, answer, and hint CSVs loaded by default (`CTF_CONTENT_DIR=/app/ctf` in Docker).
- `samples/ctf/` — synthetic CSV bank with fake flags for tests and public demos.

## Request flow

```text
Browser (localhost only, X-Requested-With guard)
   │
   ├── GET  /                     → embedded UI shell (web.IndexHTML)
   ├── GET  /assets/*             → embedded CSS/JS assets
   ├── GET  /api/writeups         → app.WriteupDocs() (generated write-ups for viewer)
   ├── GET  /api/tickets          → app.ListTickets() (scan tickets/level-0?/*)
   ├── POST /api/import|save|status|screenshot|report|delete
   ├── GET  /files/<level>/<id>/screenshots/<nn.ext> → app.ScreenshotFile()
   └── /api/ctf/questions|question|hint|flag|reset
                                   │
                                   ├── app.CTFQuestions/... (read-only CSV bank, server memory)
                                   ├── app ticket files (tickets/ctf/qNNN/, reports, screenshots)
                                   └── app.gitCommitTicket → git add/commit/push → syncPortfolioLocked
```

`server` depends only on `app`; `app` contains no HTTP types. Both commands and the server share the same `app` operations.

## Design decisions

- **Server-side grading.** Flags and hint text stay in server memory; `/api/ctf/questions` and `/api/ctf/question` never return answers or unrevealed hints. Flag comparison is exact (trimmed, case-sensitive).
- **Free hints.** Hints are revealed one at a time at no point cost, require no earned balance, and never reduce the question's score. `HintCost` in the hints CSV is ignored.
- **Optional report + bonus.** Solving requires only the flag. The 5-point technique bonus is awarded only when the saved report contains an SPL query or a technique explanation, so empty reports are never created or committed.
- **Filesystem as source of truth.** Each ticket/question is a directory of plain files, so reports and evidence remain readable and diffable outside the app. Legacy combined `report.md` files are tolerated for backward compatibility. `internal/app/tickets.go` and `internal/app/ctf.go` own the ticket/CTF file layouts, and portfolio sync mirrors allowlisted evidence through those layouts.
- **Single owner for file layouts.** Ticket folders, CTF progress, and portfolio mirror allowlists are implemented once in `app`; write-up rendering reuses the same readers instead of parsing files separately.
- **Git automation & live write-ups.** `gitCommitTicket` holds `App.gitMu`, stages only the ticket path in the working repo, commits, and pushes the current branch (`GIT_TERMINAL_PROMPT=0`). It then calls `syncPortfolioLocked`, which regenerates the two portfolio write-ups with `assignments/` and `ctf/` link prefixes, mirrors allowlisted evidence (`assignment.md`, `report.md`, `*.spl`, `screenshots/*`, with deletions pruned), copies `index.html`, `README.md`, `tutorialdata.zip`, and `questions.csv` (prompts only), and commits/pushes the sibling public repo. Failures in either repo are returned to the client as `git_warning` rather than aborting the request.
- **Publishing boundary.** `PORTFOLIO_DIR` defaults to `../writeups` (`PORTFOLIO_AUTO_SYNC=0` disables sync). Internal `.status`/`.ctf` files, code, and `ctf_answers.csv`/`ctf_hints.csv` are never mirrored; the generated write-ups expose status/hints-revealed effects without leaking secrets.
- **Local-only binding.** The server listens on `127.0.0.1` and rejects non-local `Host` headers and CSRF-style cross-site POSTs.
