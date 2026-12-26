# PART 1: ASSIGNMENT

## Assignment Information

| Field | Details |
|---|---|
| Assignment ID | `SPL-02` |
| Title | `teExplore Available Events` |
| Level | `2 - teSPL Fundamentals` |
| Category | `Data Onboarding Validation / Reporting` |
| Query File | `01_explore_available_events.spl` |

### 1. Overview

You are a junior engineer on the Buttercup Games platform and monitoring team. The tutorial data has just been loaded into Splunk. Before anyone builds dashboards or detections on it, your lead wants a short **data inventory**: what was ingested, from which hosts and files, and what time period it covers.

Skipping this step is a common cause of wrong investigations later: searches against the wrong sourcetype, a misread time range, or a host assumed to exist when it does not.

### 2. Assignment

Using only SPL in Splunk, build an inventory of the data you ingested from the tutorial dataset. Your inventory must answer:

1. Which **sourcetypes** are present?
2. Which **hosts** and **sources** (log files) feed each sourcetype?
3. How many events does each sourcetype / host / source combination contain?
4. What are the **earliest and latest event times** for each combination?

Then, using Splunk searches, look at a few raw events from each sourcetype and describe in your own words what kind of activity each one appears to record.

### 3. Hint

Hint 1 (conceptual): Think of the inventory as one summary table where each row is a distinct combination of metadata values. Splunk attaches metadata fields to every event at index time, so you do not need to parse the raw text for this assignment. Also consider which time field represents the event time.

Ask for Hint 2 if you are stuck.

### 4. Requirements

**SPL**

- One final search that produces the inventory table.
- Start from the narrowest correct scope you can justify (index, and time range where applicable). Explain in your report why you chose the time range you used.
- Return one row per distinct sourcetype, host, and source combination.
- Columns, in this order: sourcetype, host, source, event count, earliest event time, latest event time.
- Earliest and latest must be human-readable (not raw epoch numbers).
- Sort the output so the largest event counts appear first.
- Use clear, consistent column names.
- Do not use commands beyond Level 1 topics.

**Field validation**

- Mark in your report which fields you used as **verified** (you saw them in Splunk's field sidebar or results) or **needs validation**.

**Deliverables**

- Final SPL saved in `01_explore_available_events.spl`.
- Completed Part 2 report below with real screenshots of your results.
- A short description of each sourcetype's apparent content, based on events you viewed.
- Note anything about the data that could affect later investigations (for example: time coverage, host naming, or format inconsistencies you observe).

*Illustrative layout only (not real results):*

| sourcetype | host | source | count | earliest | latest |
|---|---|---|---:|---|---|
| `<value>` | `<value>` | `<value>` | `<n>` | `<time>` | `<time>` |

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
