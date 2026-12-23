## Engineering notes

The workspace is a single zero-dependency Go binary with an embedded UI. A few design choices worth calling out:

- **Server-side grading.** CTF answers and hint text stay in server memory and are never sent to the browser before purchase; flags are compared exactly (case-sensitive, whitespace trimmed).
- **Hint economy.** Purchased hints deduct 10% / 25% / 40% of a question's base points, matching the official BOTSv3 rules, and the UI updates the potential score live.
- **Optional report, earned bonus.** A correct flag solves a question without a written report, while the 5-point technique bonus requires an SPL query or technique description in the saved report — so no empty `report.md` is ever created or committed.
- **Filesystem as source of truth.** Tickets are plain directories of markdown, SPL, JSON progress, and screenshots, readable and diffable outside the app. Legacy combined reports remain supported for backward compatibility.
- **Git-backed workflow.** Each save, hint purchase, solve, screenshot, or reset stages only the affected ticket (plus this generated write-up), commits with a descriptive message, and pushes the current branch.

See [ARCHITECTURE.md](ARCHITECTURE.md) for the component diagram and request flow. Only a synthetic demo bank (`samples/ctf/`) is published with the repository; the real BOTSv3 answer key is kept local and excluded by `.gitignore`.

## Reflection & next steps

Working through these assignments reinforced that the hard part of an investigation is rarely the final search — it is knowing what data exists, checking that field extractions are complete, and producing evidence someone else can reproduce. Next steps are extending the assignment set to levels 3–5 (intermediate/advanced SPL and production simulations), converting recurring queries into detections, and adding automated validation of evidence references before a ticket can be closed.

## Run locally

```bash
go run ./cmd/ticketing   # http://127.0.0.1:8080
go test ./...            # integration tests
```

Set `TICKETS_DIR`, `CTF_CONTENT_DIR`, or `PORT` to use alternate locations.
