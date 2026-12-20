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
