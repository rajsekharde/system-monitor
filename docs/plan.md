# System Monitoring Tool

## Core features
- Real time CPU, RAM, Disk, Network, Process monitoring
- Display system logs
- Analytics Dashboard with graphs, charts, tables etc

## Architecture
- C process parses /proc files and writes structured data to a Unix socket
- Go process collects data from the socket and streams it to api endpoint using websocket
- A React app starts a websocket connection with backend, fetches real time data and displays charts, graphs, monitor dashboard

## Project Structure
```bash
./
collector/
    main.c
    proc_parser.c
    proc_parses.h
    socket_writer.c
    socket_writer.h
streamer/
    main.go
    socket_reader.go
    websocket_server.go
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