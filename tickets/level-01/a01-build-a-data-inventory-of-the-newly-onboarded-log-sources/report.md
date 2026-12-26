# PART 2: INVESTIGATION REPORT

## 1. Investigation Objective
The objective of this investigation is to identify the log sources in index tutorial  by sourcetype, source, host, event count and time coverage, so the team knows what data exists before any investigation starts.

## 2. SPL Query
```spl
index=tutorial earliest=0
| stats count as event_count 
        min(_time) as earliest_event
        max(_time) as latest_event
        by index, sourcetype, source, host
| convert ctime(earliest_event),
          ctime(latest_event)
| sort - event_count
```

## 3. Query Explanation
-index=tutorial earliest=0 searches the tutorial index over all time. No wildcards on sourcetype or source.
-stats count, min(_time), max(_time) BY index, sourcetype, source, host makes one row per combination and gives its event count, first event and last event.
-convert ctime(...) changes the epoch times into readable dates.
-sort - "event count" puts the largest sources first.

## 4. Screenshots / Evidence
![screenshot 02.png](screenshots/02.png)

## 5. Findings and Conclusion
Fact: The data has 8 sources in 1 index (tutorial), 3 sourcetypes (vendor_sales, access_combined_wcookie, secure-2) and 5 hosts (vendor_sales, www1, www2, www3, mailsv)
Conclusion: The data covers one week of web, authentication and sales logs and can support analysis of those. Field names still need to be verified.

## 6. False Positive / False Negative Assessment
### False Positives
Not applicable

### False Negatives
Not applicable

### Detection Limitations
Not applicable

## 7. Recommendations
The platform team should save this inventory as a data catalog

**End of Investigation Report**