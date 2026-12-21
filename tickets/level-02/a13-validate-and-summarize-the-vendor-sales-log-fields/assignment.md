# PART 1: ASSIGNMENT

## Assignment Information

| Field | Details |
|---|---|
| Assignment ID | `A13` |
| Assignment Title | Validate and Summarize the Vendor Sales Log Fields |
| Level | `2 - Data Analysis` |
| Category | Structured Field Parsing / Data Quality |
| Query File | `A13_validate_vendor_sales.spl` |

### 1. Overview

The Buttercup Games sales operations team receives a log of vendor sales events. Each event is a short line of `name=value` pairs. Before the data is used in any report, they need confirmation that Splunk reads each field **correctly**, especially the long **account numbers**, and a first summary by sales **code**.

This assignment checks data quality on a structured log. (The roadmap planned a JSON exercise here. The dataset has no JSON or XML, so this exercise replaces it.)

### 2. Assignment

Part A: Show the **10 newest** events from the vendor sales data as a table with these columns, in this order: the event time, the vendor ID, the code, and the account ID.

Part B: Validate the account ID. Use a calculation to measure the **length** of the account ID in every event, and summarize how many events have each length.

Part C: Summarize the events by **code**, with the count per code, largest first.

You must:

1. Before you write any extraction, open **All Fields** and report whether Splunk already shows fields for the vendor ID, the code, and the account ID. State the exact names you see.
2. For three of the events in Part A, compare the account ID in your table with the account ID in the **raw event text**, digit by digit. State whether they match exactly.
3. Report the result of Part B: each length found and its count. State what it tells you about the data.
4. Report the number of rows in Part C, and the top and bottom codes.
5. **Check your work:** show that the counts of Part B add up to the same total as the counts of Part C, and that both equal the number of events a plain base search returns. State all three numbers.
6. Explain in one or two sentences why an account ID or a vendor ID should be treated as **text, not as a number**, even though it contains only digits.

### 3. Hint

If Splunk has already extracted a field, you can use it directly. Check first, and extract it yourself only if it is missing. Calculations create new fields from existing ones. Text fields have a length, and a function can measure it. A summary needs its own search, because `stats` keeps only the fields it groups or calculates.

### 4. Requirements

**Scope**

- **Allowed:** a base search, then `eval` (including `len`), `stats` with `count`, `sort`, `head`, `table`, and `rex` only if a field is missing.
- **Not allowed yet:** `rename`, `case`, `coalesce`, `dedup`, `eventstats`, `timechart`, `dc`, and any other command not listed above.

**Search requirements**

- Scope to your tutorial index and the sourcetype you found for the vendor sales log in A01.
- Time range: **All time**.
- Do not hard-code any counts or lengths in your queries.
- Save all three searches in the `.spl` file, with a comment line above each.

**Deliverables**

1. `A13_validate_vendor_sales.spl` containing all three searches.
2. The completed Part 2 report below, with:
   - All three queries.
   - A screenshot of each result, and of the All Fields check.
   - Your answers to requirements 1 to 6, each written in your findings.
   - The fields you used, with a verified status for each.
   - **At least one limitation of your searches, written in the Detection Limitations section.** "Not applicable" will not be accepted. Think about what a length check can and cannot prove about an account number.

**Report checklist (read before sending):**

- Every "you must" item has its own sentence.
- Your Query Explanation describes each final query exactly as written.
- Every number in your findings appears in a screenshot.

**Out of scope for this assignment:** what the codes mean, money amounts, time analysis, and charts. The log does not say what a code stands for, so do not guess.
