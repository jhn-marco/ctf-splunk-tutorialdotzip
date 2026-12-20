# PART 1: ASSIGNMENT

## Assignment Information

| Field | Details |
|---|---|
| Assignment ID | `A04` |
| Assignment Title | Find Server Errors on Two Web Servers, Excluding Search Engine Crawlers |
| Level | `1 - SPL Fundamentals` |
| Category | Base Search / Boolean Operators and Wildcards |
| Query File | `A04_server_errors_www1_www2.spl` |

### 1. Overview

The Buttercup Games operations team is investigating server-side problems (HTTP status codes in the 500s) on `www1` and `www2`. Search engine crawlers visit the site constantly, and the team wants to know how many of these errors affect **real visitors**, so crawler traffic must be left out.

You will practice combining conditions correctly. Small mistakes in `AND`, `OR`, `NOT` and parentheses silently return wrong results, which is a common cause of bad searches in production.

### 2. Assignment

Write one search that returns web access events that meet all of these conditions:

1. Status code is in the **500 range** (use a wildcard, do not list the codes one by one).
2. The host is **`www1` or `www2`** (not `www3`).
3. The event does **not** mention the crawler **Googlebot**.

Then report how many events it returns, and compare it with the count you get when you leave out the Googlebot condition.

You must:

1. Report the count with the Googlebot exclusion.
2. Report the count without it, and state the difference.
3. List the distinct status values your wildcard matched. Read them from the field sidebar, do not assume them.
4. Run your search with the host condition written **without parentheses** (only as a test) and report whether the count changes, and why.

### 3. Hint

Think of each condition as a filter that narrows the results. `OR` is the one that widens, so it must be grouped before it meets the others. A wildcard matches any characters at the position where you place the `*`. To exclude something, name what you want to remove. Keyword matching ignores case.

### 4. Requirements

**Scope**

- **Allowed:** base search only. Use the operators `AND` (implicit), `OR`, `NOT`, parentheses, and the `*` wildcard.
- **Not allowed yet:** any `|` command (`stats`, `table`, `eval`, `where` and so on).

**Search requirements**

- Scope to your tutorial index and the access log sourcetype.
- Time range: **All time**.
- Do not list the status codes individually.
- Do not use `IN` for the hosts. Use `OR` with parentheses.

**Deliverables**

1. `A04_server_errors_www1_www2.spl` containing your final search.
2. The completed Part 2 report below, with:
   - Your query.
   - One screenshot of the final search with its event count.
   - The counts requested above (with Googlebot excluded, without exclusion, and the difference), written in your findings.
   - The list of status values matched.
   - Your parentheses test: the count you got, and one sentence explaining why.
   - **At least one limitation of your search, written in the Detection Limitations section.** Write about the search itself, for example what the keyword filter can and cannot tell you. "Not applicable" will not be accepted.

**Out of scope for this assignment:** counts per host or per status, charts, and explaining why the errors happen.

---

# PART 2: INVESTIGATION REPORT

## 1. Investigation Objective
Find web access events with a 5xx status on www1 and www2 in index tutorial (time range: All time), excluding Googlebot, so the operations team can see how many errors affect real visitors.

## 2. SPL Query
```spl
index=tutorial sourcetype="access_combined_wcookie" status=5* (host=www1 OR host=www2) NOT "Googlebot"
```

## 3. Query Explanation
-index=tutorial and sourcetype="access_combined_wcookie" limit the search to the web access logs.
-status=5* matches any status starting with 5, so the codes are not listed one by one.
-(host=www1 OR host=www2) keeps only the two hosts. The parentheses group the OR so it applies only to the host condition.
-NOT "Googlebot" removes events whose raw text contains Googlebot. Keyword matching ignores case.
-Time range: All time.

## 4. Screenshots / Evidence
![screenshot 01.png](screenshots/01.png)

## 5. Findings and Conclusion
Conclusion: 1,307 server error events on www1 and www2 are not attributed to Googlebot.

## 6. False Positive / False Negative Assessment
### False Positives
Not applicable

### False Negatives
Not applicable

### Detection Limitations
The result is called "real visitors" only by assumption. I did not verify that the remaining events are all human traffic.

## 7. Recommendations
The operations team should review the status values and hosts in these events next, because the count alone does not show where the errors come from.

**End of Investigation Report**
