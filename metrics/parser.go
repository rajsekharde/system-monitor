package metrics

import (
	"bufio"
	"os"
	"strconv"
	"strings"
)

type MemStats struct {
	Total string
	Free string
}

type CPUStats struct {
	TotalTime int
	TotalIdle int
}

type Metrics struct {
	Memory MemStats
	CPU CPUStats
}

func GetMetrics() (Metrics) {
	var m Metrics
	parseMemoryMetrics(&m)
	parseCpuMetrics(&m)
	return m
}

func parseMemoryMetrics(m *Metrics) error {
	data, err := os.ReadFile("/proc/meminfo")
	if err != nil {
		return err
	}

	scanner := bufio.NewScanner(strings.NewReader(string(data)))

	foundTotal, foundFree := false, false

	for scanner.Scan() {
		line := scanner.Text()
		fields := strings.Fields(line)

		if len(fields) >= 2 && fields[0] == "MemTotal:" {
			m.Memory.Total = fields[1] + " " + fields[2]
			foundTotal = true
		}

		if len(fields) >= 2 && fields[0] == "MemFree:" {
			m.Memory.Free = fields[1] + " " + fields[2]
			foundFree = true
		}

		if foundTotal && foundFree {
			break
		}
	}

	return nil
}

func parseCpuMetrics(m *Metrics) error {
	data, err := os.ReadFile("/proc/stat")
	if err != nil {
		return err
	}

	scanner := bufio.NewScanner(strings.NewReader(string(data)))

	foundAggregate := false

	for scanner.Scan() {
		line := scanner.Text()
		fields := strings.Fields(line)

		if len(fields) > 0 && fields[0] == "cpu" {
			user, _ := strconv.Atoi(fields[1])
			nice, _ := strconv.Atoi(fields[2])
			system, _ := strconv.Atoi(fields[3])
			idle, _ := strconv.Atoi(fields[4])
			iowait, _ := strconv.Atoi(fields[5])
			irq, _ := strconv.Atoi(fields[6])
			softirq, _ := strconv.Atoi(fields[7])

			totalWork := user + nice + system + irq + softirq
			totalIdle := idle + iowait
			totalTime := totalWork + totalIdle

			m.CPU.TotalTime = totalTime
			m.CPU.TotalIdle = totalIdle

			foundAggregate = true
		}
		if foundAggregate {
			break
		}
	}

	return nil
}