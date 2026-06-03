package metrics

import (
	"bufio"
	"os"
	"strconv"
	"strings"
)

func GetMetrics() (Metrics) {
	var m Metrics
	parseMemoryMetrics(&m)
	parseCpuMetrics(&m)
	parseDiskMetrics(&m)
	return m
}

func convertUnit(kb int) (n float64, u string) {
	p := 0
	n = float64(kb)
	for n > 1024 {
		n /= 1024
		p++
	}

	switch(p) {
	case 0:
		u = "KB"
	case 1:
		u = "MB"
	case 2:
		u = "GB"
	case 3:
		u = "TB"
	default:
		u = "U"
	}

	return n, u
}

func parseMemoryMetrics(m *Metrics) error {
	data, err := os.ReadFile("/proc/meminfo")
	if err != nil {
		return err
	}

	scanner := bufio.NewScanner(strings.NewReader(string(data)))

	foundTotal, foundAvl := false, false

	for scanner.Scan() {
		line := scanner.Text()
		fields := strings.Fields(line)

		if len(fields) >= 2 && fields[0] == "MemTotal:" {
			mTB, _ := strconv.Atoi(fields[1])
			mT, u := convertUnit(mTB)
			m.Memory.Total = mT
			m.Memory.Unit = u
			foundTotal = true
		}

		if len(fields) >= 2 && fields[0] == "MemAvailable:" {
			mAB, _ := strconv.Atoi(fields[1])
			mA, u := convertUnit(mAB)
			m.Memory.Available = mA
			m.Memory.Unit = u
			foundAvl = true
		}

		if foundTotal && foundAvl {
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

func parseDiskMetrics(m *Metrics) error {
	data, err := os.ReadFile("/proc/diskstats")
	if err != nil {
		return err
	}

	scanner := bufio.NewScanner(strings.NewReader(string(data)))

	foundNvme := false

	for scanner.Scan() {
		line := scanner.Text()
		fields := strings.Fields(line)

		if(len(fields) > 0 && fields[2] == "nvme0n1") {
			ioTime, _ := strconv.Atoi(fields[12]) // Total io time. 13 -> 12 due to zero-indexing
			reads, _ := strconv.Atoi(fields[3]) // total reads
			writes, _ := strconv.Atoi(fields[7]) // total writes
			sectorsRead, _ := strconv.Atoi(fields[5]) // total 512-byte sectors read
			sectorsWritten, _ := strconv.Atoi(fields[9]) // total sectors written
			readTime, _ := strconv.Atoi(fields[6]) // total time spent reading
			writeTime, _ := strconv.Atoi(fields[10]) // total time spent writing

			m.Disk.IOTime = ioTime
			m.Disk.ReadsCompleted = reads
			m.Disk.WritesCompleted = writes
			m.Disk.ReadTime = readTime
			m.Disk.WriteTime = writeTime
			m.Disk.ReadSectors = sectorsRead
			m.Disk.WriteSectors = sectorsWritten

			foundNvme = true
		}

		if foundNvme {
			break
		}
	}
	return nil
}