# github.com/shirou/gopsutil

## CPU monitoring

- Info() - Static header labels (Model, Brand, Speed)
- Percent() - Real-time combined & per core CPU usage
- Times() - CPU usage breakdown
- Counts() - Number of physical/logical cores

```bash
import "github.com/shirou/gopsutil/cpu"

info, err := cpu.Info()
info[0].ModelName - string - CPU model name
info[0].MHz - float64 - current CPU clock speed in MHz

count, err := cpu.Counts(false) # Physical core count
count, err := cpu.Counts(true) # Logical core count

percent, err := cpu.Percent(time.Millisecond*500, false) # Combined CPU usage, fetched every 500ms
percent, err := cpu.Percent(0, true) # Per core cpu usage, calculated since last function call


```