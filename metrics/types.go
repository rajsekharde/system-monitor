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
	IOTime int
	ReadsCompleted int
	ReadTime int
	ReadSectors int
	WritesCompleted int
	WriteTime int
	WriteSectors int
}

type Metrics struct {
	Memory MemStats
	CPU CPUStats
	Disk DiskStats
}
