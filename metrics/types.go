package metrics

type MemStats struct {
	Total float64
	Available float64
	Unit string
}

type CPUStats struct {
	TotalTime int
	TotalIdle int
}

type DiskStats struct {
	Utilization float64
	IOPS int
	Throughput int
	ReadsCompleted int
	ReadTime int
	WritesCompleted int
	WriteTime int
}

type Metrics struct {
	Memory MemStats
	CPU CPUStats
}
