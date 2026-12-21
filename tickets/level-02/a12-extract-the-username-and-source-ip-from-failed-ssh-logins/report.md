# PART 2: INVESTIGATION REPORT

## 1. Investigation Objective
Extract the username and source IP from failed password events on www1, www2 and www3 in index tutorial (time range: All time), check the extraction, and list the 10 source IPs with the most failed logins.

## 2. SPL Query
```spl
--- Query 1 ---
index=tutorial sourcetype=secure-2 host IN (www1, www2, www3) "Failed password"
| rex "(?i)failed password for (?:invalid user )?(?<ssh_user>\S+) from (?<ssh_src_ip>\d{1,3}(?:\.\d{1,3}){3})"
| head 10
| table _time, host, ssh_user, ssh_src_ip

--- Query 2 ---
index=tutorial sourcetype=secure-2 host IN (www1, www2, www3) "Failed password"
| rex "(?i)failed password for (?:invalid user )?(?<ssh_user>\S+) from (?<ssh_src_ip>\d{1,3}(?:\.\d{1,3}){3})"
| where isnull(ssh_user) OR isnull(ssh_src_ip)

--- Query 3 ---
index=tutorial sourcetype=secure-2 host IN (www1, www2, www3) "Failed password"
| rex "(?i)failed password for (?:invalid user )?(?<ssh_user>\S+) from (?<ssh_src_ip>\d{1,3}(?:\.\d{1,3}){3})"
| stats count BY ssh_src_ip
| sort - count
| head 10
```

## 3. Query Explanation
--- Query 1 ---
- head 10 keeps 10 events. table shows time, host, username and source IP in that order.

--- Query 2 ---
- where isnull(ssh_user) OR isnull(ssh_src_ip) returns events where either field is missing.

--- Query 3 ---
- stats count BY ssh_src_ip counts events per IP. sort - count puts the largest first. head 10 keeps the top 10.

## 4. Screenshots / Evidence
--- Query 1 ---
![screenshot 03.png](screenshots/03.png)

--- Query 2 ---
![screenshot 02.png](screenshots/02.png)

--- Query 3 ---
![screenshot 01.png](screenshots/01.png)

## 5. Findings and Conclusion
there is no event has no username or no source IP in "failed password"

## 6. Verdict
### Verdict
[True Positive / False Positive]

### Explanation
Not applicable

## 7. Recommendations
The security lead should review the top IPs in Part C before taking action, because the counts show volume only, not intent.

**End of Investigation Report**
