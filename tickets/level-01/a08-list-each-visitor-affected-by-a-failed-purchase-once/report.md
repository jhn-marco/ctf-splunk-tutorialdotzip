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
[Describe what you intend to investigate.]

## 2. SPL Query
```spl
index=tutorial sourcetype="access_combined_wcookie" status=5* uri_query="*action=purchase*"
| dedup clientip
| table _time, clientip, host, status, uri_path
```

## 3. Query Explanation
[Explain how the query works and why you used each command.]

## 4. Screenshots / Evidence
[Insert actual Splunk screenshots and results.]

## 5. Findings and Conclusion
[Actual results, what they reveal, unusual activity, outcome.]

## 6. False Positive / False Negative Assessment
### False Positives
[Legitimate activity that could trigger the detection.]

### False Negatives
[Suspicious activity the detection might miss.]

### Detection Limitations
[Blind spots, missing fields, data limits, assumptions.]

## 7. Recommendations
[Actions based on findings.]

**End of Investigation Report**
