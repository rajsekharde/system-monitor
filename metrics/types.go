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

type Metrics struct {
	Memory MemStats
	CPU CPUStats
}