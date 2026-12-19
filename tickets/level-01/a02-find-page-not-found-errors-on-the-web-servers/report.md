# PART 1: ASSIGNMENT

## Assignment Information

| Field | Details |
|---|---|
| Assignment ID | `A02` |
| Assignment Title | Find "Page Not Found" Errors on the Web Servers |
| Level | `1 - SPL Fundamentals` |
| Category | Base Search / Web Operations |
| Query File | `A02_web_404_errors.spl` |

### 1. Overview

The Buttercup Games web team gets customer complaints about "page not found" errors on the online store. Before anyone fixes anything, they need to know whether the problem is real and how many events are involved.

Your job is simple: write a search that finds the right events.

### 2. Assignment

Write one search that returns only the web access events where the server answered with HTTP status **404** (Not Found). Then report how many events it returns.

You must:

1. Return events from the web access logs only (not the authentication or vendor logs).
2. Return only events with status 404.
3. Report how many events the search returns over **All time**.
4. Open one event and name the field Splunk shows for the HTTP status code.

### 3. Hint

Narrow in this order: where the data lives, what kind of log it is, then what you are looking for. You already know the index and the sourcetype names from A01. For the last step, look at the field sidebar of an access event to see which field holds the status code, and filter on that field instead of searching for a plain number.

### 4. Requirements

**Search requirements**

- One search. No `|` commands.
- Scope to your tutorial index and to the access log sourcetype.
- Filter on the status field, not on a free-text number.
- Time range: **All time**.

**Deliverables**

1. `A02_web_404_errors.spl` containing your final search.
2. The completed Part 2 report below, with:
   - Your query.
   - One screenshot showing the search, the time range, and the event count.
   - The event count written in your findings.
   - The name of the status field and whether it appears in the raw text or is extracted (look at the event text to decide).
   - One limitation of your search, in one sentence.

**Out of scope for this assignment:** counting by host or URL, charts, time analysis, and any explanation of why the errors happen.

---

# PART 2: INVESTIGATION REPORT

## 1. Investigation Objective
[Describe what you intend to investigate.]

## 2. SPL Query
```spl
index=tutorial sourcetype=access_combined_wcookie status=404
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
