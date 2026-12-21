# PART 2: INVESTIGATION REPORT

## 1. Investigation Objective
Find successful (status 200) responses under 1 KB on www2 in index tutorial (time range: All time), count them per page path, and compare a calculated filter with a base-search filter, so the web team can see which pages return tiny responses.

## 2. SPL Query
```spl
--- Query 1 ---
index=tutorial sourcetype="access_combined_wcookie" host=www2 status=200
| eval kb=bytes/1024
| where kb<1

--- Query 2 ---
index=tutorial sourcetype="access_combined_wcookie" host=www2 status=200
| eval kb=bytes/1024
| where kb<1
| stats count BY uri_path
| sort - count

--- Query 3 ---
index=tutorial sourcetype="access_combined_wcookie" host=www2 status=200 bytes<1024
```

## 3. Query Explanation
--- Query 1 ---
- index=tutorial sourcetype="access_combined_wcookie" host=www2 status=200 limits the search to successful www2 web access events, using field filters.
- eval kb=bytes/1024 converts bytes to kilobytes. It is not rounded, so the decision uses the exact value.
- where kb<1 keeps only events where the exact value is below 1 KB.

--- Query 2 ---
- The first three lines are the same as Part A.
- stats count BY uri_path makes one row per page path with its number of small responses.
- sort - count puts the largest count first.

--- Query 3 ---
- The base search adds bytes<1024. It filters on the stored bytes value with no calculation and no pipe.
- Time range: All time for all three.

## 4. Screenshots / Evidence
--- Query 1 ---
![screenshot 01.png](screenshots/01.png)

--- Query 2 ---
![screenshot 02.png](screenshots/02.png)

--- Query 3 ---
![screenshot 03.png](screenshots/03.png)

## 5. Findings and Conclusion
- Conclusion: 2,430 successful responses on www2 are under 1 KB. /cart.do has the most (785). The two filters give the same result.
- The search covers only status 200 on www2. Small responses with other status codes, or on other hosts, are missed.

## 6. Verdict
### Verdict
[True Positive / False Positive]

### Explanation
N/A

## 7. Recommendations
The analyst should check whether these small responses are normal for those pages before calling them incomplete, because a small size alone does not prove a problem.

**End of Investigation Report**
