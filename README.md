# splunk-investigation-reports

A local, zero-dependency Go + JavaScript workspace for writing Splunk investigation reports and practicing BOTSv3 Capture the Flag challenges. Tickets and CTF progress are stored as plain markdown/JSON files and automatically committed and pushed to Git.

## Write-ups

The generated portfolio write-ups are here:

- [Assignment Write-up](docs/WRITEUP.md) — assignment progress, SPL deep dives, and evidence.
- [CTF Write-up](docs/CTF_WRITEUP.md) — BOTSv3 scoreboard, solved-question notes, and hint investment.

Inside the app, open **Portfolio write-ups** in the sidebar to read, copy, or download either document.

## Layout

```text
cmd/ticketing/        application entrypoint
cmd/writeup/          one-off write-up regeneration CLI
internal/ticketing/   HTTP API, report parser, Git automation, CTF engine + tests
internal/writeup/     auto-generates docs write-ups from tickets and CTF progress
web/                  embedded single-page UI (index.html + assets/)
docs/                 generated write-ups, templates, architecture notes
samples/ctf/          synthetic, publish-safe demo question bank
tickets/              investigation tickets (level-01..05) and CTF progress (ctf/)
```

## Running

Requires Go 1.22+ and an existing `tickets/` folder (included in this repo):

```bash
go run ./cmd/ticketing
```

Then open `http://127.0.0.1:8080`. Environment variables:

- `TICKETS_DIR` — tickets root (default `tickets`)
- `CTF_CONTENT_DIR` — folder with `ctf_questions.csv`, `ctf_answers.csv`, `ctf_hints.csv`
- `PORT` — listen port (default `8080`)

The app loads CTF content from `CTF_CONTENT_DIR` if set, otherwise `botsv3content/` (real BOTSv3 bank, kept local via `.gitignore`) or falls back to `samples/ctf/` (small synthetic bank with fake flags).

## Tickets

Each ticket folder contains:
- `assignment.md` — imported assignment brief (Part 1)
- `report.md` — investigation report (Part 2, edited in the app)
- `*.spl` — saved query
- `screenshots/` — evidence images

Legacy combined `report.md` files (Part 1 + Part 2 in one file) are still supported for backward compatibility. The app will not create the tickets folder automatically.

## Capture the Flag (BOTSv3)

Use the **Assignments / Capture the Flag** switch in the sidebar to enter CTF mode. The server loads the question bank at startup; answers and hints are never sent to the browser before purchase.

- Each question is stored under `tickets/ctf/qNNN/` (`.ctf`, `.status`, and optionally `report.md`, `.spl`, `screenshots/`) and auto-commits and pushes like any other ticket. No empty `report.md` is created or pushed unless you add a report.
- Flags are matched exactly (case-sensitive) against `ctf_answers.csv`. The report is optional: submitting a correct flag alone awards the base points minus any hint costs already purchased (10% / 25% / 40% of base points for hints 1/2/3).
- Hints require an available earned balance: a hint can only be bought when `earned points − hint spend` covers its cost (current hint spend includes hints on unsolved questions). The sidebar and write-up scoreboard show **Solved points (net)**, **Hint spend**, and **Available to spend**, and the sidebar filters questions by **All / Unsolved / Solved**.
- To earn the 5-point technique bonus, write an SPL query or a description of the technique in the report before submitting the flag. Solving locks the report; Reset clears that question's progress.

## Auto-generated write-ups

Two portfolio write-ups are regenerated on every ticket action and committed with the change:

- `docs/WRITEUP.md` — assignment progress plus a deep dive for every assignment: SPL, query explanation, findings, verdict/limitations, recommendations, and all screenshots.
- `docs/CTF_WRITEUP.md` — CTF scoreboard (solved points, hint spend, available to spend), solved notes, and hint investment.

They are derived from current state (no answers/hint text). Edit framing in `docs/templates/` (`writeup-intro.md`, `writeup-outro.md`, `ctf-writeup-intro.md`, `ctf-writeup-outro.md`); the generator only replaces the marked auto section. Manual regen: `go run ./cmd/writeup`.

## Security

Keep `botsv3content/` out of any pushed repository: `ctf_answers.csv` contains the CTF flags and plaintext credentials from the BOTSv3 scenario. It is excluded by `.gitignore`; `samples/ctf/` provides safe demo data with synthetic flags.

## Tests

```bash
go test ./...
go vet ./...
```
