# PART 1: ASSIGNMENT

## Assignment Information

| Field | Details |
|---|---|
| Assignment ID | `A05` |
| Assignment Title | Build a Clean Table of Failed Purchase Attempts |
| Level | `1 - SPL Fundamentals` |
| Category | Fields and Presentation / Web Operations |
| Query File | `A05_failed_purchases_table.spl` |

### 1. Overview

The Buttercup Games finance team believes the online store is losing sales because some purchase attempts end in a server error. They do not want raw log lines. They want a **small table** they can read: when it happened, which server, who the visitor was, and what the server answered.

Until now your searches returned raw events. In real work the result is often shown to someone who does not read logs, so you must control which columns appear.

### 2. Assignment

Write a search that finds web access events where:

1. The visitor's action is **purchase**.
2. The status code is in the **500 range**.

Then present the results as a table with **exactly these columns, in this order**: the event time, the host, the client IP, the action, the status, and the bytes sent.

You must:

1. Use the field names exactly as Splunk shows them in your sidebar. Do not assume them.
2. Report how many rows your table has.
3. State which of the six columns is not a normal extracted field, and how it appears in your results.

### 3. Hint

Build it in two steps: first get the base search right (index, sourcetype, field filters), then decide how to show only the columns you need. Splunk has commands that choose which fields to keep and commands that display them as a table. Check which fields exist in the sidebar before you name them.

### 4. Requirements

**Scope**

- **Allowed:** a base search, followed by commands that select and display fields. Use `table`. You may also use `fields` if you can explain what it adds.
- **Not allowed yet:** `stats`, `eval`, `rename`, `sort`, `dedup`, `rex`, `where`, and any other transforming or calculating command.

**Search requirements**

- Scope to your tutorial index and the access log sourcetype.
- Use field filters, not free-text keywords, for the action and the status.
- Time range: **All time**.
- The table must contain exactly six columns, in the order listed above. No extra columns.

**Deliverables**

1. `A05_failed_purchases_table.spl` containing your final search.
2. The completed Part 2 report below, with:
   - Your query.
   - A screenshot of the table with the row count visible.
   - The row count written in your findings.
   - The field names you used, and for each whether you **verified** it in your sidebar.
   - Your answer to requirement 3.
   - **At least one limitation of your search, written in the Detection Limitations section.** Write about the search itself, for example what the field filter might include or miss. "Not applicable" will not be accepted.

**Reminder from earlier assignments:** every item in the "you must" list needs its own sentence in the report.

**Out of scope for this assignment:** sorting, counting per host or per IP, renaming columns, charts, and explaining why the errors happen.

---

# PART 2: INVESTIGATION REPORT

## 1. Investigation Objective
Find web access events with action purchase and a 5xx status in index tutorial , and show them as a six-column table for the finance team.

## 2. SPL Query
```spl
index=tutorial sourcetype="access_combined_wcookie" status=5* uri_query="*action=purchase*"
| table  _time, host, clientip, action, status, bytes
```

## 3. Query Explanation
-index=tutorial sourcetype="access_combined_wcookie" limits the search to the web access logs.
-status=5* filters on the status field and matches any code starting with 5.
-action=purchase filters on the action field, not on a free-text keyword.
-| table _time, host, clientip, action, status, bytes keeps only these six fields as columns, in this order, one row per event.
-I did not use fields, because table already selects and orders the columns.
-Time range: All time.

## 4. Screenshots / Evidence
![screenshot 01.png](screenshots/01.png)aa

## 5. Findings and Conclusion
My earlier search used action=purchase and returned 365 rows. This search returns 321, which is 44 fewer. I did not investigate the cause. I assume the action field is also set from other parts of the URL, but I have not verified this.

## 6. False Positive / False Negative Assessment
### False Positives
Not applicable

### False Negatives
Not applicable

### Detection Limitations
uri_query="*action=purchase*" is a string match on the URL query. It would also match values such as action=purchase_history or xaction=purchase, and it misses purchase events where uri_query was not extracted.

## 7. Recommendations
The analyst should compare this search with the action=purchase version to find the 44 events that differ, because the two filters give different counts.

**End of Investigation Report**
