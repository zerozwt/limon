package monitor

import (
	"fmt"
	"os"
	"path/filepath"
	"strconv"
	"strings"
	"time"
)

type CPUStats struct {
	Model       string              `json:"model"`
	Temperature []map[string]string `json:"temperature"`
	Load        []map[string]string `json:"load"`
}

// cpuStat 用于存储 /proc/stat 中单个核心的时间片统计
type cpuStat struct {
	User    uint64
	Nice    uint64
	System  uint64
	Idle    uint64
	Iowait  uint64
	Irq     uint64
	Softirq uint64
	Steal   uint64

	ts time.Time
}

func (s cpuStat) getIdleTime() uint64 {
	return s.Idle + s.Iowait
}

func (s cpuStat) getBusyTime() uint64 {
	return s.User + s.Nice + s.System + s.Irq + s.Softirq + s.Steal
}

func (s cpuStat) getTotalTime() uint64 {
	return s.getIdleTime() + s.getBusyTime()
}

var cpuStatCache map[string]cpuStat = map[string]cpuStat{}

func getCPUStats() *CPUStats {
	ret := &CPUStats{}

	// 获取 CPU Model
	ret.Model, _ = getCPUModel()

	// 获取CPU温度
	temps, err := getCPUTemperatures()
	if err == nil {
		ret.Temperature = flattenMap(temps, func(name string, temp float64) map[string]string {
			return map[string]string{"name": name, "temperature": fmt.Sprintf("%.1f", temp)}
		})
	}

	// 获取CPU负载数据
	currStat, err := readCPUStats()
	if err == nil {
		if len(currStat) > 0 && isSameSlice(mapSortedKeys(currStat), mapSortedKeys(cpuStatCache)) {
			ret.Load = flattenMap(currStat, func(name string, stat cpuStat) map[string]string {
				old := cpuStatCache[name]
				if old.ts.Add(time.Second * 10).Before(stat.ts) {
					return map[string]string{"name": name, "load": "0"}
				}

				busyDelta := stat.getBusyTime() - old.getBusyTime()
				totalDelta := stat.getTotalTime() - old.getTotalTime()

				if totalDelta > 0 {
					return map[string]string{"name": name, "load": fmt.Sprintf("%.1f", float64(busyDelta)/float64(totalDelta)*100.0)}
				}

				return map[string]string{"name": name, "load": "0"}
			})
		}
		cpuStatCache = currStat
	}

	return ret
}

// getCPUModel 从 /proc/cpuinfo 读取 CPU 型号
func getCPUModel() (string, error) {
	data, err := os.ReadFile("/proc/cpuinfo")
	if err != nil {
		return "", err
	}

	lines := strings.Split(string(data), "\n")
	for _, line := range lines {
		// x86 架构通常使用 "model name"，部分 ARM 架构可能使用 "Model"
		if strings.HasPrefix(line, "model name") || strings.HasPrefix(line, "Model") {
			parts := strings.SplitN(line, ":", 2)
			if len(parts) == 2 {
				return strings.TrimSpace(parts[1]), nil
			}
		}
	}
	return "Unknown", nil
}

// getCPUTemperatures 获取 CPU 温度：优先读取 hwmon，失败或无数据时回退到 thermal_zone
func getCPUTemperatures() (map[string]float64, error) {
	temps := getHwmonCPUTemperatures()
	if len(temps) > 0 {
		return temps, nil
	}
	return getThermalZoneCPUTemperatures()
}

// getHwmonCPUTemperatures 从 /sys/class/hwmon/hwmon* 读取 CPU 温度
func getHwmonCPUTemperatures() map[string]float64 {
	temps := make(map[string]float64)

	hwmons, err := filepath.Glob("/sys/class/hwmon/hwmon*")
	if err != nil {
		return temps
	}

	for _, hwmon := range hwmons {
		nameBytes, err := os.ReadFile(filepath.Join(hwmon, "name"))
		if err != nil {
			continue
		}
		driverName := strings.TrimSpace(string(nameBytes))
		lowerName := strings.ToLower(driverName)

		// 严格筛选 CPU 相关驱动，避免把 nvme 硬盘或网卡温度混进来
		if !isCPUSensorName(lowerName) {
			continue
		}

		// 查找该 hwmon 下的所有 temp*_input 文件
		inputs, err := filepath.Glob(filepath.Join(hwmon, "temp*_input"))
		if err != nil {
			continue
		}

		for _, inputPath := range inputs {
			tempBytes, err := os.ReadFile(inputPath)
			if err != nil {
				continue
			}
			tempMilli, err := strconv.ParseFloat(strings.TrimSpace(string(tempBytes)), 64)
			if err != nil || tempMilli <= 0 {
				continue
			}

			// 尝试读取对应的 temp*_label 文件（如 "Package id 0", "Tctl", "Core 0"）
			base := filepath.Base(inputPath) // 例如 "temp1_input"
			prefix := strings.TrimSuffix(base, "_input")
			labelBytes, err := os.ReadFile(filepath.Join(hwmon, prefix+"_label"))

			var key string
			if err == nil && len(strings.TrimSpace(string(labelBytes))) > 0 {
				label := strings.TrimSpace(string(labelBytes))
				key = fmt.Sprintf("%s (%s)", label, driverName)
			} else {
				key = fmt.Sprintf("%s (%s)", driverName, prefix)
			}

			temps[key] = tempMilli / 1000.0
		}
	}

	return temps
}

// isCPUSensorName 判断传感器驱动名是否属于 CPU
func isCPUSensorName(lowerName string) bool {
	cpuDrivers := []string{
		"coretemp",    // Intel CPU
		"k10temp",     // AMD CPU (官方驱动)
		"zenpower",    // AMD Ryzen 第三方驱动
		"cpu_thermal", // ARM / 树莓派 / 常见 SoC
		"cpu-thermal", // 部分设备树命名
		"soc_thermal", // 部分 ARM SoC
		"acpitz",      // ACPI 通用热区
	}
	for _, d := range cpuDrivers {
		if lowerName == d || strings.Contains(lowerName, "cpu") {
			return true
		}
	}
	return false
}

// getThermalZoneCPUTemperatures 原有的 /sys/class/thermal/thermal_zone* 采集逻辑（作为兜底）
func getThermalZoneCPUTemperatures() (map[string]float64, error) {
	temps := make(map[string]float64)

	zones, err := filepath.Glob("/sys/class/thermal/thermal_zone*")
	if err != nil {
		return nil, err
	}

	for _, zone := range zones {
		typeBytes, err := os.ReadFile(filepath.Join(zone, "type"))
		if err != nil {
			continue
		}
		sensorType := strings.TrimSpace(string(typeBytes))
		lowerType := strings.ToLower(sensorType)

		if strings.Contains(lowerType, "cpu") ||
			strings.Contains(lowerType, "pkg") ||
			strings.Contains(lowerType, "core") ||
			strings.Contains(lowerType, "k10temp") ||
			strings.Contains(lowerType, "acpitz") {

			tempBytes, err := os.ReadFile(filepath.Join(zone, "temp"))
			if err != nil {
				continue
			}

			tempMilli, err := strconv.ParseFloat(strings.TrimSpace(string(tempBytes)), 64)
			if err == nil && tempMilli > 0 {
				key := fmt.Sprintf("%s (%s)", sensorType, filepath.Base(zone))
				temps[key] = tempMilli / 1000.0
			}
		}
	}

	return temps, nil
}

// readCPUStats 解析 /proc/stat 获取所有逻辑核心的原始时间片数据
func readCPUStats() (map[string]cpuStat, error) {
	data, err := os.ReadFile("/proc/stat")
	if err != nil {
		return nil, err
	}

	stats := make(map[string]cpuStat)
	lines := strings.Split(string(data), "\n")
	now := time.Now()

	for _, line := range lines {
		// 过滤出以 cpu0, cpu1... 开头的行，跳过总计行 "cpu "
		if strings.HasPrefix(line, "cpu") && !strings.HasPrefix(line, "cpu ") {
			fields := strings.Fields(line)
			if len(fields) < 8 {
				continue
			}

			coreName := fields[0]
			var vals [8]uint64
			for i := 0; i < 8; i++ {
				if i+1 < len(fields) {
					vals[i], _ = strconv.ParseUint(fields[i+1], 10, 64)
				}
			}

			stats[coreName] = cpuStat{
				User:    vals[0],
				Nice:    vals[1],
				System:  vals[2],
				Idle:    vals[3],
				Iowait:  vals[4],
				Irq:     vals[5],
				Softirq: vals[6],
				Steal:   vals[7],
				ts:      now,
			}
		}
	}
	return stats, nil
}
