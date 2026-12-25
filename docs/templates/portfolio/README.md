# Splunk Investigation Portfolio

A public collection of Splunk investigation reports, SPL queries, and evidence from two tracks:

| Track | Write-up | Content |
| --- | --- | --- |
| **Splunk Tutorial** (Buttercup Games) | [tutorial-write-up.md](splunktutorial/tutorial-write-up.md) | [Assignments & reports](splunktutorial/assignments/), [tutorial dataset](splunktutorial/tutorialdata.zip) |
| **BOTSv3 Capture the Flag** | [botsv3-write-up.md](splunkbotsv3/botsv3-write-up.md) | [CTF reports & evidence](splunkbotsv3/ctf/), [question prompts](splunkbotsv3/questions.csv) |

Open [index.html](index.html) (or the GitHub Pages site for this repository) for a web-based viewer that renders both write-ups with a table of contents and links to the underlying reports and screenshots.

## Reproducing the tutorial

1. Download [splunktutorial/tutorialdata.zip](splunktutorial/tutorialdata.zip) and load the logs into Splunk's `tutorial` index (`www1/`, `www2/`, `www3/`, `vendor_sales/`, `mailsv/`).
2. Follow the assignments and reports in [splunktutorial/assignments/](splunktutorial/assignments/); the generated [tutorial-write-up.md](splunktutorial/tutorial-write-up.md) summarizes each investigation with its SPL query, findings, and screenshots.

## Notes

- This repository is an automatically synced public copy of investigation outputs; it contains no CTF answer keys or hint text.
- `splunkbotsv3/questions.csv` contains question prompts only.
