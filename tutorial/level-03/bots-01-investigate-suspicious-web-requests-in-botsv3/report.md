# PART 1: ASSIGNMENT

## Assignment Information

| Field | Details |
|---|---|
| Assignment ID | BOTS-01 |
| Title | Investigate Suspicious Web Requests in BOTSv3 |
| Level | 3 - Intermediate SPL |
| Category | Web Logs / Threat Hunting |
| Query File | botsv3_web_requests.spl |

### 1. Overview

You have received the Boss of the SOC Version 3 (BOTSv3) dataset for a security investigation.

Your task is to investigate web and IIS-related activity within the dataset using Splunk Search Processing Language (SPL). The investigation focuses on identifying potentially suspicious web requests, including high-volume client IP addresses, unusual HTTP status codes, and unexpected URI paths.

You must examine the available events, identify relevant web-related data sources, and determine whether the observed activity warrants further investigation.

**Important:** Field names and sourcetypes may vary across datasets. Verify the available fields in Splunk before using them in your searches. Do not assume that a particular field exists without validating it.

### 2. Assignment

Using Splunk and the BOTSv3 dataset, conduct an investigation into potentially suspicious web/IIS activity.

Your investigation must address the following objectives:

1. **Identify Relevant Web Events**
   - Search the `index=botsv3` index.
   - Identify web or IIS-related events.
   - Focus on sourcetypes containing `iis` or `web`, if available.
   - Examine available event fields and determine which are relevant to the investigation.

2. **Identify High-Volume Clients**
   - Identify client IP addresses generating the highest number of web requests.
   - Determine which URI paths these clients accessed.
   - Investigate whether their request patterns appear unusual or potentially automated.

3. **Investigate HTTP Status Codes**
   - Examine HTTP response status codes.
   - Identify unusual or potentially suspicious responses, including 401, 403, 404, and 500.
   - Look for other unexpected status codes present in the dataset.
   - Determine whether particular clients or URI paths are associated with notable response patterns.

4. **Build a Final Investigation Summary**
   - Combine relevant investigation results into one final summary table.
   - Include meaningful fields such as client IP, requested URI path, request count, and HTTP status information, depending on the fields available.
   - Use clear, human-readable column names.
   - Ensure the final output highlights notable activity rather than presenting unrelated raw events.

5. **Analyze and Interpret Findings**
   - Explain what the observed activity suggests.
   - Identify potentially suspicious patterns that require additional investigation.
   - Distinguish between unusual activity and confirmed malicious behavior.
   - Recommend appropriate follow-up checks based on the findings.

### 3. Hint

Start broad by examining the available sourcetype and host metadata within `index=botsv3`. Identify which event sources contain web or IIS-related information before narrowing your investigation.

Once you understand the available fields, consider using aggregation commands such as `stats` to summarize client activity and `where` to narrow the results to notable conditions.

Think about how calculated fields could help make the results easier to interpret.

Do not assume that every unusual HTTP response represents malicious activity. Consider the surrounding request patterns and available evidence.

### 4. Requirements

Your investigation must satisfy the following requirements:

**SPL Development**
- Create one final SPL query and save it as `botsv3_web_requests.spl`.
- Use `index=botsv3` as the primary data source.
- Include at least one `stats` aggregation.
- Include at least one `eval` command or calculated field.
- Include a `where` filter to identify suspicious or notable activity.
- Use human-readable output column names.
- Ensure the final query produces a meaningful investigation summary.

**Query Explanation**
- Explain the purpose of each major SPL command.
- Describe how the query identifies relevant web activity.
- Explain how the aggregation and filtering contribute to identifying notable behavior.
- Explain any calculated fields and why they are useful.

**Analysis and Interpretation**
- Present findings based on the actual search results.
- Explain which clients, URI paths, or HTTP response patterns deserve attention.
- Distinguish suspicious indicators from confirmed malicious activity.
- Provide a conclusion supported by the investigation evidence.

**Detection Assessment**

Your investigation must include:

- **False Positives:** Identify legitimate activities that could trigger your detection conditions.
- **False Negatives:** Explain suspicious activities your query might fail to identify.
- **Detection Limitations:** Discuss limitations caused by missing fields, incomplete logs, unavailable context, or the detection logic.
- **Recommendations:** Suggest improvements to monitoring, detection logic, or additional investigation steps.

**Screenshots and Evidence**
- Include at least one screenshot showing the final SPL query and its results in Splunk.
- Ensure the screenshot provides readable evidence of the investigation.
- Place screenshots in the Screenshots / Evidence section of your generated report.

### 5. Deliverables

Submit the following:

1. **Final SPL Query**
   - A working SPL query saved as `botsv3_web_requests.spl`.

2. **Query Explanation**
   - A clear explanation of the major commands, calculations, aggregations, and filters used.

3. **Screenshot Evidence**
   - At least one screenshot showing the final search query and its results in Splunk.

4. **Findings and Conclusion**
   - A summary of notable clients, URI paths, HTTP status patterns, and their potential security significance.
   - A conclusion supported by the actual investigation results.

5. **False Positive / False Negative Assessment**
   - An explanation of possible legitimate matches and suspicious activity that could be missed.

6. **Detection Limitations**
   - An assessment of the limitations of the query and available dataset.

7. **Recommendations**
   - Practical recommendations for improving detection, monitoring, and follow-up investigation.

**Important:** Base all findings on the actual BOTSv3 search results. Do not invent statistics, assume malicious intent without supporting evidence, or report activity that you have not verified in Splunk.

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
