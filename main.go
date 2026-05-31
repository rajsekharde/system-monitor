package main

import (
	"fmt"

	"github.com/rajsekharde/system-monitor/metrics"
)

func main() {
	met := metrics.GetMetrics()

	fmt.Printf("Memory:\n   Total:\t%s\n   Free:\t%s\n", met.TotalMemory, met.FreeMemory)

	fmt.Printf("\nCPU:\n   Total time:\t%d\n   Idle time:\t%d\n", met.TotalCpuTime, met.TotalIdleCpuTime)
}
