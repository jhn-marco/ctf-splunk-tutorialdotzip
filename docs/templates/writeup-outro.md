## Engineering notes

The workspace is a single zero-dependency Go binary with an embedded UI. A few choices make the investigation habit stick:

- **Filesystem as source of truth.** Tickets are plain directories of markdown, SPL, JSON status, and screenshots, readable and diffable outside the app. Legacy combined reports remain supported for backward compatibility.
- **Evidence-aware workflow.** Screenshots are stored per ticket with deduplication and orphan cleanup; submitting an assignment requires an SPL query, findings, and at least one screenshot.
- **Git-backed workflow.** Each save, status change, or screenshot stages only the affected ticket (plus the generated write-ups), commits with a descriptive message, and pushes the current branch.

See [ARCHITECTURE.md](ARCHITECTURE.md) for the component diagram and request flow.

## Reflection & next steps

Working through these assignments reinforced that the hard part of an investigation is rarely the final search — it is knowing what data exists, checking that field extractions are complete, and producing evidence someone else can reproduce. Next steps are extending the assignment set to levels 3–5 (intermediate/advanced SPL and production simulations) and adding automated validation of evidence references before a ticket can be closed.

## Run locally

```bash
go run ./cmd/ticketing   # http://127.0.0.1:8080
go test ./...            # integration tests
```

Set `TICKETS_DIR`, `CTF_CONTENT_DIR`, or `PORT` to use alternate locations.
