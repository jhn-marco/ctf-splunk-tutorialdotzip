# BOTSv3 Capture the Flag: Investigation Write-up

The **Capture the Flag** track applies the assignment workflow to the BOTSv3 Frothly incident: 58 questions spanning AWS/CloudTrail/S3/IAM, email and phishing, web activity, Windows process/registry telemetry, and DNS/network evidence. Unlike the guided assignments, these questions give only a prompt and an exact-match flag; you have to pick the right data source, pivot on indicators, and validate counts yourself.

## Methodology

1. **Orient on the data** — identify which sourcetype and index hold the relevant telemetry before chasing a specific answer.
2. **Pivot and correlate** — move from one indicator (an IAM user, a sender address, a host, a process) to related events across AWS, email, web, and endpoint logs.
3. **Validate before submitting** — check counts and field extractions so a plausible guess doesn't cost a submission.
4. **Document the technique** — a report is optional to solve, but saving an SPL query or a short technique description before submitting earns the 5-point bonus. Paid hints cost 10% / 25% / 40% of base points and require enough available earned points (`earned − hint spend`), so they are a deliberate trade-off.

The assignment write-up is kept separately in [WRITEUP.md](WRITEUP.md). The sections below are generated from CTF progress and separate **Solved points (net)**, **Hint spend**, and **Available to spend**. Edit this intro or `docs/templates/ctf-writeup-outro.md` for framing; the generator replaces only the marked auto section.

<!-- BEGIN AUTO-GENERATED CTF CONTENT — edit docs/templates/ctf-writeup-intro.md or docs/templates/ctf-writeup-outro.md instead -->

## Scoreboard

| Metric | Value |
| --- | --- |
| Questions | 58 |
| Max points | 23340 |
| Solved | 1 |
| Solved points (net) | 50 |
| Hint spend | 110 |
| Available to spend | 0 |

### Solved questions

| # | Question | Points | Bonus | Hints | Solved |
| --- | --- | ---: | ---: | ---: | --- |
| 1 | This is a simple question to get you familiar with submitting answers. What is the name of the company that ma… | 50 | 0 | 0 | 2026-12-23 |

### Investigation notes

No reports or evidence files attached to solved questions yet. Add a report to a CTF question to earn the 5-point technique bonus and link it here.

### Hint investment

| Question | Hints used | Points deducted | Status |
| --- | ---: | ---: | --- |
| Q200 | 2 | 35 | in progress |
| Q201 | 3 | 75 | in progress |

### Question bank coverage

| Topic family | Questions |
| --- | ---: |
| AWS / CloudTrail / S3 / IAM | 11 |
| Email / phishing | 6 |
| Web / HTTP | 9 |
| Windows / processes / registry | 5 |
| DNS / network | 2 |

<!-- END AUTO-GENERATED CTF CONTENT -->

## Engineering notes

The CTF mode is built into the same zero-dependency Go binary as the assignment workspace:

- **Server-side grading.** Answer keys and hint text stay in server memory and are never sent to the browser before purchase; flags are compared exactly (case-sensitive, whitespace trimmed).
- **Hint economy.** Purchased hints deduct `HintCost` from that question's potential score, require enough available earned points (`earned − hintSpent`), and the UI updates the live potential including any earned technique bonus. The scoreboard labels these separately as **Solved points (net)**, **Hint spend**, and **Available to spend**.
- **Optional report, earned bonus.** A correct flag solves a question without a written report; the 5-point bonus requires an SPL query or technique description in the saved report, so no empty `report.md` is ever created or committed.
- **Git-backed progress.** Each hint purchase, solve, report save, screenshot, or reset commits and pushes the question folder together with these generated write-ups.

See [ARCHITECTURE.md](ARCHITECTURE.md) for the architecture and [WRITEUP.md](WRITEUP.md) for the assignment track. Only a synthetic demo bank (`samples/ctf/`) is published with the repository; the real BOTSv3 answer key is kept local and excluded by `.gitignore`.

## Run locally

```bash
go run ./cmd/ticketing   # http://127.0.0.1:8080, switch to Capture the Flag
go test ./...            # integration tests
```
