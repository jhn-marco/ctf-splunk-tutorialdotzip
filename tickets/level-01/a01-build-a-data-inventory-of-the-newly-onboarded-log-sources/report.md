# PART 1: ASSIGNMENT

## Assignment Information

| Field | Details |
|---|---|
| Assignment ID | `A01` |
| Assignment Title | Build a Data Inventory of the Newly Onboarded Log Sources |
| Level | `1 - SPL Fundamentals` |
| Category | Data Exploration / Onboarding |
| Query File | `A01_explore_available_events.spl` |

### 1. Overview

You have just joined the platform team at **Buttercup Games**, an online game retailer. Last week the team onboarded a bundle of web, authentication, mail, and sales logs into Splunk. There is **no data catalog**, and the person who loaded the data has left the team.

Every later task (detections, dashboards, reports) depends on knowing what data exists, where it lives, what it looks like, and what period it covers. Searching without this knowledge leads to wrong indexes, missed events, and incorrect conclusions.

Your manager wants a one-page **data inventory** before any investigation work begins.

### 2. Assignment

Produce a data inventory of everything the onboarded dataset contains. You must:

1. Determine which **index or indexes** hold the data.
2. For every distinct data source, determine its **sourcetype**, **source** (file path), and **host**.
3. Determine how many events each source contains and the **time coverage** (earliest and latest event) of each.
4. Examine one representative raw event from each distinct kind of log and record which **fields** Splunk shows for it.
5. For each field you record, state whether it is visible in the **raw event text** or only exists because Splunk **extracted** it, and whether you **verified** it in your own Splunk instance.

### 3. Hint

Start wide, then narrow. Before you can filter data you need to know what to filter on. Splunk keeps metadata about every event (where it came from, what type it was assigned, which machine produced it, when it happened). Think about how to **group the events by that metadata** and measure each group, rather than reading events one by one.

### 4. Requirements

**Search requirements**

- One SPL search that returns a single table with these columns (names may differ, order should match):
  `index`, `sourcetype`, `source`, `host`, `event count`, `earliest event`, `latest event`
- Time columns must be **human-readable** (not raw epoch numbers).
- Sorted so the largest sources appear first.
- Time range: set it explicitly. The dataset covers late November to early December 2026, so relative presets such as "Last 24 hours" or "Last 7 days" will return nothing. Use **All time** or an explicit date range, and state which you used.
- Do not use wildcards on `sourcetype` or `source` in your inventory search. The point is to discover them.

**Exploration requirements**

- Open at least one raw event from each distinct kind of log you find and inspect the field sidebar ("Selected" and "Interesting" fields).
- Do not assume field names. Report only what you see in your Splunk instance.

**Deliverables**

1. `A01_explore_available_events.spl` containing your final inventory search.
2. The completed Part 2 report below, including:
   - A screenshot of the inventory table.
   - A screenshot of the time range you used.
   - A field inventory table with these columns: `Log type | Field name | Example value | In raw text or extracted? | Verified in Splunk (Yes / Needs validation)`
   - A short list of **observations or limitations** you noticed about the data (for example: formats that differ between sources, anything that looks inconsistent, anything you could not determine).

**Out of scope for this assignment:** transforming data, calculated fields, regex extraction, or any analysis of what the events mean. Inventory only.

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
