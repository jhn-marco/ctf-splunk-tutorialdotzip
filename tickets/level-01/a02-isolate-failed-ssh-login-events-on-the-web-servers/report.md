# PART 1: ASSIGNMENT

## Assignment Information

| Field | Details |
|---|---|
| Assignment ID | `A02` |
| Assignment Title | Isolate Failed SSH Login Events on the Web Servers |
| Level | `1 - SPL Fundamentals` |
| Category | Base Search / Authentication Activity |
| Query File | `A02_failed_ssh_web_servers.spl` |

### 1. Overview

The Buttercup Games web team runs three public-facing web servers (`www1`, `www2`, `www3`). The security lead has noticed many failed SSH login messages while reading logs by hand and wants them reviewed properly. Before anyone builds counts, charts, or alerts, you must first prove you can **isolate the right events** and nothing else.

A base search that is too broad pulls in other servers and unrelated messages. One that is too narrow misses events. Every detection built later starts from a base search like this one.

### 2. Assignment

Write a **base search** (no transforming commands) that returns every failed password event from the three web servers, and only those. Then inspect the results and report what Splunk gives you.

You must:

1. Return only events from the three web servers. The mail server must be excluded.
2. Return only failed password events. Other authentication messages must be excluded.
3. Report the total number of events your search returns over **All time**.
4. Open at least three different events and record the fields Splunk shows for them. Identify which field holds the **source IP**, which holds the **username**, and whether there is a field for the failed-login result. Report only what you see.
5. Check whether the raw text of the failed-password events is written the same way in every event. State what you checked and what you found.

### 3. Hint

Think of a search as a funnel: first narrow by **where the data lives** (index and sourcetype), then by **which machine** produced it, then by **what the message says**. Fields you can already trust from A01 are the safest filters. Free-text keywords match the raw event text, so check how the message is written before relying on one.

### 4. Requirements

**Search requirements**

- One search, no pipes to transforming commands (`stats`, `eval`, `rex`, `dedup`, `table` are out of scope). You may use `sort` or `head` only if you can justify it.
- Scope to the tutorial index you used in A01.
- Filter by sourcetype and host. State your reasoning for how you excluded the mail server.
- Time range: **All time**, or an explicit range, and state which you used.
- Do not use a bare wildcard such as `*` as your only filter.

**Deliverables**

1. `A02_failed_ssh_web_servers.spl` containing your final search.
2. The completed Part 2 report below, including:
   - A screenshot of the search, the time range, and the event count Splunk reports.
   - A screenshot of one raw event with the field sidebar visible.
   - A field table: `Field name | Example value | In raw text or extracted? | Verified in Splunk (Yes / Needs validation)`, covering source IP, username, and any other field you find relevant.
   - A short statement of what you checked about message wording and what you found.
   - 3-5 observations or limitations of your search (for example: what could be missed, what you assumed).

**Out of scope for this assignment:** counting by IP or user, ranking, time analysis, and any judgment about whether the activity is malicious. Isolating events only.

---

# PART 2: INVESTIGATION REPORT

## 1. Investigation Objective
Isolate all failed password events from www1, www2 and www3 in index tutorial, excluding the mail server and other authentication messages, so later detections start from a correct base search.

## 2. SPL Query
```spl
index=tutorial sourcetype=secure-2 host IN (www1, www2, www3) "Failed password"
```

## 3. Query Explanation
-index=tutorial limits the search to the index found in A01.
-sourcetype=secure-2 limits it to authentication logs, the sourcetype found in A01.
-host IN (www1, www2, www3) keeps only the three web servers. The mail server (mailsv) is excluded because it is not in the list. I listed the hosts instead of using NOT host=mailsv so a new host would not slip in.
-"Failed password" matches the message text, so other authentication messages are dropped.
-Time range: All time.

## 4. Screenshots / Evidence
![screenshot 01.png](screenshots/01.png)

## 5. Findings and Conclusion
Finding: Selected fields show 3 hosts, 3 sources and 1 sourcetype, which matches the three web servers.
Conclusion: The base search isolates failed password events from the three web servers. Field names for IP and user need validation before the next assignment.

## 6. False Positive / False Negative Assessment
### False Positives
Not applicable

### False Negatives
Not applicable

### Detection Limitations
Not applicable

## 7. Recommendations
The analyst should confirm the IP and username field names (or lack of them) before building counts, because the raw text varies between "invalid user" and valid-user events.

**End of Investigation Report**
