# PART 1: ASSIGNMENT

## Assignment Information

| Field | Details |
|---|---|
| Assignment ID | `SPL-L1-01` |
| Assignment Title | `Explore Available Events` |
| Level | `1 - SPL Fundamentals` |
| Category | `Data Discovery / Onboarding` |
| Query File | `SPL-L1-01_explore_available_events.spl` |

### 1. Overview

You have joined the Operations team at Buttercup Games, an online retailer. The team has just loaded a week of web, authentication, and vendor-sales logs into Splunk. Before anyone builds reports or detections, the team lead needs a data inventory: what is in Splunk, where it came from, and what time period it covers.

Every later search depends on this inventory. A wrong assumption about sources or time coverage produces wrong results.

### 2. Assignment

Produce a data inventory of the uploaded `tutorialdata.zip` data in your Splunk environment.

For each distinct combination of **host**, **source**, and **sourcetype**, report:

- How many events it contains.
- The earliest and latest event time.

Then answer in your report:

1. How many distinct hosts, sources, and sourcetypes are present?
2. Which source has the most events, and which has the fewest?
3. Over what calendar dates does the data span, and does every source cover the full span?
4. Do the sourcetypes Splunk assigned match what you expect from looking at the raw events? Note anything that surprises you.

### 3. Hint

Start from the metadata Splunk attaches to every event, not from fields inside the raw text. Decide first which index the data lives in and what time range will actually contain this data. The events are not recent, so the default time picker will not show them.

### 4. Requirements

- Restrict the search by index (and time range) before any other processing.
- Do not use wildcard searches across all indexes.
- Output one row per host/source/sourcetype combination with these columns:
  - `host`
  - `source`
  - `sourcetype`
  - event count
  - earliest event time
  - latest event time
- Times must be human-readable, not epoch values.
- Sort so the source with the most events appears first.
- Use only Level 1 commands. Do not use `eval`, `rex`, `join`, or subsearches.
- Document the time range you used and why.

**Field status**

- `index`, `host`, `source`, `sourcetype`, `_time`: standard Splunk metadata fields. **Needs validation in Splunk** (the ZIP contains raw log files only, so these values are assigned at ingest).
- The values Splunk assigned for `sourcetype` and `index` depend on how you uploaded the data. **Needs validation in Splunk.**

**Deliverables**

- Final SPL saved as `SPL-L1-01_explore_available_events.spl`.
- Completed Part 2 report with real screenshots of your results.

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
