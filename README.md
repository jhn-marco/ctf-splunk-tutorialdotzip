# splunk-investigation-reports

A small local ticketing app for writing Splunk investigation reports.

## Running

- Ensure the tickets folder exists (this repo includes `tickets/`).
- Run from the repo root:

```bash
go run .
```

By default the app uses the `tickets/` folder in this repo. To use a different location, set `TICKETS_DIR` to an existing directory before running.

Tickets are stored as `tickets/<level>/<ticket>/report.md` (plus screenshots). The app will not create the tickets folder automatically.
