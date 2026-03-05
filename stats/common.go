package stats

import (
	"fmt"
	"time"
	"github.com/shirou/gopsutil/cpu"
)

func ConvertBytes(bytes int) (float64, string) {
	bytesF := float64(bytes)
	p := 0
	unit := ""
	for bytesF >= 1024 {
		bytesF /= 1024
		p += 1
	}

	switch p {
	case 0:
		unit = "B"
	case 1:
		unit = "KB"
	case 2:
		unit = "MB"
	case 3:
		unit = "GB"
	}

	return bytesF, unit
}

func DisplayStats() {
	go getCpuStats()
	go getMemStats()

	firstRun := true
	fmt.Print("\033[?25l")

	for {
		
		cpuCh := <-cpuStatsChan
		memCh := <-memStatsChan

		if !firstRun {
			fmt.Print("\033[6A")
		}

		ac, u1 := ConvertBytes(int(memCh.active))
		av, u2 := ConvertBytes(int(memCh.available))
		fr, u3 := ConvertBytes(int(memCh.free))

		info, _ := cpu.Info()

		// Use \033[K at the start of every line to clear the old content
		fmt.Printf("\033[K\nCPU Model: %s\n", info[0].ModelName)
		fmt.Printf("\033[KClock Speed: %.2f MHz\n\n", info[0].Mhz)

		fmt.Printf("\033[KCPU: Combined usage: %.2f %%  |  Cores active: %d\n", cpuCh.CombinedUsage, len(cpuCh.PerCoreUsage))

		fmt.Printf("\033[KMemory: Active: %.2f %s  |  Available: %.2f %s  |  Free: %.2f %s\n", ac, u1, av, u2, fr, u3)

		firstRun = false

		// fmt.Print("\033[6F")
	}
	// fmt.Print("\033[6B")
}

func DisplayTest() {
	for i := 1; i <= 30; i++ {
		fmt.Printf("Interation:\t\t%d\n", i)
		fmt.Printf("Memory consumed:\t%d B\n", i*4)
		fmt.Printf("Remaining:\t\t%d\n", 30-i)
		fmt.Println("Enter Ctrl+C to exit")

		time.Sleep(time.Second * 1)

		// \033[4F moves the cursor up by 4 lines
		fmt.Print("\033[4F")
	}
	// Move cursor down past the stats so the prompt doesn't overwrite them
	fmt.Print("\033[4B")
}
