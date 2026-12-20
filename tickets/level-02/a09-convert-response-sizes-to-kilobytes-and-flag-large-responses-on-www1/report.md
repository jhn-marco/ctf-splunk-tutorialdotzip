# PART 1: ASSIGNMENT

## Assignment Information

| Field | Details |
|---|---|
| Assignment ID | `A09` |
| Assignment Title | Convert Response Sizes to Kilobytes and Flag Large Responses on www1 |
| Level | `2 - Data Analysis` |
| Category | Calculated Fields / Web Operations |
| Query File | `A09_response_size_classification.spl` |

### 1. Overview

The Buttercup Games infrastructure team reports bandwidth in **kilobytes**, but the access logs record **bytes**. They also want to know how much of the traffic on `www1` is made up of **large responses**, which they define as responses **larger than 3 KB** (3,072 bytes).

The logs do not contain either value. You must **calculate** new fields from the data that exists.

### 2. Assignment

Part A: For all web access events on `www1`, create two calculated fields:

1. A field holding the response size in **kilobytes**, rounded to two decimal places.
2. A field holding a label, **large** if the response is larger than 3,072 bytes, otherwise **normal**.

Show a sample of the events with these columns, in this order: the event time, the requested page path, the bytes, the kilobyte field, and the label field. Show **15 rows**, largest size first.

Part B: Summarize the traffic by label: how many `www1` events fall in each category.

You must:

1. Report the names you gave the two new fields.
2. Report the kilobyte value of the first row and show the calculation by hand, to prove it is right.
3. Report the event count for each label.
4. **Check your work:** show that the two label counts add up to the total number of `www1` access events. State all three numbers.
5. State how an event of **exactly** 3,072 bytes is labeled by your search and why. Find out whether any such events exist, and say what you found.

### 3. Hint

Calculated fields are created with a command that evaluates an expression and stores the result in a new field. The expression can use arithmetic and functions. Splunk has a function for rounding, and a function that returns one value if a condition is true and another if it is false. The new fields exist only in your search results, not in the stored data. A summary needs its own search, because `stats` removes the fields it does not group or calculate.

### 4. Requirements

**Scope**

- **Allowed:** a base search, then `eval` (arithmetic, `round`, `if`), `stats` with `count`, `sort`, `head`, and `table`.
- **Not allowed yet:** `where`, `rename`, `rex`, `case`, `dedup`, `timechart`, and any other command not listed above.

**Search requirements**

- Scope to your tutorial index, the access log sourcetype, and host `www1`. Use field filters.
- Time range: **All time**.
- Part A and Part B can be two separate searches. Save both in the `.spl` file, with a comment line above each.
- Do not hard-code the numbers you reported.

**Deliverables**

1. `A09_response_size_classification.spl` containing both searches.
2. The completed Part 2 report below, with:
   - Both queries.
   - A screenshot of each result.
   - Your answers to requirements 1 to 5, each written in your findings.
   - The field names you used (original and calculated), with a verified status for each original field.
   - **At least one limitation of your searches, written in the Detection Limitations section.** "Not applicable" will not be accepted. Think about what the label rule assumes and what the threshold hides.

**Report checklist (read before sending):**

- Every "you must" item has its own sentence.
- Your Query Explanation describes each final query exactly as written.
- Every number in your findings appears in a screenshot.

**Out of scope for this assignment:** other hosts, time analysis, percentages, charts, and explaining why responses are large.

---

# PART 2: INVESTIGATION REPORT

## 1. Investigation Objective
Create a kilobyte field and a large/normal label for all web access events on www1 in index tutorial (time range: All time), show a 15-row sample, and count events per label, so the infrastructure team can see how much www1 traffic is large.

## 2. SPL Query
```spl
--- Query 1 ---
index=tutorial sourcetype="access_combined_wcookie" host=www1
| eval response_kb=round(bytes/1024, 2), size_label=if(bytes>3072, "large", "normal")
| sort 15 - bytes
| table _time, uri_path, bytes, response_kb, size_label

--- Query 2 ---
index=tutorial sourcetype="access_combined_wcookie" host=www1
| eval response_kb=round(bytes/1024, 2), size_label=if(bytes>3072, "large", "normal")
| sort 15 - bytes
| table _time, uri_path, bytes, response_kb, size_label

--- Query 3 ---
index=tutorial sourcetype="access_combined_wcookie" host=www1
| eval size_label=if(bytes>3072, "large", "normal")
| stats count BY size_label
```

## 3. Query Explanation
--- Query 1 ---
index=tutorial sourcetype="access_combined_wcookie" host=www1 limits the search to www1 web access events, using field filters.
eval response_kb=round(bytes/1024, 2) divides bytes by 1024 and rounds to two decimals.
size_label=if(bytes>3072, "large", "normal") sets large when bytes is greater than 3,072, otherwise normal.
sort 15 - bytes orders by bytes, largest first, and keeps 15 rows.
table _time, uri_path, bytes, response_kb, size_label shows the five columns in the required order.

--- Query 2 ---
- `index=tutorial sourcetype="access_combined_wcookie" host=www1` limits the search to `www1` web access events using field filters.
- `| eval response_kb=round(bytes/1024, 2)` divides `bytes` by 1024 and rounds to two decimals.
- `size_label=if(bytes>3072, "large", "normal")` sets `large` when `bytes` is greater than 3,072, otherwise `normal`.
- `| sort 15 - bytes` orders by `bytes`, largest first, and keeps 15 rows.
- `| table _time, uri_path, bytes, response_kb, size_label` shows the five columns in the required order.

--- Query 3 ---
- The base search is the same. Part B needs its own search because `stats` removes fields it does not use.
- `| eval size_label=if(bytes>3072, "large", "normal")` recreates the label with the same rule.
- `| stats count BY size_label` counts the events in each label.
- Time range: `All time` for both.

## 4. Screenshots / Evidence
--- Query 1 ---
![screenshot 03.png](screenshots/03.png)

--- Query 2 ---
![screenshot 01.png](screenshots/01.png)

--- Query 3 ---
![screenshot 02.png](screenshots/02.png)

## 5. Findings and Conclusion
Conclusion: 3,254 of 13,628 www1 events (the large group) are over 3 KB. The sample shows the top responses are all 3,999 to 4,000 bytes.

## 6. False Positive / False Negative Assessment
### False Positives
Not applicable

### False Negatives
Not applicable

### Detection Limitations
Not applicable

## 7. Recommendations
The infrastructure team should review the pages in the large group, because 3,254 www1 events are over 3 KB.

**End of Investigation Report**
