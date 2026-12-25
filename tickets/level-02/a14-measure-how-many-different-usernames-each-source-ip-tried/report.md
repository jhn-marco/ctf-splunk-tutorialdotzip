# PART 2: INVESTIGATION REPORT

## Investigation Objective
Measure how many failed attempts and how many different usernames each source IP produced on www1, www2 and www3 (index tutorial, All time). Then compare two ways of listing the hosts targeted by the top IP.

## SPL Queries & Evidence
--- Query 1 ---
```spl
index=tutorial host IN (www1, www2, www3) "failed password" sourcetype="secure-2"
| rex "(?i)failed password for (?:invalid user )?(?<user>\S+) from (?<src_ip>\d{1,3}(?:\.\d{1,3}){3})"
| stats count as failed_attempts, 
        dc(user) as usernames,
        dc(host) as "number of hosts", by src_ip
| sort 10 - usernames
```

### Query Explanation
extracts the username and source IP from the raw text, ignoring case. For each IP it counts total attempts, distinct usernames and distinct hosts, then keeps the 10 IPs with the most distinct usernames.

### Evidence
![screenshot 01.png](screenshots/01.png)

--- Query 2 ---
```spl
index=tutorial host IN (www1, www2, www3) "failed password" sourcetype="secure-2"
| rex "(?i)failed password for (?:invalid user )?(?<user>\S+) from (?<src_ip>\d{1,3}(?:\.\d{1,3}){3})"
| where src_ip == "87.194.216.51"
| stats count as failed_attempts, 
        list(host) as list_host
        values(host) as values_host
        by src_ip
```

### Query Explanation
filters to the top IP from Part A and lists the hosts it hit in two ways. values() returns each host once. list() returns one host per event.

### Evidence
![screenshot 03.png](screenshots/03.png)

--- Query 3 ---
```spl
index=tutorial sourcetype="secure-2" host IN (www1, www2, www3) "failed password"
| rex "(?i)failed password for (?:invalid user )?(?<user>\S+) from (?<src_ip>\d{1,3}(?:\.\d{1,3}){3})"
| where src_ip="87.194.216.51"
| stats count BY src_ip, user, host
| sort 0 src_ip, user, host
| stats sum(count) AS failed_attempts,
        list(host) AS hosts,
        list(count) AS attempts_per_host
        BY src_ip, user
| sort - failed_attempts
```

### Query Explanation
bonus, this search shows, for IP 87.194.216.51, how many failed attempts each username made and how those attempts split across the three web servers.

### Evidence
![screenshot 02.png](screenshots/02.png)

## Recommendations
the security lead should review the top IPs by distinct usernames before taking action, because the counts show behavior, not intent.

**End of Investigation Report**
