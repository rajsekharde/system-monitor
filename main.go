package main

import (
	"fmt"
	"time"

	"github.com/shirou/gopsutil/cpu"
)

type CPUReport struct {
	CombinedUsage float64
	PerCoreUsage  []float64
}

var statsChan = make(chan CPUReport)

func getStats() {
	for {
		combined, _ := cpu.Percent(time.Millisecond*500, false)
		perCore, _ := cpu.Percent(0, true)

		statsChan <- CPUReport{
			CombinedUsage: combined[0],
			PerCoreUsage:  perCore,
		}

		time.Sleep(time.Second * 1)
	}
}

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
	// GetCPUStats()

	go getStats()

	fmt.Println("Monitoring CPU...")
	for report := range statsChan {
		fmt.Printf("\rCombined Usage: %.2f%% | Cores Active: %d   ",
			report.CombinedUsage, len(report.PerCoreUsage))
	}
}
