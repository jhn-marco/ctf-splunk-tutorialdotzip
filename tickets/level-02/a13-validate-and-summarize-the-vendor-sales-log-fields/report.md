# PART 2: INVESTIGATION REPORT

## Investigation Objective
Validate the fields in the vendor sales log (index tutorial, sourcetype vendor_sales, All time). Check that the account ID has a consistent length, and summarize events by code.

## SPL Queries & Evidence
--- Query 1 ---
```spl
index=tutorial sourcetype="vendor_sales"
| head  10
| table _time, VendorID, Code, AcctID
```

### Query Explanation
- lists the 10 newest events and shows the time, vendor ID, code and account ID, so the field values can be read and compared with the raw text.

### Evidence
![screenshot 03.png](screenshots/03.png)

--- Query 2 ---
```spl
index=tutorial sourcetype="vendor_sales"
| eval acct_id_length = len(AcctID) 
| stats count by  acct_id_length
```

### Query Explanation
- measures the length of the account ID in every event and counts how many events have each length. It shows whether the account IDs are consistent.

### Evidence
![screenshot 02.png](screenshots/02.png)

--- Query 3 ---
```spl
index=tutorial sourcetype="vendor_sales"
| stats count by Code
| sort - count
```

### Query Explanation
- counts the events for each code and lists the largest group first. It gives a first summary of the data by code.

### Evidence
![screenshot 01.png](screenshots/01.png)

**End of Investigation Report**
