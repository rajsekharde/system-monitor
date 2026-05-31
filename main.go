package main

import (
	"fmt"

	"github.com/rajsekharde/system-monitor/metrics"
)

func main() {
	met := metrics.Metrics{}
	met.GetMetrics()
	fmt.Printf("Total memory = %s\nFree memory = %s\n", met.TotalMemory, met.FreeMemory)
}
