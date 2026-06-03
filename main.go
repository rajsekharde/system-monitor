package main

import (
	"encoding/json"
	"fmt"
	"net/http"
	"time"

	"github.com/rajsekharde/system-monitor/metrics"
)

func handleMetrics(w http.ResponseWriter, r *http.Request) {
	// Set headers to establish SSE connection
	w.Header().Set("Content-Type", "text/event-stream")
	w.Header().Set("Cache-Control", "no-cache")
	w.Header().Set("Connection", "keep-alive")
	w.Header().Set("Access-Control-Allow-Origin", "*")

	rc := http.NewResponseController(w)
	ticker := time.NewTicker(1 * time.Second)
	defer ticker.Stop()

	// Keep track of the "previous" value for comparison
	prev := metrics.GetMetrics()

	fmt.Println("Client started tracking metrics...")

	for {
		select {
		case <-r.Context().Done():
			fmt.Println("Client stopped tracking metrics (disconnected).")
			return
		case <-ticker.C:
			// Fetch the new current value
			curr := metrics.GetMetrics()

			// Prepare the struct
			metrics := process(prev, curr)

			// Update prevValue for the next second's loop
			prev = curr

			// Convert to JSON and send over SSE
			jsonData, _ := json.Marshal(metrics)
			fmt.Fprintf(w, "data: %s\n\n", jsonData)
			rc.Flush()
		}
	}
}

type ProcessedMetrics struct {
	RamTotal         float64 `json:"ramTotal"`
	RamAvailable     float64 `json:"ramAvailable"`
	RamUsage         float64 `json:"ramUsage"`
	CpuTotalTime     int     `json:"cpuTotalTime"`
	CpuIdleTime      int     `json:"cpuIdleTime"`
	CpuUsage         float64 `json:"cpuUsage"`
	DiskUtilization  float64 `json:"diskUtilization"`
	DiskIops         int     `json:"diskIops"`
	DiskThroughput   int     `json:"diskThroughput"`
	DiskReadLatency  float64 `json:"diskReadLatency"`
	DiskWriteLatency float64 `json:"diskWriteLatency"`
}

func process(prev, curr metrics.Metrics) ProcessedMetrics {
	// memory
	memPerc := (curr.Memory.Total - curr.Memory.Available) / curr.Memory.Total * 100

	// cpu
	dT := curr.CPU.TotalTime - prev.CPU.TotalTime
	dI := curr.CPU.TotalIdle - prev.CPU.TotalIdle
	cpuPerc := (1 - float64(dI)/float64(dT)) * 100

	// disk
	diskUtil := float64(curr.Disk.IOTime - prev.Disk.IOTime) / 10.0
	IOPS := curr.Disk.IOTime - prev.Disk.IOTime
	throughput := ((curr.Disk.ReadSectors + curr.Disk.WriteSectors) - (prev.Disk.ReadSectors + prev.Disk.WriteSectors)) * 512

	return ProcessedMetrics{
		curr.Memory.Total,
		curr.Memory.Available,
		memPerc,
		curr.CPU.TotalTime,
		curr.CPU.TotalIdle,
		cpuPerc,
		diskUtil,
		IOPS,
		throughput,
		0.0,
		0.0,
	}
}

func processMetrics() ProcessedMetrics {
	var pm ProcessedMetrics
	mPrev := metrics.GetMetrics()
	t := 30
	for i := range t {
		if i > 0 {
			// clear 14 lines of output
			fmt.Print("\033[14A")
		}

		m := metrics.GetMetrics()

		// memory
		memPerc := (m.Memory.Total - m.Memory.Available) / m.Memory.Total * 100

		// cpu
		dT := m.CPU.TotalTime - mPrev.CPU.TotalTime
		dI := m.CPU.TotalIdle - mPrev.CPU.TotalIdle
		cpuPerc := (1 - float64(dI)/float64(dT)) * 100

		// disk
		diskUtil := float64(m.Disk.IOTime-mPrev.Disk.IOTime) / 10.0
		IOPS := m.Disk.IOTime - mPrev.Disk.IOTime
		throughput := ((m.Disk.ReadSectors + m.Disk.WriteSectors) - (mPrev.Disk.ReadSectors + mPrev.Disk.WriteSectors)) * 512

		pm = ProcessedMetrics{
			m.Memory.Total,
			m.Memory.Available,
			memPerc,
			m.CPU.TotalTime,
			m.CPU.TotalIdle,
			cpuPerc,
			diskUtil,
			IOPS,
			throughput,
			0.0,
			0.0,
		}

		fmt.Println(pm)

		// fmt.Printf("Memory:\n")
		// fmt.Printf("   Total:\t%.2f %s\n", m.Memory.Total, m.Memory.Unit)
		// fmt.Printf("   Available:\t%.2f %s\n", m.Memory.Available, m.Memory.Unit)
		// fmt.Printf("   Usage:\t%.2f %%\n", memPerc)
		// fmt.Printf("CPU:\n")
		// fmt.Printf("   Total time:\t%d\n", m.CPU.TotalTime)
		// fmt.Printf("   Idle time:\t%d\n", m.CPU.TotalIdle)
		// fmt.Printf("   Usage:\t%.2f %%\n", cpuPerc)
		// fmt.Printf("Disk:\n")
		// fmt.Printf("   Utilization:\t%.2f %%\n", diskUtil)
		// fmt.Printf("   IOPS:\t%d operations/sec\n", IOPS)
		// fmt.Printf("   Throughput:\t%d bytes/sec\n", throughput)
		// fmt.Printf("   Read Latency:\t ms\n")
		// fmt.Printf("   Write Latency:\t ms\n")

		mPrev = m
		time.Sleep(1 * time.Second)
	}

	return pm
}

func main() {
	mux := http.NewServeMux()
	fs := http.FileServer(http.Dir("./dashboard"))

	mux.Handle("GET /", fs)
	mux.HandleFunc("GET /metrics", handleMetrics)

	fmt.Println("Listening on port 8000")
	http.ListenAndServe(":8000", mux)
}
