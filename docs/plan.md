# System Monitoring Tool

## Core features
- Real time CPU, RAM, Disk, Network, Process monitoring
- Display system logs
- Analytics Dashboard with graphs, charts, tables etc

## Architecture
- A goroutine parses /proc files and stores structured metrics data
- Main Go thread streams the data to an api endpoint using websocket
- A React app starts a websocket connection with backend, fetches real time data and displays charts, graphs, monitor dashboard

## Project Structure
```bash
./
main.go
metrics/
    parser.go
ws/
    streamer.go
dashboard/
    react or vanilla-js frontend
```

## Tools & Libraries used
- gorrila/websocket - Websocket integration
- hpcloud/tail - Log tailing

- net/http - Serving dashboard & API
- os, io - File handling & Reading system logs
- time - Handling polls
- encoding/json, sync, atomic