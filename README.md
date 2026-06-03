# Linux System Monitoring Tool

The Go backend parses /proc/ files at an interval, processes the data into meaningful metrics and sends them to a frontend dashboard using Server Sent Events.

## Notes

New concepts used:
- I/O operations using os, bufio packages
- Type conversions using strconv
- time package - ticker and sleep functions
- REST api endpoints, static file serving using net/http package
- struct to json conversion using encoding/json package
- setting up an sse endpoint and serving data
- setting up js script for fetching and displaying sse data