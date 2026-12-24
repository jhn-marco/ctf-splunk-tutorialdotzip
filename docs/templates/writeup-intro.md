# Splunk Investigation Workspace: Assignment Write-up

I built a small, self-contained Go + JavaScript workspace to practice Splunk investigations the way a SOC analyst actually works: start with a data inventory, build and validate SPL queries, capture screenshot evidence, write up findings and recommendations, and keep every artefact version-controlled.

This document covers the **structured assignment track** — a graded progression from SPL fundamentals (index/sourcetype discovery, filtering, aggregation, deduplication) into data analysis (`eval`, derived fields, regex extraction, extraction validation, top-N ranking). Each ticket stores the assignment brief, a saved `.spl` query, a structured investigation report, and screenshots. The deep dives below combine each saved query with its explanation, findings, verdict, limitations, recommendations, and every screenshot. The separate [CTF_WRITEUP.md](CTF_WRITEUP.md) covers the BOTSv3 Capture the Flag track.

## Workflow

Every investigation follows the same loop: **inventory the data → identify the relevant sourcetype and fields → narrow with filters → aggregate or extract → validate the result → document it with SPL, evidence, findings, and a verdict**. Saving a ticket automatically commits and pushes the work, so the Git history is a chronological record of the investigation.

The sections below are generated from the current assignment tickets. Edit this intro or `docs/templates/writeup-outro.md` for framing; the generator replaces only the marked auto section.
