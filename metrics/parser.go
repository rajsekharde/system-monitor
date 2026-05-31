package metrics

import (
	"bufio"
	"os"
	"strings"
)

type Metrics struct {
	TotalMemory string
	FreeMemory string
}

func (met *Metrics) GetMetrics() {
	parseMemory(met)
}

func parseMemory(met *Metrics) {
	data, err := os.ReadFile("/proc/meminfo")
	if err != nil {
		panic(err)
	}

	scanner := bufio.NewScanner(strings.NewReader(string(data)))

	for scanner.Scan() {
		line := scanner.Text()

		if strings.HasPrefix(line, "MemTotal:") {
			fields := strings.Fields(line)
			if len(fields) >= 2 {
				met.TotalMemory = fields[1]
			}
		}

		if strings.HasPrefix(line, "MemFree:") {
			fields := strings.Fields(line)
			if len(fields) >= 2 {
				met.FreeMemory = fields[1]
			}
		}
	}
}