package stats

import (
	"fmt"
	"time"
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

func DisplayTest() {
	for i := 1; i <= 30; i++ {
		fmt.Printf("Interation:\t\t%d\n", i)
		fmt.Printf("Memory consumed:\t%d B\n", i*4)
		fmt.Printf("Remaining:\t\t%d\n", 30-i)

		time.Sleep(time.Second * 1)

		// \033[F moves the cursor to the beginning of the previous line
		fmt.Print("\033[3F")
	}
	// Move cursor down past the stats so the prompt doesn't overwrite them
	fmt.Print("\033[3B")
}