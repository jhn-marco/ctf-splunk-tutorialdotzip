# Splunk Tutorial: Investigation Write-up

A public collection of Splunk investigations on the synthetic **Buttercup Games** (`tutorial`) dataset — a graded progression from SPL fundamentals (index/sourcetype discovery, filtering, aggregation, deduplication) into data analysis (`eval`, derived fields, regex extraction, extraction validation, top-N ranking).

Each assignment folder in [assignments/](assignments/) holds the assignment brief, a saved `.spl` query, a structured investigation report, and screenshot evidence. The deep dives below combine each saved query with its explanation, findings, verdict, limitations, recommendations, and every screenshot. The separate [botsv3-write-up.md](../splunkbotsv3/botsv3-write-up.md) covers the BOTSv3 Capture the Flag track.

## Reproducing this work

Download [tutorialdata.zip](tutorialdata.zip) and load the logs into Splunk's `tutorial` index, then follow the assignments and reports linked below. All links in this document resolve within this repository.

The sections below are generated from the investigation tickets.
