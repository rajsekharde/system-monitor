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
			// clear 8 lines of output
			fmt.Print("\033[8A")
		}

		m := metrics.GetMetrics()

		dT := m.CPU.TotalTime - mPrev.CPU.TotalTime
		dI := m.CPU.TotalIdle - mPrev.CPU.TotalIdle
		cpuPerc := (1 - float64(dI)/float64(dT)) * 100

		fmt.Printf("Memory:\n   Total:\t%s\n   Free:\t%s\n", m.Memory.Total, m.Memory.Free)
		fmt.Printf("\nCPU:\n   Total time:\t%d\n   Idle time:\t%d\n", m.CPU.TotalTime, m.CPU.TotalIdle)
		fmt.Printf("   Usage:\t%.2f %%\n", cpuPerc)

		mPrev = m
		time.Sleep(1 * time.Second)
	}
}
