# PART 1: ASSIGNMENT

## Assignment Information

| Field | Details |
|---|---|
| Assignment ID | `A11` |
| Assignment Title | Prepare a Report-Ready Table of 503 Errors on www1 |
| Level | `2 - Data Analysis` |
| Category | Renaming and Normalizing Fields / Web Operations |
| Query File | `A11_report_ready_503_table.spl` |

### 1. Overview

The Buttercup Games operations manager will paste a table of recent **503 (Service Unavailable)** errors from `www1` into a weekly status email. The people reading it are not engineers. Field names like `clientip` and `uri_path`, and times in the raw timestamp format, look confusing to them.

You must produce a table with **clear column names** and a **consistently formatted time**.

### 2. Assignment

Write a search that returns the **20 most recent** web access events on `www1` with status **503**, and presents them with exactly these column names, in this order:

| Column name | Source |
|---|---|
| `Time` | the event time, formatted as year-month-day hour:minute:second |
| `Server` | the host |
| `Client IP` | the client IP field |
| `Page` | the requested page path field |
| `Bytes Sent` | the bytes field |

You must:

1. Use the original field names from your sidebar as the starting point.
2. Report the 20 `Time` values from your result, in order, and state whether the first one is the newest event.
3. **Order-of-commands test:** after you rename a field, try to use its **old** name in the `table` command. Report what you see and explain why.
4. State what you had to do differently for column names that contain a **space**, compared to names that do not.
5. State whether your `Time` column is still a real time value or has become text, and what that means for sorting it.

### 3. Hint

Renaming changes the name of a field in the results. Everything that comes after the rename must use the **new** name, and anything before it uses the old name. Names with spaces need special handling, because Splunk reads a space as the end of a name. Time values can be converted into formatted text with a function that takes the time field and a format pattern. Decide where to sort: before or after the conversion.

### 4. Requirements

**Scope**

- **Allowed:** a base search, then `eval` (with `strftime`), `rename`, `sort`, `head`, and `table`.
- **Not allowed yet:** `rex`, `case`, `coalesce`, `dedup`, `timechart`, `stats`, and any other command not listed above.

**Search requirements**

- Scope to your tutorial index, the access log sourcetype, host `www1`, and status 503. Use field filters.
- Time range: **All time**.
- Exactly 20 rows and exactly five columns, with the names above, in the order above.
- The rows must be the 20 **newest** events.

**Deliverables**

1. `A11_report_ready_503_table.spl` containing your final search.
2. The completed Part 2 report below, with:
   - Your query.
   - A screenshot of the table.
   - A screenshot of the result of your order-of-commands test.
   - Your answers to requirements 1 to 5, each written in your findings.
   - The original field names you used, with a verified status for each.
   - **At least one limitation of your search, written in the Detection Limitations section.** "Not applicable" will not be accepted. Think about what renaming and formatting change, and what a reader of the table can no longer tell.

**Report checklist (read before sending):**

- Every "you must" item has its own sentence.
- Your Query Explanation describes the final query exactly as written.
- Every number in your findings appears in a screenshot.

**Out of scope for this assignment:** other hosts and status codes, counts, percentages, charts, and explaining why the errors happen.
