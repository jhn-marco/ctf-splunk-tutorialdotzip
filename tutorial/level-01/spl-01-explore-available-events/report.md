# PART 1: ASSIGNMENT

## Assignment Information

| Field | Details |
|---|---|
| Assignment ID | SPL-01 |
| Assignment Title | Explore Available Events |
| Level | 1 - SPL Fundamentals |
| Category | Data Discovery |
| Query File | `01_explore_available_events.spl` |

### 1. Assignment Overview

Your team has received a collection of server, web access, and vendor sales logs for onboarding into Splunk. Before investigating incidents or building reports, you must establish what data is actually searchable.

Incorrect assumptions about indexes, sourcetypes, fields, and time coverage can produce incomplete or misleading investigations.

### 2. Assignment

Perform an initial data-discovery review of the imported `tutorial.zip` data in Splunk.

Identify which indexes, sourcetypes, and source files are available to your account, then inspect representative events to understand their structure.

Do not assume that the filenames or folders in the ZIP correspond directly to Splunk index or sourcetype names.

### 3. Assignment Hint

Start broad, then narrow your searches. Compare Splunk's indexed metadata with the raw event content. Remember that a field visible in an event is not necessarily an automatically extracted field.

### 4. Assignment Requirements

1. Identify the indexes containing events from the supplied dataset.
2. Identify the sourcetypes and source paths associated with those events.
3. Determine the searchable time coverage for each relevant source or sourcetype.
4. Inspect representative events from:
   - Linux security logs
   - Web access logs
   - Vendor sales logs
5. Record at least five fields that Splunk extracts automatically, where available.
6. Identify at least two useful values visible in raw events that may require extraction or validation.
7. Classify each field you report as:
   - **Verified** — confirmed as an extracted Splunk field.
   - **Needs validation in Splunk** — visible or expected from raw data, but extraction has not been confirmed.
8. Provide evidence using actual search results or screenshots. Do not invent counts, field names, index names, sourcetypes, or timestamps.
9. Save your final discovery search in `01_explore_available_events.spl`.

**Deliverables:**
- Final SPL query file.
- Completed investigation report.
- Screenshots or copied results supporting your inventory.
- A concise list of dataset limitations discovered during the review.

**Completion standard:** Your inventory must be based on actual Splunk results, not assumptions drawn only from the ZIP filenames.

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
