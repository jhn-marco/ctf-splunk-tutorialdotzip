# Splunk Investigation Workspace: Assignment Write-up

I built a small, self-contained Go + JavaScript workspace to practice Splunk investigations the way a SOC analyst actually works: start with a data inventory, build and validate SPL queries, capture screenshot evidence, write up findings and recommendations, and keep every artefact version-controlled.

This document covers the **structured assignment track** — a graded progression from SPL fundamentals (index/sourcetype discovery, filtering, aggregation, deduplication) into data analysis (`eval`, derived fields, regex extraction, extraction validation, top-N ranking). Each ticket stores the assignment brief, a saved `.spl` query, a structured investigation report, and screenshots. The deep dives below combine each saved query with its explanation, findings, verdict, limitations, recommendations, and every screenshot. The separate [CTF_WRITEUP.md](CTF_WRITEUP.md) covers the BOTSv3 Capture the Flag track.

## Workflow

Every investigation follows the same loop: **inventory the data → identify the relevant sourcetype and fields → narrow with filters → aggregate or extract → validate the result → document it with SPL, evidence, findings, and a verdict**. Saving a ticket automatically commits and pushes the work, so the Git history is a chronological record of the investigation.

The sections below are generated from the current assignment tickets. Edit this intro or `docs/templates/writeup-outro.md` for framing; the generator replaces only the marked auto section.

<!-- BEGIN AUTO-GENERATED CONTENT — edit docs/templates/writeup-intro.md or docs/templates/writeup-outro.md instead -->

## Assignment progress

15 of 15 assignments closed with a saved report and evidence.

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
| A13 | Validate and Summarize the Vendor Sales Log Fields | 2 - Data Analysis | closed | 2026-12-24 | [SPL](../tickets/level-02/a13-validate-and-summarize-the-vendor-sales-log-fields/A13_validate_vendor_sales.spl) | [Report](../tickets/level-02/a13-validate-and-summarize-the-vendor-sales-log-fields/report.md) |
| A14 | Measure How Many Different Usernames Each Source IP Tried | 2 - Data Analysis | closed | 2026-12-26 | [SPL](../tickets/level-02/a14-measure-how-many-different-usernames-each-source-ip-tried/A14_distinct_usernames_per_ip.spl) | [Report](../tickets/level-02/a14-measure-how-many-different-usernames-each-source-ip-tried/report.md) |
| A15 | Chart Server Errors Over Time on the Web Servers | 2 - Data Analysis | closed | 2026-12-26 | [SPL](../tickets/level-02/a15-chart-server-errors-over-time-on-the-web-servers/A15_server_errors_over_time.spl) | [Report](../tickets/level-02/a15-chart-server-errors-over-time-on-the-web-servers/report.md) |

## Investigation deep dives

### A01 — Build a Data Inventory of the Newly Onboarded Log Sources

**Status:** closed · submitted 2026-12-19 · [Report](../tickets/level-01/a01-build-a-data-inventory-of-the-newly-onboarded-log-sources/report.md)

Establishes a data inventory before any hunt: groups events by index, sourcetype, source, and host with counts and time coverage (`stats`, `convert ctime`).

**SPL query**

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

**Query explanation**

- index=tutorial earliest=0 searches the tutorial index over all time. No wildcards on sourcetype or source.
- stats count, min(_time), max(_time) BY index, sourcetype, source, host makes one row per combination and gives its event count, first event and last event.
- convert ctime(...) changes the epoch times into readable dates.
- sort - "event count" puts the largest sources first.

**Evidence (2 screenshots)**

| Screenshot 1 | Screenshot 2 |
| --- | --- |
| ![A01 screenshot 01.png](../tickets/level-01/a01-build-a-data-inventory-of-the-newly-onboarded-log-sources/screenshots/01.png) | ![A01 screenshot 02.png](../tickets/level-01/a01-build-a-data-inventory-of-the-newly-onboarded-log-sources/screenshots/02.png) |

**Findings**

Fact: The data has 8 sources in 1 index (tutorial), 3 sourcetypes (vendor_sales, access_combined_wcookie, secure-2) and 5 hosts (vendor_sales, www1, www2, www3, mailsv)
Conclusion: The data covers one week of web, authentication and sales logs and can support analysis of those. Field names still need to be verified.

**Recommendations**

The platform team should save this inventory as a data catalog

### A02 — Find "Page Not Found" Errors on the Web Servers

**Status:** closed · submitted 2026-12-19 · [Report](../tickets/level-01/a02-find-page-not-found-errors-on-the-web-servers/report.md)

Find all web access events with HTTP status 404 in index tutorial (time range: All time), so the web team knows how many "page not found" events exist.

**SPL query**

```spl
index=tutorial sourcetype=access_combined_wcookie status=404
```

**Query explanation**

- index=tutorial limits the search to the index found in A01.
- sourcetype=access_combined_wcookie keeps only the web access logs and excludes the authentication and vendor logs.
- status=404 filters on the status field, not on a free-text number, so only events with that status are returned.
- Time range: All time.

**Evidence (1 screenshot)**

| Screenshot 1 |
| --- |
| ![A02 screenshot 01.png](../tickets/level-01/a02-find-page-not-found-errors-on-the-web-servers/screenshots/01.png) |

**Findings**

Fact: The field sidebar shows a status field. In the raw text, the code 404 appears after the quoted request (for example HTTP 1.1" 404 240), but there is no status= label. The field exists because Splunk extracted it.
Conclusion: The search isolates 404 events from the web access logs. Customer complaints are backed by 690 logged events.

**Detection limitations**

The search only counts events logged with status 404, so "page not found" errors that the server logged with a different status code would be missed.

**Recommendations**

The web team should review these 690 events to find which pages are affected, because the count confirms the problem is real.

### A03 — Limit the 404 Search to a Single Day

**Status:** closed · submitted 2026-12-20 · [Report](../tickets/level-01/a03-limit-the-404-search-to-a-single-day/report.md)

Find web access events with HTTP status 404 on 28 November 2026 in index tutorial (time picker: All time, window set inside the search), so the web team knows whether errors were noticeable on promotion day.

**SPL query**

```spl
index=tutorial sourcetype="access_combined_wcookie" status=404 earliest="11/28/2026:00:00:00" latest="11/29/2026:00:00:00"
```

**Query explanation**

- index=tutorial limits the search to the index found in A01.
- sourcetype="access_combined_wcookie" keeps only the web access logs.
- status=404 filters on the status field.
- earliest="11/28/2026:00:00:00" starts the window at 00:00:00 on 28 November 2026.
- latest="11/29/2026:00:00:00" ends the window at 00:00:00 on 29 November 2026. The end time is not included, so the window covers exactly one day.
- The time picker is set to All time. The time terms in the search take precedence over it.

**Evidence (3 screenshots)**

| Screenshot 1 | Screenshot 2 | Screenshot 3 |
| --- | --- | --- |
| ![A03 screenshot 01.png](../tickets/level-01/a03-limit-the-404-search-to-a-single-day/screenshots/01.png) | ![A03 screenshot 02.png](../tickets/level-01/a03-limit-the-404-search-to-a-single-day/screenshots/02.png) | ![A03 screenshot 03.png](../tickets/level-01/a03-limit-the-404-search-to-a-single-day/screenshots/03.png) |

**Findings**

the search with earliest and latest, the All time picker and the 105 event count, from the job status line.
The A02 search with the time picker set to Last 7 days returns 0 events (window 12/12/26 6:00 PM to 12/19/26 6:39 PM)

**Recommendations**

The web team should compare this count with other days before deciding whether the promotion caused a noticeable increase, because 105 alone gives no baseline.

### A04 — Find Server Errors on Two Web Servers, Excluding Search Engine Crawlers

**Status:** closed · submitted 2026-12-20 · [Report](../tickets/level-01/a04-find-server-errors-on-two-web-servers-excluding-search-engine-crawlers/report.md)

Find web access events with a 5xx status on www1 and www2 in index tutorial (time range: All time), excluding Googlebot, so the operations team can see how many errors affect real visitors.

**SPL query**

```spl
index=tutorial sourcetype="access_combined_wcookie" status=5* (host=www1 OR host=www2) NOT "Googlebot"
```

**Query explanation**

- index=tutorial and sourcetype="access_combined_wcookie" limit the search to the web access logs.
- status=5* matches any status starting with 5, so the codes are not listed one by one.
- (host=www1 OR host=www2) keeps only the two hosts. The parentheses group the OR so it applies only to the host condition.
- NOT "Googlebot" removes events whose raw text contains Googlebot. Keyword matching ignores case.
- Time range: All time.

**Evidence (1 screenshot)**

| Screenshot 1 |
| --- |
| ![A04 screenshot 01.png](../tickets/level-01/a04-find-server-errors-on-two-web-servers-excluding-search-engine-crawlers/screenshots/01.png) |

**Findings**

Conclusion: 1,307 server error events on www1 and www2 are not attributed to Googlebot.

**Detection limitations**

The result is called "real visitors" only by assumption. I did not verify that the remaining events are all human traffic.

**Recommendations**

The operations team should review the status values and hosts in these events next, because the count alone does not show where the errors come from.

### A05 — Build a Clean Table of Failed Purchase Attempts

**Status:** closed · submitted 2026-12-20 · [Report](../tickets/level-01/a05-build-a-clean-table-of-failed-purchase-attempts/report.md)

Isolates failed purchase attempts with wildcard status and URI-query filters, then projects a clean evidence table (`table`).

**SPL query**

```spl
index=tutorial sourcetype="access_combined_wcookie" status=5* uri_query="*action=purchase*"
| table  _time, host, clientip, action, status, bytes
```

**Query explanation**

- index=tutorial sourcetype="access_combined_wcookie" limits the search to the web access logs.
- status=5* filters on the status field and matches any code starting with 5.
- action=purchase filters on the action field, not on a free-text keyword.
- | table _time, host, clientip, action, status, bytes keeps only these six fields as columns, in this order, one row per event.
- I did not use fields, because table already selects and orders the columns.
- Time range: All time.

**Evidence (1 screenshot)**

| Screenshot 1 |
| --- |
| ![A05 screenshot 01.png](../tickets/level-01/a05-build-a-clean-table-of-failed-purchase-attempts/screenshots/01.png) |

**Findings**

My earlier search used action=purchase and returned 365 rows. This search returns 321, which is 44 fewer. I did not investigate the cause. I assume the action field is also set from other parts of the URL, but I have not verified this.

**Detection limitations**

uri_query="*action=purchase*" is a string match on the URL query. It would also match values such as action=purchase_history or xaction=purchase, and it misses purchase events where uri_query was not extracted.

**Recommendations**

The analyst should compare this search with the action=purchase version to find the 44 events that differ, because the two filters give different counts.

### A06 — Find the 10 Largest Successful Responses on www3

**Status:** closed · submitted 2026-12-21 · [Report](../tickets/level-01/a06-find-the-10-largest-successful-responses-on-www3/report.md)

Find the 10 largest successful (status 200) responses on www3 in index tutorial (time range: All time), largest first, and show them as a six-column table for the infrastructure team.

**SPL query**

```spl
index=tutorial sourcetype="access_combined_wcookie" status=200 host=www3
| sort 10 - bytes
| table _time, host, clientip, status, bytes, uri_path
```

**Query explanation**

- index=tutorial sourcetype="access_combined_wcookie" status=200 host=www3 limits the search to successful web access events on www3, using field filters.
- | sort 10 - bytes sorts by bytes from largest to smallest (the - sets the direction) and keeps only the first 10 results. The 10 replaces head, so I did not use head.
- | table _time, host, clientip, status, bytes, uri_path keeps only these six fields as columns, in this order.
- Time range: All time.

**Evidence (1 screenshot)**

| Screenshot 1 |
| --- |
| ![A06 screenshot 01.png](../tickets/level-01/a06-find-the-10-largest-successful-responses-on-www3/screenshots/01.png) |

**Findings**

Conclusion: The largest successful responses on www3 are 3997 to 4000 bytes. The values are very close together, so the top 10 shows little separation between pages.

**Recommendations**

The analyst should review the tie at the cut-off before treating this as the final top 10.

### A07 — Summarize HTTP Status Codes per Web Server

**Status:** closed · submitted 2026-12-21 · [Report](../tickets/level-01/a07-summarize-http-status-codes-per-web-server/report.md)

Count web access events for each host and status code combination in index tutorial (time range: All time), sorted largest first, so the operations manager gets a one-table health overview of the three web servers.

**SPL query**

```spl
index=tutorial sourcetype="access_combined_wcookie"
| stats count as event_count by host, status
| sort - event_count
```

**Query explanation**

- index=tutorial sourcetype="access_combined_wcookie" limits the search to the web access logs from all three web servers.
- stats count AS event_count BY host, status makes one row per host and status combination and counts the events in each. Its output is a new table, so the original events and fields are no longer available after it.
- sort - event_count orders the rows by count, largest first.

**Evidence (1 screenshot)**

| Screenshot 1 |
| --- |
| ![A07 screenshot 01.png](../tickets/level-01/a07-summarize-http-status-codes-per-web-server/screenshots/01.png) |

**Findings**

Conclusion: www1, www2 and www3 each have a large number of status 200 events (11,835, 11,261 and 11,186 in the visible rows). The next largest groups are far smaller, mostly 503 and 4xx codes in the 246 to 329 range.

**Detection limitations**

The table shows how many events each group has, but hides the individual events. It can't show which URLs, client IPs or times are behind a status code.

**Recommendations**

The operations manager should review the 503 rows on each host, because they are the largest non-200 group in the visible rows

### A08 — List Each Visitor Affected by a Failed Purchase, Once

**Status:** closed · submitted 2026-12-21 · [Report](../tickets/level-01/a08-list-each-visitor-affected-by-a-failed-purchase-once/report.md)

List one row per client IP for web access events with a 5xx status and action=purchase in the query string, in index tutorial (time range: All time), showing each IP's most recent failure, newest first, for the customer support team.

**SPL query**

```spl
index=tutorial sourcetype="access_combined_wcookie" status=5* uri_query="*action=purchase*"
| dedup clientip
| table _time, clientip, host, status, uri_path
```

**Query explanation**

- index=tutorial sourcetype="access_combined_wcookie" limits the search to the web access logs from all three web servers.
- status=5* filters on the status field and matches any code starting with 5.
- uri_query="*action=purchase*" filters on the uri_query field, the same field used in A05 and A06, to keep purchase requests.
- dedup clientip keeps the first event for each client IP. Because the newest is first, that is the most recent failure for each IP.
- table _time, clientip, host, status, uri_path keeps only these five fields, in this order.

**Evidence (1 screenshot)**

| Screenshot 1 |
| --- |
| ![A08 screenshot 01.png](../tickets/level-01/a08-list-each-visitor-affected-by-a-failed-purchase-once/screenshots/01.png) |

**Findings**

Conclusion: 143 distinct client IPs had a failed purchase request. Support can start from the top row, which is the freshest case.

**Detection limitations**

A 5xx status shows a server error. It does not prove the purchase failed for the customer, so support may contact visitors who completed the purchase on a retry.

**Recommendations**

The support team should check each visitor's later activity before contacting them, because a retry may have succeeded.

### A09 — Convert Response Sizes to Kilobytes and Flag Large Responses on www1

**Status:** closed · submitted 2026-12-21 · [Report](../tickets/level-02/a09-convert-response-sizes-to-kilobytes-and-flag-large-responses-on-www1/report.md)

Derives response sizes in KB and classifies large responses with `eval`/`if`, then summarizes the breakdown with `stats count BY`.

**SPL query**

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

**Query explanation**

**Query 1**
- `index=tutorial sourcetype="access_combined_wcookie" host=www1` limits the search to `www1` web access events using field filters.
- `| eval response_kb=round(bytes/1024, 2)` divides `bytes` by 1024 and rounds to two decimals.
- `size_label=if(bytes>3072, "large", "normal")` sets `large` when `bytes` is greater than 3,072, otherwise `normal`.
- `| sort 15 - bytes` orders by `bytes`, largest first, and keeps 15 rows.
- `| table _time, uri_path, bytes, response_kb, size_label` shows the five columns in the required order.

**Query 2**
- The base search is the same. Part B needs its own search because `stats` removes fields it does not use.
- `| eval size_label=if(bytes>3072, "large", "normal")` recreates the label with the same rule.
- `| stats count BY size_label` counts the events in each label.
- Time range: `All time` for both.

**Evidence (3 screenshots)**

| Screenshot 1 | Screenshot 2 | Screenshot 3 |
| --- | --- | --- |
| ![A09 screenshot 01.png](../tickets/level-02/a09-convert-response-sizes-to-kilobytes-and-flag-large-responses-on-www1/screenshots/01.png) | ![A09 screenshot 02.png](../tickets/level-02/a09-convert-response-sizes-to-kilobytes-and-flag-large-responses-on-www1/screenshots/02.png) | ![A09 screenshot 03.png](../tickets/level-02/a09-convert-response-sizes-to-kilobytes-and-flag-large-responses-on-www1/screenshots/03.png) |

**Findings**

Conclusion: 3,254 of 13,628 www1 events (the large group) are over 3 KB. The sample shows the top responses are all 3,999 to 4,000 bytes.

**Recommendations**

The infrastructure team should review the pages in the large group, because 3,254 www1 events are over 3 KB.

### A10 — Find Unusually Small Successful Responses on www2

**Status:** closed · submitted 2026-12-21 · [Report](../tickets/level-02/a10-find-unusually-small-successful-responses-on-www2/report.md)

Find successful (status 200) responses under 1 KB on www2 in index tutorial (time range: All time), count them per page path, and compare a calculated filter with a base-search filter, so the web team can see which pages return tiny respon…

**SPL query**

```spl
--- Query 1 ---
index=tutorial sourcetype="access_combined_wcookie" host=www2 status=200
| eval kb=bytes/1024
| where kb<1

--- Query 2 ---
index=tutorial sourcetype="access_combined_wcookie" host=www2 status=200
| eval kb=bytes/1024
| where kb<1
| stats count BY uri_path
| sort - count

--- Query 3 ---
index=tutorial sourcetype="access_combined_wcookie" host=www2 status=200 bytes<1024
```

**Query explanation**

**Query 1**
- index=tutorial sourcetype="access_combined_wcookie" host=www2 status=200 limits the search to successful www2 web access events, using field filters.
- eval kb=bytes/1024 converts bytes to kilobytes. It is not rounded, so the decision uses the exact value.
- where kb<1 keeps only events where the exact value is below 1 KB.

**Query 2**
- The first three lines are the same as Part A.
- stats count BY uri_path makes one row per page path with its number of small responses.
- sort - count puts the largest count first.

**Query 3**
- The base search adds bytes<1024. It filters on the stored bytes value with no calculation and no pipe.
- Time range: All time for all three.

**Evidence (3 screenshots)**

| Screenshot 1 | Screenshot 2 | Screenshot 3 |
| --- | --- | --- |
| ![A10 screenshot 01.png](../tickets/level-02/a10-find-unusually-small-successful-responses-on-www2/screenshots/01.png) | ![A10 screenshot 02.png](../tickets/level-02/a10-find-unusually-small-successful-responses-on-www2/screenshots/02.png) | ![A10 screenshot 03.png](../tickets/level-02/a10-find-unusually-small-successful-responses-on-www2/screenshots/03.png) |

**Findings**

- Conclusion: 2,430 successful responses on www2 are under 1 KB. /cart.do has the most (785). The two filters give the same result.
- The search covers only status 200 on www2. Small responses with other status codes, or on other hosts, are missed.

**Recommendations**

The analyst should check whether these small responses are normal for those pages before calling them incomplete, because a small size alone does not prove a problem.

### A11 — Prepare a Report-Ready Table of 503 Errors on www1

**Status:** closed · submitted 2026-12-21 · [Report](../tickets/level-02/a11-prepare-a-report-ready-table-of-503-errors-on-www1/report.md)

Return the 20 newest web access events with status 503 on www1 in index tutorial (time range: All time), as a five-column table with readable names and a formatted time, for the operations manager's status email.

**SPL query**

```spl
index=tutorial sourcetype="access_combined_wcookie" host=www1 status=503
| eval Time = strftime(_time, "%Y-%m-%d %H:%M:%S")
| rename  host as "Server", clientip as "Client IP", uri_path as "Page", bytes as "Bytes Sent"
| sort 20 - Time
| table "Time", Server, "Client IP", "Page", "Bytes Sent"
```

**Query explanation**

- index=tutorial sourcetype="access_combined_wcookie" host=www1 status=503 limits the search to 503 events on www1, using field filters.
- sort 20 - _time orders by the real time value, newest first, and keeps 20 rows. It runs before the conversion because _time is still a time value at this point.
- eval Time=strftime(_time, "%Y-%m-%d %H:%M:%S") creates a text field Time formatted as year-month-day hour:minute:second.
- rename host AS Server, clientip AS "Client IP", uri_path AS Page, bytes AS "Bytes Sent" gives the columns their reader-friendly names. Names with spaces are in double quotes.
- table Time, Server, "Client IP", Page, "Bytes Sent" keeps only these five columns, in this order. It uses the new names because the rename has already run.
- Time range: All time.

**Evidence (1 screenshot)**

| Screenshot 1 |
| --- |
| ![A11 screenshot 01.png](../tickets/level-02/a11-prepare-a-report-ready-table-of-503-errors-on-www1/screenshots/01.png) |

**Findings**

Names with spaces: Client IP and Bytes Sent need double quotes in both rename and table. Without quotes, Splunk reads the space as the end of the name. Names without spaces (Time, Server, Page) need no quotes.
Conclusion: The table shows the 20 newest 503 errors on www1 with clear column names and a consistent time format.

**Recommendations**

The operations manager should state the timezone in the email, because the table doesn't show it.

### A12 — Extract the Username and Source IP from Failed SSH Logins

**Status:** closed · submitted 2026-12-22 · [Report](../tickets/level-02/a12-extract-the-username-and-source-ip-from-failed-ssh-logins/report.md)

Extracts username and source IP from raw SSH text with `rex`, validates extraction completeness with `isnull`, and ranks the top offending IPs.

**SPL query**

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

**Query explanation**

**Query 1**
- head 10 keeps 10 events. table shows time, host, username and source IP in that order.

**Query 2**
- where isnull(ssh_user) OR isnull(ssh_src_ip) returns events where either field is missing.

**Query 3**
- stats count BY ssh_src_ip counts events per IP. sort - count puts the largest first. head 10 keeps the top 10.

**Evidence (3 screenshots)**

| Screenshot 1 | Screenshot 2 | Screenshot 3 |
| --- | --- | --- |
| ![A12 screenshot 01.png](../tickets/level-02/a12-extract-the-username-and-source-ip-from-failed-ssh-logins/screenshots/01.png) | ![A12 screenshot 02.png](../tickets/level-02/a12-extract-the-username-and-source-ip-from-failed-ssh-logins/screenshots/02.png) | ![A12 screenshot 03.png](../tickets/level-02/a12-extract-the-username-and-source-ip-from-failed-ssh-logins/screenshots/03.png) |

**Findings**

there is no event has no username or no source IP in "failed password"

**Recommendations**

The security lead should review the top IPs in Part C before taking action, because the counts show volume only, not intent.

### A13 — Validate and Summarize the Vendor Sales Log Fields

**Status:** closed · submitted 2026-12-24 · [Report](../tickets/level-02/a13-validate-and-summarize-the-vendor-sales-log-fields/report.md)

Validate the fields in the vendor sales log (index tutorial, sourcetype vendor_sales, All time). Check that the account ID has a consistent length, and summarize events by code.

**SPL query**

```spl
--- Query 1 ---
index=tutorial sourcetype="vendor_sales"
| head  10
| table _time, VendorID, Code, AcctID

--- Query 2 ---
index=tutorial sourcetype="vendor_sales"
| eval acct_id_length = len(AcctID)
| stats count by  acct_id_length

--- Query 3 ---
index=tutorial sourcetype="vendor_sales"
| stats count by Code
| sort - count
```

**Query explanation**

**Query 1**

- lists the 10 newest events and shows the time, vendor ID, code and account ID, so the field values can be read and compared with the raw text.

**Query 2**

- measures the length of the account ID in every event and counts how many events have each length. It shows whether the account IDs are consistent.

**Query 3**

- counts the events for each code and lists the largest group first. It gives a first summary of the data by code.

**Evidence (3 screenshots)**

| Screenshot 1 | Screenshot 2 | Screenshot 3 |
| --- | --- | --- |
| ![A13 screenshot 01.png](../tickets/level-02/a13-validate-and-summarize-the-vendor-sales-log-fields/screenshots/01.png) | ![A13 screenshot 02.png](../tickets/level-02/a13-validate-and-summarize-the-vendor-sales-log-fields/screenshots/02.png) | ![A13 screenshot 03.png](../tickets/level-02/a13-validate-and-summarize-the-vendor-sales-log-fields/screenshots/03.png) |

### A14 — Measure How Many Different Usernames Each Source IP Tried

**Status:** closed · submitted 2026-12-26 · [Report](../tickets/level-02/a14-measure-how-many-different-usernames-each-source-ip-tried/report.md)

Measure how many failed attempts and how many different usernames each source IP produced on www1, www2 and www3 (index tutorial, All time). Then compare two ways of listing the hosts targeted by the top IP.

**SPL query**

```spl
--- Query 1 ---
index=tutorial host IN (www1, www2, www3) "failed password" sourcetype="secure-2"
| rex "(?i)failed password for (?:invalid user )?(?<user>\S+) from (?<src_ip>\d{1,3}(?:\.\d{1,3}){3})"
| stats count as failed_attempts,
        dc(user) as usernames,
        dc(host) as "number of hosts", by src_ip
| sort 10 - usernames

--- Query 2 ---
index=tutorial host IN (www1, www2, www3) "failed password" sourcetype="secure-2"
| rex "(?i)failed password for (?:invalid user )?(?<user>\S+) from (?<src_ip>\d{1,3}(?:\.\d{1,3}){3})"
| where src_ip == "87.194.216.51"
| stats count as failed_attempts,
        list(host) as list_host
        values(host) as values_host
        by src_ip

--- Query 3 ---
index=tutorial sourcetype="secure-2" host IN (www1, www2, www3) "failed password"
| rex "(?i)failed password for (?:invalid user )?(?<user>\S+) from (?<src_ip>\d{1,3}(?:\.\d{1,3}){3})"
| where src_ip="87.194.216.51"
| stats count BY src_ip, user, host
| sort 0 src_ip, user, host
| stats sum(count) AS failed_attempts,
        list(host) AS hosts,
        list(count) AS attempts_per_host
        BY src_ip, user
| sort - failed_attempts
```

**Query explanation**

**Query 1**

extracts the username and source IP from the raw text, ignoring case. For each IP it counts total attempts, distinct usernames and distinct hosts, then keeps the 10 IPs with the most distinct usernames.

**Query 2**

filters to the top IP from Part A and lists the hosts it hit in two ways. values() returns each host once. list() returns one host per event.

**Query 3**

bonus, this search shows, for IP 87.194.216.51, how many failed attempts each username made and how those attempts split across the three web servers.

**Evidence (3 screenshots)**

| Screenshot 1 | Screenshot 2 | Screenshot 3 |
| --- | --- | --- |
| ![A14 screenshot 01.png](../tickets/level-02/a14-measure-how-many-different-usernames-each-source-ip-tried/screenshots/01.png) | ![A14 screenshot 02.png](../tickets/level-02/a14-measure-how-many-different-usernames-each-source-ip-tried/screenshots/02.png) | ![A14 screenshot 03.png](../tickets/level-02/a14-measure-how-many-different-usernames-each-source-ip-tried/screenshots/03.png) |

**Recommendations**

the security lead should review the top IPs by distinct usernames before taking action, because the counts show behavior, not intent.

### A15 — Chart Server Errors Over Time on the Web Servers

**Status:** closed · submitted 2026-12-26 · [Report](../tickets/level-02/a15-chart-server-errors-over-time-on-the-web-servers/report.md)

Time-Based Analysis / Web Operations investigation — see the saved SPL and report for details.

**SPL query**

```spl
das
```

**Query explanation**

da

**Evidence (1 screenshot)**

| Screenshot 1 |
| --- |
| ![A15 screenshot 01.png](../tickets/level-02/a15-chart-server-errors-over-time-on-the-web-servers/screenshots/01.png) |

**Recommendations**

dasdas

<!-- END AUTO-GENERATED CONTENT -->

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
