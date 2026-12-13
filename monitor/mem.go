package monitor

import (
	"os"
	"strconv"
	"strings"
)

// MemStats 存储解析后的内存数据 (单位: KB)
type MemStats struct {
	Total        uint64 `json:"total"`
	Free         uint64 `json:"free"`
	Available    uint64 `json:"available"`
	Buffers      uint64 `json:"buffers"`
	Cached       uint64 `json:"cached"`
	SReclaimable uint64 `json:"sreclaimable"`
	Used         uint64 `json:"used"`
}

// getMemStats 读取并解析 /proc/meminfo
func getMemStats() (*MemStats, error) {
	data, err := os.ReadFile("/proc/meminfo")
	if err != nil {
		return nil, err
	}

	lines := strings.Split(string(data), "\n")

	stats := &MemStats{}

	for _, line := range lines {
		fields := strings.Fields(line)
		// 格式通常为: "MemTotal:       16384000 kB"
		if len(fields) < 2 {
			continue
		}

		key := strings.TrimSuffix(fields[0], ":")
		val, err := strconv.ParseUint(fields[1], 10, 64)
		if err != nil {
			continue
		}

		switch key {
		case "MemTotal":
			stats.Total = val
		case "MemFree":
			stats.Free = val
		case "MemAvailable":
			stats.Available = val
		case "Buffers":
			stats.Buffers = val
		case "Cached":
			stats.Cached = val
		case "SReclaimable":
			stats.SReclaimable = val
		}
	}

	fileCacheKB := stats.Buffers + stats.Cached + stats.SReclaimable
	if stats.Available > 0 {
		stats.Used = stats.Total - stats.Available
	} else {
		stats.Used = stats.Total - stats.Free - fileCacheKB
	}

	return stats, nil
}
