# PART 1: ASSIGNMENT

## Assignment Information

| Field | Details |
|---|---|
| Assignment ID | `A14` |
| Assignment Title | Measure How Many Different Usernames Each Source IP Tried |
| Level | `2 - Data Analysis` |
| Category | Distinct and Multivalue Statistics / Authentication Activity |
| Query File | `A14_distinct_usernames_per_ip.spl` |

### 1. Overview

In A12 you counted failed SSH logins per source IP. The security lead now points out that **a high count alone is not enough**. One address that retries a single account many times behaves differently from one that tries **many different accounts**. She wants to see both measures side by side, and which servers each address targeted.

This is a measurement exercise. You are not asked to decide whether any address is malicious.

### 2. Assignment

Part A: For failed password events on `www1`, `www2` and `www3`, build a table with **one row per source IP** and these columns, in this order: the source IP, the number of failed attempts, the number of **distinct usernames** tried, and the number of **distinct hosts** targeted. Show the **10 IPs with the most distinct usernames**, largest first.

Part B: Pick the IP at the top of Part A. For that IP only, show the **list of hosts** it attacked in two ways, one using a function that returns each distinct value once, and one using a function that keeps every occurrence. Compare the two outputs.

You must:

1. Reuse your extraction from A12 for the username and source IP, and make sure it handles **every** message shape in the data. Report the number of events your base search returns and the number your extraction covers.
2. Report the 10 rows of Part A.
3. Explain in one or two sentences what the difference is between the **attempts** column and the **distinct usernames** column for the top row, and what it suggests about the way that IP behaved.
4. For Part B, report what each of the two functions returned, and explain the difference.
5. State what happens to the output of the multivalue function if you place it in a `table` or a `stats` result: how do the values appear?
6. Explain in one sentence why the number of distinct usernames can never be larger than the number of attempts.

### 3. Hint

Counting rows and counting **different** values are separate measures, and `stats` can compute several at once, each with its own name. Some functions return **one value per group**, and others return a **multivalue field** containing several values. Check what each function does with repeated values before you choose. Use a case-insensitive pattern, and compare your extracted count with your base search count before you trust the results.

### 4. Requirements

**Scope**

- **Allowed:** a base search, then `rex`, `stats` with `count`, `dc`, `values` and `list`, `sort`, `head`, `where`, and `table`.
- **Not allowed yet:** `eval` assignments, `mvexpand`, `rename`, `case`, `coalesce`, `dedup`, `eventstats`, `streamstats`, `timechart`, lookups, and any other command not listed above.

**Search requirements**

- Scope to your tutorial index, the authentication sourcetype, and the three web server hosts. Filter on the failed password text.
- Time range: **All time**.
- Do not hard-code any IP address or username in Part A. In Part B you may filter on the IP you picked.
- Save both searches in the `.spl` file, with a comment line above each (see the comment syntax from A13).
