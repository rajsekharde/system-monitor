package main

import (
	"fmt"

	"github.com/rajsekharde/system-monitor/metrics"
)

// "github.com/rajsekharde/system-monitor/stats"

func main() {
	met := metrics.Metrics{}
	metrics.ParseMemory(&met)
	fmt.Printf("Total memory = %s\nFree memory = %s\n", met.TotalMemory, met.FreeMemory)
}
