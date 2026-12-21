# PART 1: ASSIGNMENT

## Assignment Information

| Field | Details |
|---|---|
| Assignment ID | `A12` |
| Assignment Title | Extract the Username and Source IP from Failed SSH Logins |
| Level | `2 - Data Analysis` |
| Category | Text Extraction / Authentication Activity |
| Query File | `A12_extract_ssh_user_and_ip.spl` |

### 1. Overview

The Buttercup Games security lead wants to know **where failed SSH logins on the web servers come from**. The login messages contain the username and the source IP inside the message text, but you cannot count or group by them unless they are available as fields.

You worked with these events earlier, when you isolated failed password events on the three web servers. Now you will pull the values out of the raw text yourself.

### 2. Assignment

Part A: Start from the failed password events on `www1`, `www2` and `www3`. Extract two new fields from the raw text: the **username** and the **source IP**. Show a sample of 10 events as a table with these columns, in this order: the event time, the host, the username field, and the source IP field.

Part B: Check the extraction. Find out whether **any** failed password event has no username or no source IP after your extraction.

Part C: Using your new source IP field, show the **10 source IPs with the most failed logins**, with the count, largest first.

You must:

1. Before you write any extraction, open **All Fields** in your sidebar and report whether Splunk already shows a field for the username or the source IP. State what you found.
2. Name your new fields so they do not clash with any existing field name.
3. Make your extraction work for **every** shape of failed password message in the data. Open at least five different events and describe how the message differs (for example, in who is named and in how the words are written).
4. Report the number of events your base search returns, and the result of the check in Part B.
5. Report the 10 rows of Part C.
6. Explain in one or two sentences what your extraction pattern assumes about the message text.

### 3. Hint

Extraction from raw text works by describing the **text around** the value you want, then capturing the value itself in a named group. Read several raw events first. Look for what comes right before the value, what comes right after it, and what changes between events. Where the text is optional in some messages, your pattern must allow for that. Test your pattern on the narrowest set of events first, then widen it.

### 4. Requirements

**Scope**

- **Allowed:** a base search, then `rex`, `table`, `where` (with `isnull` or `isnotnull`), `stats` with `count`, `sort`, and `head`.
- **Not allowed yet:** `eval` assignments beyond what you need for a check, `rename`, `case`, `coalesce`, `dedup`, `eventstats`, `timechart`, lookups, and any other command not listed above.

**Search requirements**

- Scope to your tutorial index, the authentication sourcetype, and the three web server hosts. Filter on the failed password message text.
- Time range: **All time**.
- Do not hard-code usernames or IP addresses in your pattern.
- Save all three searches in the `.spl` file, with a comment line above each.

**Deliverables**

1. `A12_extract_ssh_user_and_ip.spl` containing all three searches.
2. The completed Part 2 report below, with:
   - All three queries.
   - A screenshot of each result.
   - Your answers to requirements 1 to 6, each written in your findings.
   - The fields you used (original and new), with a verified status for each original field.
   - **At least one limitation of your extraction, written in the Detection Limitations section.** "Not applicable" will not be accepted. Think about what your pattern assumes, and what it would do with a message it does not expect.

**Report checklist (read before sending):**

- Every "you must" item has its own sentence.
- Your Query Explanation describes each final query exactly as written, including what each part of your pattern matches.
- Every number in your findings appears in a screenshot.

**Out of scope for this assignment:** judging whether any IP or user is malicious, geolocation, time analysis, and charts.
