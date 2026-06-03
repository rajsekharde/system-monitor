package main

import (
	"fmt"
	"net/http"
	"time"

	"github.com/rajsekharde/system-monitor/metrics"
)

func handleRoot(w http.ResponseWriter, r *http.Request) {
	w.WriteHeader(http.StatusOK)
	fmt.Fprintln(w, "API running")
}

func serveApi() error {
	mux := http.NewServeMux()
	// mux.HandleFunc("GET /", handleRoot)
	fs := http.FileServer(http.Dir("./dashboard"))
	mux.Handle("GET /", fs)
	// mux.HandleFunc("GET /metrics", sseHandler)
	fmt.Println("Listening on port 8080")
	err := http.ListenAndServe(":8000", mux)
	if err != nil {
		return err
	}

	return nil
}

type ProcessedMetrics struct {
	RamTotal float64 `json:"ramTotal"`
	RamAvailable float64 `json:"ramAvailable"`
	RamUsage float64 `json:"ramUsage"`
	CpuTotalTime int `json:"cpuTotalTime"`
	CpuIdleTime int `json:"cpuIdleTime"`
	CpuUsage float64 `json:"cpuUsage"`
	DiskUtilization float64 `json:"diskUtilization"`
	DiskIops int `json:"diskIops"`
	DiskThroughput int `json:"diskThroughput"`
	DiskReadLatency float64 `json:"diskReadLatency"`
	DiskWriteLatency float64 `json:"diskWriteLatency"`
}

func processMetrics() ProcessedMetrics {
	mPrev := metrics.GetMetrics()
	t := 30
	for i := range t {
		if i > 0 {
			// clear 14 lines of output
			fmt.Print("\033[14A")
		}

		m := metrics.GetMetrics()

		// memory
		memPerc := (m.Memory.Total - m.Memory.Available)/m.Memory.Total * 100

		// cpu
		dT := m.CPU.TotalTime - mPrev.CPU.TotalTime
		dI := m.CPU.TotalIdle - mPrev.CPU.TotalIdle
		cpuPerc := (1 - float64(dI)/float64(dT)) * 100

		// disk
		diskUtil := float64(m.Disk.IOTime - mPrev.Disk.IOTime)/10.0
		IOPS := m.Disk.IOTime - mPrev.Disk.IOTime
		throughput := ((m.Disk.ReadSectors + m.Disk.WriteSectors) - (mPrev.Disk.ReadSectors + mPrev.Disk.WriteSectors)) * 512

		pm := ProcessedMetrics {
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

	return ProcessedMetrics{}
}

func main() {
	// go processMetrics()
	serveApi()
}
