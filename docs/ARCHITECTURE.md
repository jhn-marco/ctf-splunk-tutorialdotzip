# Architecture

## Components

- `cmd/ticketing/main.go` — thin entrypoint calling `internal/ticketing.Run()`.
- `internal/ticketing/server.go` — process startup, configuration, and HTTP route wiring for the UI, embedded assets, screenshot files, and API.
- `internal/ticketing/api.go` — `/api/*` assignment handlers and localhost/CSRF guard.
- `internal/ticketing/report.go` — block-based report model, legacy markdown parsing/rendering, and screenshot-reference cleanup helpers.
- `internal/ticketing/store.go` — filesystem ticket store, metadata parsing, status normalization, and ticket loading.
- `internal/ticketing/git.go` — Git auto-commit/push automation and write-up refresh hooks.
- `internal/ticketing/portfolio.go` — mirrors allowlisted investigation data into the sibling public portfolio repo, regenerates its link-rewritten write-ups, and commits/pushes with `gitMu` held.
- `internal/ticketing/writeup_api.go` — `/api/writeups` reader exposing the generated `docs/WRITEUP.md` and `docs/CTF_WRITEUP.md` for the in-app viewer.
- `internal/ticketing/ctf_bank.go` / `ctf_api.go` — CTF CSV bank loading, hint/scoring logic, and `/api/ctf/*` endpoints.
- `internal/writeup/writeup.go` — regenerates `docs/WRITEUP.md` (assignment progress plus per-assignment deep dives with report narrative and all screenshots) and `docs/CTF_WRITEUP.md` (scoreboard with solved points and hints revealed) from ticket files and non-sensitive question metadata; receives no answers or hint text.
- `cmd/writeup/main.go` — standalone CLI to regenerate both write-ups on demand.
- `cmd/syncportfolio/main.go` — standalone CLI to mirror and push the portfolio repo on demand.
- `docs/templates/portfolio/` — public-facing `index.html` viewer (zero dependencies, renders both write-ups with per-track link resolution), `README.md`, and public intro/outro framing templates.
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
                                   └── gitCommitTicket → git add/commit/push (working repo) → syncPortfolioLocked (public portfolio repo)
```

## Design decisions

- **Server-side grading.** Flags and hint text stay in server memory; `/api/ctf/questions` and `/api/ctf/question` never return answers or unrevealed hints. Flag comparison is exact (trimmed, case-sensitive).
- **Free hints.** Hints are revealed one at a time at no point cost, require no earned balance, and never reduce the question's score. `HintCost` in the hints CSV is ignored.
- **Optional report + bonus.** Solving requires only the flag. The 5-point technique bonus is awarded only when the saved report contains an SPL query or a technique explanation, so empty reports are never created or committed.
- **Filesystem as source of truth.** Each ticket/question is a directory of plain files, so reports and evidence remain readable and diffable outside the app. Legacy combined `report.md` files are tolerated for backward compatibility.
- **Git automation & live write-ups.** `gitCommitTicket` holds `gitMu`, refreshes `docs/WRITEUP.md` and `docs/CTF_WRITEUP.md` when tickets live in the code repo, stages only the ticket path plus any changed write-ups, commits, and pushes the current branch (`GIT_TERMINAL_PROMPT=0`). It then calls `syncPortfolioLocked`, which regenerates the two portfolio write-ups with `assignments/` and `ctf/` link prefixes, mirrors allowlisted evidence (`assignment.md`, `report.md`, `*.spl`, `screenshots/*`, with deletions pruned), copies `index.html`, `README.md`, `tutorialdata.zip`, and `questions.csv` (prompts only), and commits/pushes the sibling public repo. Failures in either repo are returned to the client as `git_warning` rather than aborting the request.
- **Publishing boundary.** `PORTFOLIO_DIR` defaults to `../writeups` (`PORTFOLIO_AUTO_SYNC=0` disables sync). Internal `.status`/`.ctf` files, code, and `ctf_answers.csv`/`ctf_hints.csv` are never mirrored; the generated write-ups expose status/hints-revealed effects without leaking secrets.
- **Local-only binding.** The server listens on `127.0.0.1` and rejects non-local `Host` headers and CSRF-style cross-site POSTs.
