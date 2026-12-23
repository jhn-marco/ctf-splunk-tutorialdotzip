# splunk-investigation-reports

A small local ticketing app for writing Splunk investigation reports.

## Running

- Ensure the tickets folder exists (this repo includes `tickets/`).
- Run from the repo root:

```bash
go run .
```

By default the app uses the `tickets/` folder in this repo. To use a different location, set `TICKETS_DIR` to an existing directory before running.

Tickets are stored per folder as:
- `assignment.md` — imported assignment brief (Part 1)
- `report.md` — investigation report (Part 2, edited in the app)
- `*.spl` — saved query
- `screenshots/` — evidence images

The app also reads legacy combined `report.md` files (Part 1 + Part 2 in one file) for backward compatibility. The app will not create the tickets folder automatically.

## Capture the Flag (BOTSv3)

Use the **Assignments / Capture the Flag** switch in the sidebar to enter CTF mode. The server loads the BOTSv3 question bank from `botsv3content/` (`ctf_questions.csv`, `ctf_answers.csv`, `ctf_hints.csv`) at startup, or from `CTF_CONTENT_DIR` if set. Answers and hints are never sent to the browser before purchase.

- Each question is stored under `tickets/ctf/qNNN/` (`.ctf`, `.status`, and optionally `report.md`, `.spl`, `screenshots/`) and auto-commits and pushes like any other ticket. No empty `report.md` is created or pushed unless you add a report.
- Flags are matched exactly (case-sensitive) against `ctf_answers.csv`. The report is optional: submitting a correct flag alone awards the base points minus any hint costs already purchased (10% / 25% / 40% of base points for hints 1/2/3).
- To earn the 5-point technique bonus, write an SPL query or a description of the technique in the report before submitting the flag. Solving locks the report.
- Keep `botsv3content/` out of any pushed repository: the answer CSV contains plaintext credentials from the BOTSv3 scenario.
