# BOTSv3 Capture the Flag: Investigation Write-up

The **Capture the Flag** track applies the same investigation workflow to the BOTSv3 Frothly incident: 58 questions spanning AWS/CloudTrail/S3/IAM, email and phishing, web activity, Windows process/registry telemetry, and DNS/network evidence. The question prompts are available in [questions.csv](questions.csv); exact-match flags are graded locally and never published.

## Methodology

1. **Orient on the data** — identify which sourcetype and index hold the relevant telemetry before chasing a specific answer.
2. **Pivot and correlate** — move from one indicator (an IAM user, a sender address, a host, a process) to related events across AWS, email, web, and endpoint logs.
3. **Validate before submitting** — check counts and field extractions so a plausible guess doesn't cost a submission.
4. **Document the technique** — a report is optional to solve, but saving an SPL query or a short technique description before submitting earns the 5-point bonus. Hints are free and revealed one at a time; they never reduce your score.

The tutorial write-up is kept separately in [tutorial-write-up.md](../splunktutorial/tutorial-write-up.md). The sections below are generated from CTF progress and show **Solved points** and hints revealed.
