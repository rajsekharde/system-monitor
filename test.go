package main

import (
	"fmt"
	"time"
)

func testMain() {
	// 1. Clear the screen initially (optional)
	// fmt.Print("\033[H\033[2J")

	for i := 1; i <= 10; i++ {
		// 2. Print your multi-line data
		fmt.Printf("Tick Count:  %d\n", i)
		fmt.Printf("Memory Usage: %d MB\n", i*12)
		fmt.Printf("Status:      %s\n", getStatus(i))

		// 3. Wait for a second
		time.Sleep(time.Second)

		// 4. The Magic: Move cursor UP 3 lines to overwrite them
		// \033[F moves the cursor to the beginning of the previous line
		fmt.Print("\033[F\033[F\033[F")
	}

	// Move cursor back down so the terminal prompt doesn't overwrite your last frame
	fmt.Print("\n\n\nDone!\n")
}

func getStatus(i int) string {
	if i%2 == 0 { return "PROCESSING" }
	return "IDLE      " // Spaces ensure we overwrite old longer strings
}