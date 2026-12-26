# PART 2: INVESTIGATION REPORT

## Investigation Objective
The objective of this investigation is to identify the log sources in index tutorial  by sourcetype, source, host, event count and time coverage, so the team knows what data exists before any investigation starts.

## SPL Queries & Evidence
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

### Query Explanation
-index=tutorial earliest=0 searches the tutorial index over all time. No wildcards on sourcetype or source.
-stats count, min(_time), max(_time) BY index, sourcetype, source, host makes one row per combination and gives its event count, first event and last event.
-convert ctime(...) changes the epoch times into readable dates.
-sort - "event count" puts the largest sources first.

### Evidence
![screenshot 02.png](screenshots/02.png)

## Recommendations
The platform team should save this inventory as a data catalog

**End of Investigation Report**
