package monitor

import (
	"os"
	"strconv"
	"strings"
	"syscall"
)

// DiskStat 存储单个分区的磁盘信息
type DiskStat struct {
	Device     string `json:"device"`
	MountPoint string `json:"mount_point"`
	FSType     string `json:"fs_type"`
	Total      uint64 `json:"total_bytes"`
	Used       uint64 `json:"used_bytes"`
	Free       uint64 `json:"free_bytes"`
}

// getPhysicalPartitions 解析 /proc/mounts 并筛选物理块设备
func getPhysicalPartitions() ([]DiskStat, error) {
	data, err := os.ReadFile("/proc/mounts")
	if err != nil {
		return nil, err
	}

	lines := strings.Split(string(data), "\n")

	var results []DiskStat
	seenDevices := make(map[string]bool) // 用于过滤同一个设备的重复挂载（如 bind mount）

	for _, line := range lines {
		fields := strings.Fields(line)
		if len(fields) < 3 {
			continue
		}

		device := fields[0]
		mountPoint := unescapeOctal(fields[1])
		fsType := fields[2]

		// 1. 过滤非块设备（虚拟文件系统如 proc, sysfs, tmpfs, overlay 等通常不以 /dev/ 开头）
		if !strings.HasPrefix(device, "/dev/") {
			continue
		}

		// 2. 排除 loop 回环设备（如 Ubuntu 的 snap 挂载）
		if strings.HasPrefix(device, "/dev/loop") {
			continue
		}

		// 3. 过滤重复挂载的同一物理分区，保留首次出现的挂载点
		if seenDevices[device] {
			continue
		}

		// 4. 获取挂载点的文件系统统计信息
		var stat syscall.Statfs_t
		if err := syscall.Statfs(mountPoint, &stat); err != nil {
			continue
		}

		// 过滤容量为 0 的特殊设备
		if stat.Blocks == 0 {
			continue
		}

		seenDevices[device] = true

		// 计算空间大小（字节）
		blockSize := uint64(stat.Bsize)
		total := stat.Blocks * blockSize
		free := stat.Bavail * blockSize // Bavail 为非 root 用户实际可用空间，对齐 df 命令逻辑
		used := (stat.Blocks - stat.Bfree) * blockSize

		results = append(results, DiskStat{
			Device:     device,
			MountPoint: mountPoint,
			FSType:     fsType,
			Total:      total,
			Used:       used,
			Free:       free,
		})
	}

	return results, nil
}

// unescapeOctal 处理 /proc/mounts 中挂载路径里的八进制转义字符（如空格 \040）
func unescapeOctal(path string) string {
	if upath, err := strconv.Unquote(`"` + strings.ReplaceAll(path, `"`, `\"`) + `"`); err == nil {
		return upath
	}
	return strings.ReplaceAll(path, `\040`, " ")
}
