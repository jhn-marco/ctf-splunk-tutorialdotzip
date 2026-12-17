# PART 1: ASSIGNMENT

## Assignment Information

| Field | Details |
|---|---|
| Assignment ID | `SPL-09` |
| Title | `Create Calculated Fields with Eval` |
| Level | `2 - Data Analysis` |
| Category | `Reporting / Data Transformation` |
| Query File | `09_create_calculated_fields_with_eval.spl` |

### 1. Overview

The Buttercup Games web team runs three web servers. Capacity planning wants a per-server view of traffic volume and response quality, but the raw data only has byte counts and numeric HTTP status codes. Management cannot read "404" or "18734 bytes" in a report; they need sizes in kilobytes and responses grouped by class (success, redirect, client error, server error).

Your job is to derive those values and summarize them per server.

### 2. Assignment

Using only the web access events:

1. Derive a **size in KB** value from the byte count, rounded to 2 decimal places.
2. Derive a **status class** from the HTTP status code with these groups: success, redirect, client error, server error, and a fallback for anything else.
3. Summarize per web server and status class: how many requests, total KB transferred, and average KB per request.

### 3. Hint

Hint 1 (conceptual): Create the two new fields before you aggregate, since the summary depends on them. Choose a function that can test several conditions in order, and decide what should happen to values that match none. Check that the source fields are numeric before doing math on them.

Ask for Hint 2 if you are stuck.

### 4. Requirements

**SPL**

- Filter to the web access data only, by index and sourcetype, before any other command.
- Use `eval` to create the size and status class fields. Do not use `rex`.
- The summary must group by web server and status class.
- Columns, in this order: host, status class, request count, total KB, average KB.
- Total and average KB rounded to 2 decimal places.
- Use clear, consistent column names.
- Sort by host, then by request count (largest first).
- Do not use commands beyond Level 2 topics.

**Field validation**

- Mark each field you used as **verified** (seen in Splunk's field sidebar or results) or **needs validation**.
- Check whether any events lack a byte value or status code, and say how your search handles them.

**Deliverables**

- Final SPL saved in `09_create_calculated_fields_with_eval.spl`.
- Completed Part 2 report with real screenshots.
- A short explanation of why you chose your status class logic and how you handled the fallback group.
- State what the average KB figure does and does not tell you (for example, how a few large responses could affect it).

*Illustrative layout only (not real results):*

| host | status_class | requests | total_kb | avg_kb |
|---|---|---:|---:|---:|
| `<value>` | `<value>` | `<n>` | `<n.nn>` | `<n.nn>` |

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
