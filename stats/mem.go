package stats

import (
	"fmt"

	"github.com/shirou/gopsutil/mem"
)

func DisplayMemStats() {
	memStatStruct, _ := mem.VirtualMemory()
	activeMem, uAc := ConvertBytes(int(memStatStruct.Active))
	availableMem, uAv := ConvertBytes(int(memStatStruct.Available))
	freeMem, uFr := ConvertBytes(int(memStatStruct.Free))
	
	fmt.Printf("Memory Stats:\n")
	fmt.Printf("Active: %.2f %s\n", activeMem, uAc)
	fmt.Printf("Available: %.2f %s\n", availableMem, uAv)
	fmt.Printf("Free: %.2f %s\n", freeMem, uFr)
}