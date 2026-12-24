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
