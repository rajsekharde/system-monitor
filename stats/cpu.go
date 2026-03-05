package stats

import (
	"fmt"
	"time"

	"github.com/shirou/gopsutil/cpu"
)

type CPUReport struct {
	CombinedUsage float64
	PerCoreUsage  []float64
}

var cpuStatsChan = make(chan CPUReport)

func getCpuStats() {
	for {
		combined, _ := cpu.Percent(time.Millisecond*500, false)
		perCore, _ := cpu.Percent(0, true)

		cpuStatsChan <- CPUReport{
			CombinedUsage: combined[0],
			PerCoreUsage:  perCore,
		}

		time.Sleep(time.Second * 1)
	}
}

func DisplayCPUStats() {
	info, _ := cpu.Info()
	fmt.Printf("CPU Model: %s\n", info[0].ModelName)
	fmt.Printf("Clock Speed: %.2f MHz\n\n", info[0].Mhz)

	go getCpuStats()

	fmt.Println("Monitoring CPU...")
	for report := range cpuStatsChan {
		fmt.Printf("\rCombined Usage: %.2f%% | Cores Active: %d   ",
			report.CombinedUsage, len(report.PerCoreUsage))
	}
}
