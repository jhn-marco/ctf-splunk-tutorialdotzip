# PART 2: INVESTIGATION REPORT

## 1. Investigation Objective
Return the 20 newest web access events with status 503 on www1 in index tutorial (time range: All time), as a five-column table with readable names and a formatted time, for the operations manager's status email.

## 2. SPL Query
```spl
index=tutorial sourcetype="access_combined_wcookie" host=www1 status=503 
| eval Time = strftime(_time, "%Y-%m-%d %H:%M:%S")
| rename  host as "Server", clientip as "Client IP", uri_path as "Page", bytes as "Bytes Sent"
| sort 20 - Time
| table "Time", Server, "Client IP", "Page", "Bytes Sent"
```

## 3. Query Explanation
- index=tutorial sourcetype="access_combined_wcookie" host=www1 status=503 limits the search to 503 events on www1, using field filters.
- sort 20 - _time orders by the real time value, newest first, and keeps 20 rows. It runs before the conversion because _time is still a time value at this point.
- eval Time=strftime(_time, "%Y-%m-%d %H:%M:%S") creates a text field Time formatted as year-month-day hour:minute:second.
- rename host AS Server, clientip AS "Client IP", uri_path AS Page, bytes AS "Bytes Sent" gives the columns their reader-friendly names. Names with spaces are in double quotes.
- table Time, Server, "Client IP", Page, "Bytes Sent" keeps only these five columns, in this order. It uses the new names because the rename has already run.
- Time range: All time.

## 4. Screenshots / Evidence
![screenshot 01.png](screenshots/01.png)

## 5. Findings and Conclusion
Names with spaces: Client IP and Bytes Sent need double quotes in both rename and table. Without quotes, Splunk reads the space as the end of the name. Names without spaces (Time, Server, Page) need no quotes.
Conclusion: The table shows the 20 newest 503 errors on www1 with clear column names and a consistent time format.

## 6. Verdict
### Verdict
[True Positive / False Positive]

### Explanation
N/A

## 7. Recommendations
The operations manager should state the timezone in the email, because the table doesn't show it.

**End of Investigation Report**
