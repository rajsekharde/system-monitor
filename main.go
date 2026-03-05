package main

import (
	"fmt"

	"github.com/rajsekharde/system-monitor/stats"
)

func main() {
	stats.DisplayMemStats()
	fmt.Println()
	stats.DisplayCPUStats()
}
