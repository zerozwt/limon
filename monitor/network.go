package monitor

import (
	"os"
	"path/filepath"
	"strconv"
	"strings"
	"time"
)

// ifaceStats 保存网卡的收发字节数
type ifaceStats struct {
	RxBytes uint64
	TxBytes uint64

	ts time.Time
}

var ifaceCache map[string]ifaceStats = map[string]ifaceStats{}

// NetStats 每个网卡的平均每秒收发数据
type NetStats struct {
	Name    string `json:"name"`
	RxBps   uint64 `json:"rx_bps"`
	TxBps   uint64 `json:"tx_bps"`
	RxBytes uint64 `json:"rx_bytes"`
	TxBytes uint64 `json:"tx_bytes"`
}

func getNetworkStats() []NetStats {
	ifaces, err := getPhysicalInterfaces()
	if err != nil {
		return nil
	}

	ret := make([]NetStats, 0, len(ifaces))
	newCache := map[string]ifaceStats{}

	for _, name := range ifaces {
		stat, err := getIFaceStats(name)
		if err != nil {
			continue
		}

		item := NetStats{
			Name:    name,
			RxBytes: stat.RxBytes,
			TxBytes: stat.TxBytes,
		}
		old, ok := ifaceCache[name]

		if ok && old.ts.Add(time.Second*10).After(stat.ts) && stat.RxBytes >= old.RxBytes && stat.TxBytes >= old.TxBytes {
			span := stat.ts.Sub(old.ts)
			seconds := float64(span) / float64(time.Second)
			item.RxBps = uint64(float64(stat.RxBytes-old.RxBytes) / seconds)
			item.TxBps = uint64(float64(stat.TxBytes-old.TxBytes) / seconds)
		}

		ret = append(ret, item)
		newCache[name] = stat
	}

	ifaceCache = newCache

	return ret
}

// isPhysicalInterface 判断是否为物理网口
func isPhysicalInterface(ifaceName string) bool {
	// 排除本地回环接口
	if ifaceName == "lo" {
		return false
	}

	// 核心判断逻辑：Linux 中物理网卡（PCI、USB 等总线设备）在 /sys/class/net/<iface>/device 下会有符号链接
	// 虚拟网卡（如 docker0, veth*, br-*, virbr*, tun* 等）通常没有 device 目录
	devicePath := filepath.Join("/sys/class/net", ifaceName, "device")
	if _, err := os.Stat(devicePath); os.IsNotExist(err) {
		return false
	}
	return true
}

// getPhysicalInterfaces 获取所有物理网口名称
func getPhysicalInterfaces() ([]string, error) {
	entries, err := os.ReadDir("/sys/class/net")
	if err != nil {
		return nil, err
	}

	var interfaces []string
	for _, entry := range entries {
		name := entry.Name()
		if isPhysicalInterface(name) {
			interfaces = append(interfaces, name)
		}
	}
	return interfaces, nil
}

// readUint64FromFile 从指定 sysfs 文件读取 uint64 数值
func readUint64FromFile(path string) (uint64, error) {
	data, err := os.ReadFile(path)
	if err != nil {
		return 0, err
	}
	valStr := strings.TrimSpace(string(data))
	return strconv.ParseUint(valStr, 10, 64)
}

// getIFaceStats 获取指定网口的当前累计收发字节数
func getIFaceStats(ifaceName string) (ifaceStats, error) {
	rxPath := filepath.Join("/sys/class/net", ifaceName, "statistics", "rx_bytes")
	txPath := filepath.Join("/sys/class/net", ifaceName, "statistics", "tx_bytes")

	rx, err := readUint64FromFile(rxPath)
	if err != nil {
		return ifaceStats{}, err
	}

	tx, err := readUint64FromFile(txPath)
	if err != nil {
		return ifaceStats{}, err
	}

	return ifaceStats{RxBytes: rx, TxBytes: tx, ts: time.Now()}, nil
}
