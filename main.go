package main

import (
	"fmt"
	"time"

	"github.com/rajsekharde/system-monitor/metrics"
)

func main() {
	t := 10
	for i := range t {
		if i > 0 {
			// clear 7 lines of output
			fmt.Print("\033[7A")
		}

		met := metrics.GetMetrics()

		fmt.Printf("Memory:\n   Total:\t%s\n   Free:\t%s\n", met.Memory.Total, met.Memory.Free)
		fmt.Printf("\nCPU:\n   Total time:\t%d\n   Idle time:\t%d\n", met.CPU.TotalTime, met.CPU.TotalIdle)

		time.Sleep(1 * time.Second)
	}
}
