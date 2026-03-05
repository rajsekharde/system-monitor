package stats

import (
	"fmt"
	"time"

	"github.com/shirou/gopsutil/mem"
)

type MemReport struct {
	active    uint64
	available uint64
	free      uint64
}

var memStatsChan = make(chan MemReport)

func getMemStats() {
	for {
		memStatStruct, _ := mem.VirtualMemory()
		activeMem := memStatStruct.Active
		availableMem := memStatStruct.Available
		freeMem := memStatStruct.Free
		
		memStatsChan <- MemReport{
			active: activeMem,
			available: availableMem,
			free: freeMem,
		}

		time.Sleep(time.Second * 1)
	}
}

func DisplayMemStats() {

	go getMemStats()

	fmt.Println("Monitoring RAM...")
	for report := range memStatsChan {
		ac, u1 := ConvertBytes(int(report.active))
		av, u2 := ConvertBytes(int(report.available))
		fr, u3 := ConvertBytes(int(report.free))
		fmt.Printf("\rActive: %.2f %s  |  Available: %.2f %s  |  Free: %.2f %s", ac, u1, av, u2, fr, u3)
	}
}
