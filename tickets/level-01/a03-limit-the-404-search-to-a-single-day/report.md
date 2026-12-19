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
Find web access events with HTTP status 404 on 28 November 2026 in index tutorial (time picker: All time, window set inside the search), so the web team knows whether errors were noticeable on promotion day.

## 2. SPL Query
```spl
index=tutorial sourcetype="access_combined_wcookie" status=404 earliest="11/28/2026:00:00:00" latest="11/29/2026:00:00:00"
```

## 3. Query Explanation
-index=tutorial limits the search to the index found in A01.
-sourcetype="access_combined_wcookie" keeps only the web access logs.
-status=404 filters on the status field.
-earliest="11/28/2026:00:00:00" starts the window at 00:00:00 on 28 November 2026.
-latest="11/29/2026:00:00:00" ends the window at 00:00:00 on 29 November 2026. The end time is not included, so the window covers exactly one day.
-The time picker is set to All time. The time terms in the search take precedence over it.

## 4. Screenshots / Evidence
![screenshot 03.png](screenshots/03.png)
![screenshot 02.png](screenshots/02.png)

## 5. Findings and Conclusion
the search with earliest and latest, the All time picker and the 105 event count, from the job status line.
The A02 search with the time picker set to Last 7 days returns 0 events (window 12/12/26 6:00 PM to 12/19/26 6:39 PM)

## 6. False Positive / False Negative Assessment
### False Positives
Not applicable

### False Negatives
Not applicable

### Detection Limitations
Not applicable

## 7. Recommendations
The web team should compare this count with other days before deciding whether the promotion caused a noticeable increase, because 105 alone gives no baseline.

**End of Investigation Report**
