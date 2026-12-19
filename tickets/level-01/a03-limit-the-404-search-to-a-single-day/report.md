# PART 1: ASSIGNMENT

## Assignment Information

| Field | Details |
|---|---|
| Assignment ID | `A03` |
| Assignment Title | Limit the 404 Search to a Single Day |
| Level | `1 - SPL Fundamentals` |
| Category | Base Search / Time Ranges |
| Query File | `A03_404_single_day.spl` |

### 1. Overview

The Buttercup Games web team ran a marketing promotion on **28 November 2026**. They want to know whether "page not found" errors were noticeable on that day.

You already have the 404 search from A02. This time the question is about **one specific day**, so you must control the time range of the search yourself.

### 2. Assignment

Reuse your A02 search and restrict it to the **calendar day of 28 November 2026** (from 00:00:00 up to, but not including, 00:00:00 on 29 November). Report how many events it returns.

You must:

1. Put the time window **inside the search itself**, not in the time picker.
2. Set the time picker to **All time** while you run it.
3. Report the number of events for the single day.
4. Run a second search, your A02 search with the time picker set to **Last 7 days**, and report what it returns. Explain in one sentence why.

### 3. Hint

Splunk lets you place the start and end of a time window directly in the search string, as part of the base search. These terms take precedence over the picker. Dates must be written in a format Splunk understands, and the end of the window is the start of the following day.

### 4. Requirements

**Scope**

- **Allowed:** base search only, with time terms inside the search.
- **Not allowed yet:** any `|` command (`stats`, `table`, `eval`, `timechart` and so on).

**Search requirements**

- Same scope as A02 (index, access sourcetype, status filter).
- The window must be exactly 28 November 2026, 00:00:00 to 29 November 2026, 00:00:00.
- Time picker: **All time**.

**Deliverables**

1. `A03_404_single_day.spl` containing your final search.
2. The completed Part 2 report below, with:
   - Your query.
   - One screenshot showing the search, the time picker, and the event count.
   - The event count for the day, written in your findings.
   - The result of the "Last 7 days" search and a one-sentence explanation.
   - One limitation of your search, in one sentence.

**Out of scope for this assignment:** counts per hour, per host, or per URL, charts, and any explanation of why the errors happen.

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
