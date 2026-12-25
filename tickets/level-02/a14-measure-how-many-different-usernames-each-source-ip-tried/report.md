# PART 2: INVESTIGATION REPORT

## SPL Queries & Evidence
```spl
index=tutorial host IN (www1, www2, www3) "failed password" sourcetype="secure-2"
| rex "(?i)failed password for (?:invalid user )?(?<user>\S+) from (?<src_ip>\d{1,3}(?:\.\d{1,3}){3})"
| stats count as failed_attempts, 
        dc(user) as usernames,
        dc(host) as "number of hosts", by src_ip
| sort 10 - usernames
```

### Query Explanation


### Evidence

**End of Investigation Report**
