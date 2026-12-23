# Splunk Investigation Workspace: Assignments & BOTSv3 CTF

I built a small, self-contained Go + JavaScript workspace to practice Splunk investigations the way a SOC analyst actually works: start with a data inventory, build and validate SPL queries, capture screenshot evidence, write up findings and recommendations, and keep every artefact version-controlled.

The project has two complementary tracks:

- **Structured assignments** — a graded progression from SPL fundamentals (index/sourcetype discovery, filtering, aggregation, deduplication) into data analysis (`eval`, derived fields, regex extraction, extraction validation, top-N ranking). Each ticket stores the assignment brief, a saved `.spl` query, a structured investigation report, and screenshots.
- **BOTSv3 Capture the Flag** — 58 incident-response questions spanning AWS/CloudTrail/S3/IAM, email and phishing, web activity, Windows process/registry telemetry, and DNS/network evidence, served by a custom grading engine with paywalled hints and optional technique bonuses.

## Workflow

Every investigation follows the same loop: **inventory the data → identify the relevant sourcetype and fields → narrow with filters → aggregate or extract → validate the result → document it with SPL, evidence, findings, and a verdict**. Saving a ticket or submitting a flag automatically commits and pushes the work, so the Git history is a chronological record of the investigation.

The sections below are generated automatically from the current tickets and CTF progress; the framing in this introduction and the closing notes is maintained separately in `docs/writeup-intro.md` and `docs/writeup-outro.md`.
