# PART 1: ASSIGNMENT

## Assignment Information

| Field | Details |
|---|---|
| Assignment ID | `A07` |
| Assignment Title | Summarize HTTP Status Codes per Web Server |
| Level | `1 - SPL Fundamentals` |
| Category | Counting and Grouping / Web Operations |
| Query File | `A07_status_summary_by_server.spl` |

### 1. Overview

The Buttercup Games operations manager wants a weekly health overview of the three web servers. Reading event lists is too slow. She wants **one small table** that shows, for each server, how many requests ended with each HTTP status code.

So far your searches listed events. This time the answer is a **summary**, not the events themselves.

### 2. Assignment

Write a search that counts web access events **for each combination of host and status code**, and shows the result as a table with three columns: host, status, and the number of events.

You must:

1. Use the field names as they appear in your sidebar.
2. Sort the table so the combinations with the **most events appear first**.
3. Report the total number of rows in your table.
4. Report the host and status of the **top row** and the **bottom row**.
5. **Check your work:** add up the counts in your table, or find another way to compare, and show that the total matches the number of events returned by a plain base search for the same data. State both numbers.

### 3. Hint

You are no longer asking "which events?" but "how many events in each group?". Splunk has a command that counts events and groups them by one or more fields. Its output is a new table, so the original events and fields are no longer available after it. For the check in requirement 5, think of a quick way to get the total number of events from a search without any grouping.

### 4. Requirements

**Scope**

- **Allowed:** a base search, then `stats` with `count`, and `sort`. You may use `AS` to name the count column. You may use `table` if you can explain what it adds.
- **Not allowed yet:** `eval`, `rename`, `dedup`, `rex`, `where`, `timechart`, `top`, `rare`, and any other command not listed above.

**Search requirements**

- Scope to your tutorial index and the access log sourcetype. Include all three web servers.
- Time range: **All time**.
- Table columns: host, status, count (in this order).

**Deliverables**

1. `A07_status_summary_by_server.spl` containing your final search.
2. The completed Part 2 report below, with:
   - Your query.
   - A screenshot of the table.
   - The row count, the top row, the bottom row, and the check from requirement 5, all written in your findings.
   - The field names you used, with a verified status for each.
   - **At least one limitation of your search, written in the Detection Limitations section.** "Not applicable" will not be accepted. A summary hides something that the individual events show, so think about what.

**Report checklist (read before sending):**

- Every "you must" item has its own sentence.
- Your Query Explanation describes the final query exactly as written.
- No section says "Not applicable" unless this assignment says it may.

**Out of scope for this assignment:** time analysis, percentages, charts, and explaining why a status code occurs.

---

# PART 2: INVESTIGATION REPORT

## 1. Investigation Objective
Count web access events for each host and status code combination in index tutorial (time range: All time), sorted largest first, so the operations manager gets a one-table health overview of the three web servers.

## 2. SPL Query
```spl
index=tutorial sourcetype="access_combined_wcookie"
| stats count as event_count by host, status
| sort - event_count
```

## 3. Query Explanation
-index=tutorial sourcetype="access_combined_wcookie" limits the search to the web access logs from all three web servers.
-stats count AS event_count BY host, status makes one row per host and status combination and counts the events in each. Its output is a new table, so the original events and fields are no longer available after it.
-sort - event_count orders the rows by count, largest first.

## 4. Screenshots / Evidence
![screenshot 01.png](screenshots/01.png)

## 5. Findings and Conclusion
Conclusion: www1, www2 and www3 each have a large number of status 200 events (11,835, 11,261 and 11,186 in the visible rows). The next largest groups are far smaller, mostly 503 and 4xx codes in the 246 to 329 range.

## 6. False Positive / False Negative Assessment
### False Positives
Not applicable

### False Negatives
Not applicable

### Detection Limitations
The table shows how many events each group has, but hides the individual events. It can't show which URLs, client IPs or times are behind a status code.

## 7. Recommendations
The operations manager should review the 503 rows on each host, because they are the largest non-200 group in the visible rows

**End of Investigation Report**
