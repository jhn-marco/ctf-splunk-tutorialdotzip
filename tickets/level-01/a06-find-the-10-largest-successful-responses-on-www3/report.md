# PART 1: ASSIGNMENT

## Assignment Information

| Field | Details |
|---|---|
| Assignment ID | `A06` |
| Assignment Title | Find the 10 Largest Successful Responses on www3 |
| Level | `1 - SPL Fundamentals` |
| Category | Sorting and Limiting / Web Operations |
| Query File | `A06_largest_responses_www3.spl` |

### 1. Overview

The Buttercup Games infrastructure team is reviewing bandwidth use. Very large responses cost more to deliver and can slow the site down. They want to see which successful requests on `www3` sent back the most data, so they can check whether those pages need to be optimized.

They only need the top of the list, not thousands of rows. You must control **the order** of the results and **how many** are shown.

### 2. Assignment

Write a search that returns the **10 successful requests (status 200) on `www3` with the largest number of bytes sent**, largest first. Show them as a table with these columns, in this order: the event time, the host, the client IP, the status, the bytes, and the field that holds the **requested page path**.

You must:

1. Find the field that holds the requested page path by looking at your sidebar. Do not assume its name.
2. Report the 10 bytes values from your result, in order.
3. Check what happens at the cut-off: look at the bytes values just below your 10th row. State whether other events share the 10th row's bytes value, and what that means for the "top 10".
4. Run the same search sorted the **other way** and report the single smallest bytes value you see in the first row.

### 3. Hint

Two ideas are needed: put the results in the order you want, then keep only the first few. Splunk has a command for each. Think about whether the field you sort on is treated as a number or as text, because that changes the order you get. The direction of the sort is controlled by a sign.

### 4. Requirements

**Scope**

- **Allowed:** a base search, followed by `sort`, `head` (or another limiting method you can justify), and `table`.
- **Not allowed yet:** `stats`, `eval`, `rename`, `dedup`, `rex`, `where`, and any other transforming or calculating command.

**Search requirements**

- Scope to your tutorial index, the access log sourcetype, host `www3`, and status 200. Use field filters.
- Time range: **All time**.
- The table must have exactly six columns, in the order listed above.
- Exactly 10 rows.

**Deliverables**

1. `A06_largest_responses_www3.spl` containing your final search.
2. The completed Part 2 report below, with:
   - Your query.
   - A screenshot of the table showing the 10 rows.
   - The 10 bytes values written in your findings.
   - The name of the path field and whether you **verified** it in your sidebar.
   - Your answer to requirement 3 (ties at the cut-off).
   - Your answer to requirement 4 (smallest value).
   - **At least one limitation of your search, written in the Detection Limitations section.** Write about the search itself, for example what the cut-off at 10 can hide. "Not applicable" will not be accepted.

**Reminders from earlier assignments**

- Every item in the "you must" list needs its own sentence in the report.
- Your Query Explanation must describe the final query exactly as written.
- Mark each field you use as verified or needs validation.

**Out of scope for this assignment:** totals or averages, counts per client or per page, charts, and explaining why the responses are large.

---

# PART 2: INVESTIGATION REPORT

## 1. Investigation Objective
[Describe what you intend to investigate.]

## 2. SPL Query
```spl
index=tutorial sourcetype="access_combined_wcookie" status=200 host=www3
| sort 10 - bytes
| table _time, host, clientip, status, bytes, uri_path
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
