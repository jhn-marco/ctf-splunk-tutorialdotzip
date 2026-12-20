# PART 1: ASSIGNMENT

## Assignment Information

| Field | Details |
|---|---|
| Assignment ID | `A10` |
| Assignment Title | Find Unusually Small Successful Responses on www2 |
| Level | `2 - Data Analysis` |
| Category | Filtering Calculated Results / Web Operations |
| Query File | `A10_small_responses_www2.spl` |

### 1. Overview

The Buttercup Games web team suspects that some pages on `www2` are being returned **incomplete**. A real store page is rarely tiny, so a successful response (status 200) of **less than 1 KB** (1,024 bytes) deserves a look. They want to know how many such responses exist and **which pages** they belong to.

You will filter on a **calculated** value, not only on a stored field, and you will compare two ways of filtering.

### 2. Assignment

Part A: Find all `www2` events with status 200 whose response size is **less than 1 KB**. Calculate the size in kilobytes as an **unrounded** value, and keep only the events where it is below 1. Show how many events remain.

Part B: Summarize them. Show one row per requested page path, with the number of small responses for that path, largest count first.

Part C: Repeat the filter of Part A, but this time apply the size condition **in the base search** on the stored bytes value, without any calculation.

You must:

1. Report the number of events in Part A.
2. Report the table from Part B (all rows) and the total of its count column.
3. **Check your work:** state whether Part A, the total of Part B, and Part C all give the same number. If they differ, say why.
4. State how an event of **exactly** 1,024 bytes is treated by your Part A search, and whether any such events exist.
5. Explain in one or two sentences when a calculated filter (`where`) is needed and when a base-search filter is enough.

### 3. Hint

Splunk has two ways to apply a condition: in the base search, where it works on stored fields and terms, and after a calculation, where it works on any value you have created or compared. Think about whether this assignment needs a calculation at all. Round values only for display. A decision should use the exact value. The comparison operator decides what happens at the boundary.

### 4. Requirements

**Scope**

- **Allowed:** a base search, then `eval`, `where`, `stats` with `count`, `sort`, and `table`. You may use `round` for display only.
- **Not allowed yet:** `rename`, `rex`, `case`, `dedup`, `timechart`, `eventstats`, and any other command not listed above.

**Search requirements**

- Scope to your tutorial index, the access log sourcetype, host `www2`, and status 200. Use field filters.
- Time range: **All time**.
- The size condition in Part A must use the **unrounded** kilobyte value.
- Save all three searches in the `.spl` file, with a comment line above each.

**Deliverables**

1. `A10_small_responses_www2.spl` containing all three searches.
2. The completed Part 2 report below, with:
   - All three queries.
   - A screenshot of each result.
   - Your answers to requirements 1 to 5, each written in your findings.
   - The field names you used (stored and calculated), with a verified status for each stored field.
   - **At least one limitation of your searches, written in the Detection Limitations section.** "Not applicable" will not be accepted. A small response is not proof of a broken page, so think about what else could explain it.

**Report checklist (read before sending):**

- Every "you must" item has its own sentence.
- Your Query Explanation describes each final query exactly as written.
- Every number in your findings appears in a screenshot.

**Out of scope for this assignment:** other hosts and status codes, time analysis, percentages, charts, and explaining why pages are small.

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
