package stats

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