# PART 1: ASSIGNMENT

## Assignment Information

| Field | Details |
|---|---|
| Assignment ID | `A08` |
| Assignment Title | List Each Visitor Affected by a Failed Purchase, Once |
| Level | `1 - SPL Fundamentals` |
| Category | Duplicates and Combined Fundamentals / Web Operations |
| Query File | `A08_unique_failed_purchase_visitors.spl` |

### 1. Overview

The Buttercup Games customer support team wants to contact visitors whose purchase request failed because of a server error. Support does not want the same visitor listed many times. They need **one row per visitor**, showing that visitor's **most recent** failure, with the newest at the top so they can start with the freshest cases.

This is the last Level 1 assignment. It combines what you have practiced: filtering, wildcards, field selection, sorting, and now removing duplicates.

### 2. Assignment

Write a search that returns **one row per client IP** for web access events where:

1. The request is a purchase request. Filter on the field you used in A05 and A06 that holds the request's query string.
2. The status code is in the **500 range**.

Each row must show that client IP's **most recent** matching event. Present the results as a table with these columns, in this order: event time, client IP, host, status, and the requested page path. Newest first.

You must:

1. Report the number of rows in your table.
2. Report how many matching events there are **before** removing duplicates. Compare the two numbers and state what the difference means.
3. Pick one client IP that appears in your table and prove that your row is its most recent failure. Show how you checked (for example, a search for that one IP).
4. State which row is at the top of your table and what its time is.

### 3. Hint

Duplicates are defined by a field value. Think about which field identifies "one visitor". Splunk returns events newest first by default, and a command that removes duplicates keeps the first one it sees for each value. Consider whether that default is enough, or whether you should make the order explicit before and after.

### 4. Requirements

**Scope**

- **Allowed:** a base search, followed by `dedup`, `sort`, `table`, and optionally `head` if you can justify it.
- **Not allowed yet:** `stats`, `eval`, `rename`, `rex`, `where`, `timechart`, and any other command not listed above.

**Search requirements**

- Scope to your tutorial index and the access log sourcetype. Include all three web servers.
- Time range: **All time**.
- Use field filters, not free-text keywords.
- Exactly five columns, in the order listed above.
- One row per client IP.

**Deliverables**

1. `A08_unique_failed_purchase_visitors.spl` containing your final search.
2. The completed Part 2 report below, with:
   - Your query.
   - A screenshot of the table with the row count visible.
   - Your answers to requirements 1 to 4, each written in your findings.
   - The field names you used, with a verified status for each.
   - **At least one limitation of your search, written in the Detection Limitations section.** "Not applicable" will not be accepted. Think about what a client IP does and does not tell you about a person.

**Report checklist (read before sending):**

- Every "you must" item has its own sentence.
- Your Query Explanation describes the final query exactly as written.
- Every number in your findings appears in a screenshot.

**Out of scope for this assignment:** counts per client, ranking visitors by number of failures, charts, and explaining why the errors happen.

---

# PART 2: INVESTIGATION REPORT

## 1. Investigation Objective
List one row per client IP for web access events with a 5xx status and action=purchase in the query string, in index tutorial (time range: All time), showing each IP's most recent failure, newest first, for the customer support team.

## 2. SPL Query
```spl
index=tutorial sourcetype="access_combined_wcookie" status=5* uri_query="*action=purchase*"
| dedup clientip
| table _time, clientip, host, status, uri_path
```

## 3. Query Explanation
-index=tutorial sourcetype="access_combined_wcookie" limits the search to the web access logs from all three web servers.
-status=5* filters on the status field and matches any code starting with 5.
-uri_query="*action=purchase*" filters on the uri_query field, the same field used in A05 and A06, to keep purchase requests.
-dedup clientip keeps the first event for each client IP. Because the newest is first, that is the most recent failure for each IP.
-table _time, clientip, host, status, uri_path keeps only these five fields, in this order.

## 4. Screenshots / Evidence
![screenshot 01.png](screenshots/01.png)

## 5. Findings and Conclusion
Conclusion: 143 distinct client IPs had a failed purchase request. Support can start from the top row, which is the freshest case.

## 6. False Positive / False Negative Assessment
### False Positives
Not applicable

### False Negatives
Not applicable

### Detection Limitations
A 5xx status shows a server error. It does not prove the purchase failed for the customer, so support may contact visitors who completed the purchase on a retry.

## 7. Recommendations
The support team should check each visitor's later activity before contacting them, because a retry may have succeeded.

**End of Investigation Report**
