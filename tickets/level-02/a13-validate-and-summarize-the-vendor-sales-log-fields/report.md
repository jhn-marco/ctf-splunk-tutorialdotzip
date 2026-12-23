# PART 2: INVESTIGATION REPORT

## 1. Investigation Objective
[Describe what you intend to investigate.]

## 2. SPL Query
```spl
--- Query 1 ---
index=tutorial sourcetype="vendor_sales"
| head 10
| table _time, VendorID,Code AcctID

--- Query 2 ---
index=tutorial sourcetype="vendor_sales"
| eval acct_id_length = len(AcctID)
| stats count by AcctID, acct_id_length

--- Query 3 ---
index=tutorial sourcetype="vendor_sales"
| stats count by Code
| sort - count
```

## 3. Query Explanation
--- Query 1 ---


--- Query 2 ---


--- Query 3 ---

## 4. Screenshots / Evidence
--- Query 1 ---


--- Query 2 ---


--- Query 3 ---

## 5. Findings and Conclusion
[Actual results, what they reveal, unusual activity, outcome.]

## 6. Verdict
### Verdict
[True Positive / False Positive]

### Explanation
[Explain why this is a true positive or false positive.]

## 7. Recommendations
[Actions based on findings.]

**End of Investigation Report**
