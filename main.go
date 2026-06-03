package main

import (
	"fmt"
	"time"

	"github.com/rajsekharde/system-monitor/metrics"
)

func main() {
	mPrev := metrics.GetMetrics()
	t := 10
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
		throuhtput := ((m.Disk.ReadSectors + m.Disk.WriteSectors) - (mPrev.Disk.ReadSectors + mPrev.Disk.WriteSectors)) * 512

		fmt.Printf("Memory:\n")
		fmt.Printf("   Total:\t%.2f %s\n", m.Memory.Total, m.Memory.Unit)
		fmt.Printf("   Available:\t%.2f %s\n", m.Memory.Available, m.Memory.Unit)
		fmt.Printf("   Usage:\t%.2f %%\n", memPerc)
		fmt.Printf("CPU:\n")
		fmt.Printf("   Total time:\t%d\n", m.CPU.TotalTime)
		fmt.Printf("   Idle time:\t%d\n", m.CPU.TotalIdle)
		fmt.Printf("   Usage:\t%.2f %%\n", cpuPerc)
		fmt.Printf("Disk:\n")
		fmt.Printf("   Utilization:\t%.2f %%\n", diskUtil)
		fmt.Printf("   IOPS:\t%d operations/sec\n", IOPS)
		fmt.Printf("   Throughput:\t%d bytes/sec\n", throuhtput)
		fmt.Printf("   Read Latency:\t ms\n")
		fmt.Printf("   Write Latency:\t ms\n")

		mPrev = m
		time.Sleep(1 * time.Second)
	}
}
