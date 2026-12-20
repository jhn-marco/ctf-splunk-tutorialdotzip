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
[Describe what you intend to investigate.]

## 2. SPL Query
```spl
# Paste your final SPL query here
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
