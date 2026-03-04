# System Monitoring Tool

## Core features
- Real time CPU, RAM, Disk, Network, Process monitoring
- Display system logs
- Analytics Dashboard with graphs, charts, tables etc

## Architecture
- Go backend app collects system stats, logs and streams an api endpoint using websocket
- Frontend: A React app starts a websocket connection with backend, fetches real time data and displays dashboard

## Tools & Libraries used
- shirou/gopsutil - System metrics collection
- gorrila/websocket - Websocket integration
- hpcloud/tail - Log tailing

- net/http - Serving dashboard & API
- os, io - File handling & Reading system logs
- time - Handling polls
- encoding/json, sync, atomic