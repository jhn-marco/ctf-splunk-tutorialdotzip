## Engineering notes

The CTF mode is built into the same zero-dependency Go binary as the assignment workspace:

- **Server-side grading.** Answer keys and hint text stay in server memory and are never sent to the browser before reveal; flags are compared exactly (case-sensitive, whitespace trimmed).
- **Free hints.** Hints are revealed one at a time at no point cost and never deduct from a question's score; the UI shows the live potential including any earned technique bonus. The scoreboard reports **Solved points** and the number of hints revealed.
- **Optional report, earned bonus.** A correct flag solves a question without a written report; the 5-point bonus requires an SPL query or technique description in the saved report, so no empty `report.md` is ever created or committed.
- **Git-backed progress.** Each hint reveal, solve, report save, screenshot, or reset commits and pushes the question folder together with these generated write-ups.

See [ARCHITECTURE.md](ARCHITECTURE.md) for the architecture and [WRITEUP.md](WRITEUP.md) for the assignment track. The real BOTSv3 answer key is stored in `ctf/` for local server-side grading and is never mirrored into the published write-ups; `samples/ctf/` provides synthetic demo data for tests.

## Run locally

```bash
go run ./cmd/ticketing   # http://127.0.0.1:8080, switch to Capture the Flag
go test ./...            # integration tests
```
