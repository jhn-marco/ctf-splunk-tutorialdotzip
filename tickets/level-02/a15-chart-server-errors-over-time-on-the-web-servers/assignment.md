# PART 1: ASSIGNMENT

## Assignment Information

| Field | Details |
|---|---|
| Assignment ID | `A15` |
| Assignment Title | Chart Server Errors Over Time on the Web Servers |
| Level | `2 - Data Analysis` |
| Category | Time-Based Analysis / Web Operations |
| Query File | `A15_server_errors_over_time.spl` |

### 1. Overview

The Buttercup Games operations manager wants to know whether server errors (status codes in the 500s) are **getting worse, staying flat, or concentrated in certain periods**. A single total cannot show that. She needs the errors **spread across time**, per server.

Until now you counted events in groups. This time the grouping is **time itself**.

### 2. Assignment

Part A: Build a table of **5xx errors per day**, with one row per day and one column per web server.

Part B: Zoom into **28 November 2026** only. Build a table of the **total** number of 5xx errors per **hour** (all servers together).

You must:

1. Report the table of Part A (all rows and columns).
2. State which day has the highest **total** across the three servers, and the three numbers you added to get it.
3. The first and last days look lower than the others. Explain why, and **prove it** by finding the time of the earliest and latest event in your base search.
4. Report the hour with the most errors in Part B, and its count. State how many hourly rows the table has, and how hours with no events are shown.
5. **Check your work:** add up all the counts in Part A, and show that the total equals the number of events a plain base search returns. State both numbers.
6. Explain in one or two sentences what the `span` setting controls, and what you would see if you left it out.

### 3. Hint

Splunk has a command that counts events in **time buckets** and splits them by a field, producing a table ready for a chart. The size of each bucket is a setting you choose. The buckets follow the calendar, so the first and last buckets may cover only part of a period. For Part B, restrict the time window inside the search, as you did in A03, and choose a bucket size that matches the question.

### 4. Requirements

**Scope**

- **Allowed:** a base search, then `timechart` (with `span`, `count`, and `by`), `stats` with `count` for the checks, `sort`, `head`, and `table`.
- **Not allowed yet:** `eval`, `rename`, `rex`, `case`, `coalesce`, `eventstats`, `streamstats`, lookups, and any other command not listed above.

**Search requirements**

- Scope to your tutorial index and the access log sourcetype. Use field filters, and a wildcard for the 500-range as in A04.
- Part A: time range **All time**.
- Part B: restrict to 28 November 2026 from 00:00:00 up to, but not including, 00:00:00 on 29 November, inside the search, with the picker on **All time**.
- Do not hard-code any counts.
- Save both searches in the `.spl` file, with a comment line above each (use the comment syntax from A13).
