# Splunk Investigation Workspace: Assignments & BOTSv3 CTF

I built a small, self-contained Go + JavaScript workspace to practice Splunk investigations the way a SOC analyst actually works: start with a data inventory, build and validate SPL queries, capture screenshot evidence, write up findings and recommendations, and keep every artefact version-controlled.

The project has two complementary tracks:

- **Structured assignments** — a graded progression from SPL fundamentals (index/sourcetype discovery, filtering, aggregation, deduplication) into data analysis (`eval`, derived fields, regex extraction, extraction validation, top-N ranking). Each ticket stores the assignment brief, a saved `.spl` query, a structured investigation report, and screenshots.
- **BOTSv3 Capture the Flag** — 58 incident-response questions spanning AWS/CloudTrail/S3/IAM, email and phishing, web activity, Windows process/registry telemetry, and DNS/network evidence, served by a custom grading engine with paywalled hints and optional technique bonuses.

## Workflow

Every investigation follows the same loop: **inventory the data → identify the relevant sourcetype and fields → narrow with filters → aggregate or extract → validate the result → document it with SPL, evidence, findings, and a verdict**. Saving a ticket or submitting a flag automatically commits and pushes the work, so the Git history is a chronological record of the investigation.

The sections below are generated automatically from the current tickets and CTF progress; the framing in this introduction and the closing notes is maintained separately in `docs/writeup-intro.md` and `docs/writeup-outro.md`.

<!-- BEGIN AUTO-GENERATED CONTENT — edit docs/writeup-intro.md or docs/writeup-outro.md instead -->

## Assignment progress

12 of 13 assignments closed with a saved report and evidence.

| ID | Assignment | Level | Status | Submitted | Query | Report |
| --- | --- | --- | --- | --- | --- | --- |
| A01 | Build a Data Inventory of the Newly Onboarded Log Sources | 1 - SPL Fundamentals | closed | 2026-12-19 | [SPL](../tickets/level-01/a01-build-a-data-inventory-of-the-newly-onboarded-log-sources/A01_explore_available_events.spl) | [Report](../tickets/level-01/a01-build-a-data-inventory-of-the-newly-onboarded-log-sources/report.md) |
| A02 | Find "Page Not Found" Errors on the Web Servers | 1 - SPL Fundamentals | closed | 2026-12-19 | [SPL](../tickets/level-01/a02-find-page-not-found-errors-on-the-web-servers/A02_web_404_errors.spl) | [Report](../tickets/level-01/a02-find-page-not-found-errors-on-the-web-servers/report.md) |
| A03 | Limit the 404 Search to a Single Day | 1 - SPL Fundamentals | closed | 2026-12-20 | [SPL](../tickets/level-01/a03-limit-the-404-search-to-a-single-day/A03_404_single_day.spl) | [Report](../tickets/level-01/a03-limit-the-404-search-to-a-single-day/report.md) |
| A04 | Find Server Errors on Two Web Servers, Excluding Search Engine Crawlers | 1 - SPL Fundamentals | closed | 2026-12-20 | [SPL](../tickets/level-01/a04-find-server-errors-on-two-web-servers-excluding-search-engine-crawlers/A04_server_errors_www1_www2.spl) | [Report](../tickets/level-01/a04-find-server-errors-on-two-web-servers-excluding-search-engine-crawlers/report.md) |
| A05 | Build a Clean Table of Failed Purchase Attempts | 1 - SPL Fundamentals | closed | 2026-12-20 | [SPL](../tickets/level-01/a05-build-a-clean-table-of-failed-purchase-attempts/A05_failed_purchases_table.spl) | [Report](../tickets/level-01/a05-build-a-clean-table-of-failed-purchase-attempts/report.md) |
| A06 | Find the 10 Largest Successful Responses on www3 | 1 - SPL Fundamentals | closed | 2026-12-21 | [SPL](../tickets/level-01/a06-find-the-10-largest-successful-responses-on-www3/A06_largest_responses_www3.spl) | [Report](../tickets/level-01/a06-find-the-10-largest-successful-responses-on-www3/report.md) |
| A07 | Summarize HTTP Status Codes per Web Server | 1 - SPL Fundamentals | closed | 2026-12-21 | [SPL](../tickets/level-01/a07-summarize-http-status-codes-per-web-server/A07_status_summary_by_server.spl) | [Report](../tickets/level-01/a07-summarize-http-status-codes-per-web-server/report.md) |
| A08 | List Each Visitor Affected by a Failed Purchase, Once | 1 - SPL Fundamentals | closed | 2026-12-21 | [SPL](../tickets/level-01/a08-list-each-visitor-affected-by-a-failed-purchase-once/A08_unique_failed_purchase_visitors.spl) | [Report](../tickets/level-01/a08-list-each-visitor-affected-by-a-failed-purchase-once/report.md) |
| A09 | Convert Response Sizes to Kilobytes and Flag Large Responses on www1 | 2 - Data Analysis | closed | 2026-12-21 | [SPL](../tickets/level-02/a09-convert-response-sizes-to-kilobytes-and-flag-large-responses-on-www1/A09_response_size_classification.spl) | [Report](../tickets/level-02/a09-convert-response-sizes-to-kilobytes-and-flag-large-responses-on-www1/report.md) |
| A10 | Find Unusually Small Successful Responses on www2 | 2 - Data Analysis | closed | 2026-12-21 | [SPL](../tickets/level-02/a10-find-unusually-small-successful-responses-on-www2/A10_small_responses_www2.spl) | [Report](../tickets/level-02/a10-find-unusually-small-successful-responses-on-www2/report.md) |
| A11 | Prepare a Report-Ready Table of 503 Errors on www1 | 2 - Data Analysis | closed | 2026-12-21 | [SPL](../tickets/level-02/a11-prepare-a-report-ready-table-of-503-errors-on-www1/A11_report_ready_503_table.spl) | [Report](../tickets/level-02/a11-prepare-a-report-ready-table-of-503-errors-on-www1/report.md) |
| A12 | Extract the Username and Source IP from Failed SSH Logins | 2 - Data Analysis | closed | 2026-12-22 | [SPL](../tickets/level-02/a12-extract-the-username-and-source-ip-from-failed-ssh-logins/A12_extract_ssh_user_and_ip.spl) | [Report](../tickets/level-02/a12-extract-the-username-and-source-ip-from-failed-ssh-logins/report.md) |
| A13 | Validate and Summarize the Vendor Sales Log Fields | 2 - Data Analysis | draft |  | [SPL](../tickets/level-02/a13-validate-and-summarize-the-vendor-sales-log-fields/A13_validate_vendor_sales.spl) | [Report](../tickets/level-02/a13-validate-and-summarize-the-vendor-sales-log-fields/report.md) |

## Selected investigation deep dives

### A01 — Build a Data Inventory of the Newly Onboarded Log Sources

Establishes a data inventory before any hunt: groups events by index, sourcetype, source, and host with counts and time coverage (`stats`, `convert ctime`).

```spl
index=tutorial earliest=0
| stats count as event_count 
        min(_time) as earliest_event
        max(_time) as latest_event
        by index, sourcetype, source, host
| convert ctime(earliest_event),
          ctime(latest_event)
| sort - event_count
```

Evidence: ![A01 search results](../tickets/level-01/a01-build-a-data-inventory-of-the-newly-onboarded-log-sources/screenshots/01.png)

### A05 — Build a Clean Table of Failed Purchase Attempts

Isolates failed purchase attempts with wildcard status and URI-query filters, then projects a clean evidence table (`table`).

```spl
index=tutorial sourcetype="access_combined_wcookie" status=5* uri_query="*action=purchase*"
| table  _time, host, clientip, action, status, bytes
```

Evidence: ![A05 search results](../tickets/level-01/a05-build-a-clean-table-of-failed-purchase-attempts/screenshots/01.png)

### A09 — Convert Response Sizes to Kilobytes and Flag Large Responses on www1

Derives response sizes in KB and classifies large responses with `eval`/`if`, then summarizes the breakdown with `stats count BY`.

```spl
--- Query 1 ---
index=tutorial sourcetype="access_combined_wcookie" host=www1
| eval response_kb=round(bytes/1024, 2), size_label=if(bytes>3072, "large", "normal")
| sort 15 - bytes
| table _time, uri_path, bytes, response_kb, size_label

--- Query 2 ---
index=tutorial sourcetype="access_combined_wcookie" host=www1
| eval response_kb=round(bytes/1024, 2), size_label=if(bytes>3072, "large", "normal")
| sort 15 - bytes
| table _time, uri_path, bytes, response_kb, size_label

--- Query 3 ---
index=tutorial sourcetype="access_combined_wcookie" host=www1
| eval size_label=if(bytes>3072, "large", "normal")
| stats count BY size_label
```

Evidence: ![A09 search results](../tickets/level-02/a09-convert-response-sizes-to-kilobytes-and-flag-large-responses-on-www1/screenshots/01.png)

### A12 — Extract the Username and Source IP from Failed SSH Logins

Extracts username and source IP from raw SSH text with `rex`, validates extraction completeness with `isnull`, and ranks the top offending IPs.

```spl
--- Query 1 ---
index=tutorial sourcetype=secure-2 host IN (www1, www2, www3) "Failed password"
| rex "(?i)failed password for (?:invalid user )?(?<ssh_user>\S+) from (?<ssh_src_ip>\d{1,3}(?:\.\d{1,3}){3})"
| head 10
| table _time, host, ssh_user, ssh_src_ip

--- Query 2 ---
index=tutorial sourcetype=secure-2 host IN (www1, www2, www3) "Failed password"
| rex "(?i)failed password for (?:invalid user )?(?<ssh_user>\S+) from (?<ssh_src_ip>\d{1,3}(?:\.\d{1,3}){3})"
| where isnull(ssh_user) OR isnull(ssh_src_ip)

--- Query 3 ---
index=tutorial sourcetype=secure-2 host IN (www1, www2, www3) "Failed password"
| rex "(?i)failed password for (?:invalid user )?(?<ssh_user>\S+) from (?<ssh_src_ip>\d{1,3}(?:\.\d{1,3}){3})"
| stats count BY ssh_src_ip
| sort - count
| head 10
```

Evidence: ![A12 search results](../tickets/level-02/a12-extract-the-username-and-source-ip-from-failed-ssh-logins/screenshots/01.png)

## Capture the Flag (BOTSv3)

| Metric | Value |
| --- | --- |
| Questions | 58 |
| Max points | 23340 |
| Points earned | 50 |
| Solved | 1 |
| Points spent on hints | 110 |

### Solved questions

| # | Question | Points | Bonus | Hints | Solved |
| --- | --- | ---: | ---: | ---: | --- |
| 1 | This is a simple question to get you familiar with submitting answers. What is the name of the company that ma… | 50 | 0 | 0 | 2026-12-23 |

### Question bank coverage

| Topic family | Questions |
| --- | ---: |
| AWS / CloudTrail / S3 / IAM | 11 |
| Email / phishing | 6 |
| Web / HTTP | 9 |
| Windows / processes / registry | 5 |
| DNS / network | 2 |

<!-- END AUTO-GENERATED CONTENT -->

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
