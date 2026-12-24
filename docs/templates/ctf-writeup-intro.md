# BOTSv3 Capture the Flag: Investigation Write-up

The **Capture the Flag** track applies the assignment workflow to the BOTSv3 Frothly incident: 58 questions spanning AWS/CloudTrail/S3/IAM, email and phishing, web activity, Windows process/registry telemetry, and DNS/network evidence. Unlike the guided assignments, these questions give only a prompt and an exact-match flag; you have to pick the right data source, pivot on indicators, and validate counts yourself.

## Methodology

1. **Orient on the data** — identify which sourcetype and index hold the relevant telemetry before chasing a specific answer.
2. **Pivot and correlate** — move from one indicator (an IAM user, a sender address, a host, a process) to related events across AWS, email, web, and endpoint logs.
3. **Validate before submitting** — check counts and field extractions so a plausible guess doesn't cost a submission.
4. **Document the technique** — a report is optional to solve, but saving an SPL query or a short technique description before submitting earns the 5-point bonus. Paid hints cost 10% / 25% / 40% of base points and require enough available earned points (`earned − hint spend`), so they are a deliberate trade-off.

The assignment write-up is kept separately in [WRITEUP.md](WRITEUP.md). The sections below are generated from CTF progress and separate **Solved points (net)**, **Hint spend**, and **Available to spend**. Edit this intro or `docs/templates/ctf-writeup-outro.md` for framing; the generator replaces only the marked auto section.
