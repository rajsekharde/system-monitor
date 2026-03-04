package main

import (
	"fmt"
	"time"

	"github.com/shirou/gopsutil/cpu"
)

func GetCPUStats() {
	count, _ := cpu.Counts(true)
	percent, _ := cpu.Percent(time.Second, false)
	percent_all, _ := cpu.Percent(time.Second, true)

	fmt.Println("CPU stats:")
	fmt.Printf("Core count: %d\n", count)
	fmt.Printf("Combined Usage: %f\n", percent[0])
	fmt.Printf("Per Core Usage: %f\n", percent_all)
}

func main() {
	GetCPUStats()
}
