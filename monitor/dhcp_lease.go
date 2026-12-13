package monitor

import (
	"bufio"
	"fmt"
	"net"
	"os"
	"os/exec"
	"path/filepath"
	"regexp"
	"strconv"
	"strings"
	"sync/atomic"
	"time"
)

// LeaseRecord 表示单条 DHCP 租约记录
type LeaseRecord struct {
	Protocol   string `json:"protocol"`    // "IPv4" 或 "IPv6"
	ExpireTime string `json:"expire_time"` // 过期时间 ("Infinite" 或格式化时间)
	MAC        string `json:"mac"`         // MAC 地址 (IPv6 若未查到则显示 "Unknown")
	IP         string `json:"ip"`          // IP 地址
	Hostname   string `json:"hostname"`    // 主机名
	ClientID   string `json:"client_id"`   // IPv4 Client-ID 或 IPv6 DUID/IAID
}

var dnsmasqConfValue atomic.Value

func SetDnsmasqConfFile(file string) {
	if len(file) > 0 {
		if absFile, err := filepath.Abs(file); err == nil {
			dnsmasqConfValue.Store(absFile)
		}
	}
}

func getDnsmasqConfValue() (string, bool) {
	ret, ok := dnsmasqConfValue.Load().(string)
	return ret, ok
}

func getDHCPLease() []LeaseRecord {
	// 1. 动态解析配置文件，获取租约文件路径
	// 这里忽略getDnsmasqConfValue返回的bool也没问题
	// 就算是false，传入findLeaseFile也会立即返回空串，进入下面的兜底逻辑
	dnsmasqConf, _ := getDnsmasqConfValue()
	leaseFile := findLeaseFile(dnsmasqConf)
	if leaseFile == "" {
		// dnsmasq 默认租约文件路径回退
		defaultPaths := []string{
			"/var/lib/misc/dnsmasq.leases",
			"/var/lib/dnsmasq/dnsmasq.leases",
			"/tmp/dnsmasq.leases",
		}
		for _, p := range defaultPaths {
			if _, err := os.Stat(p); err == nil {
				leaseFile = p
				break
			}
		}
	}

	if leaseFile == "" {
		return nil
	}

	// 2. 获取系统当前的 IPv6 邻居缓存 (IP -> MAC) 用于反查
	ipv6NeighMap := getIPv6Neighbors()

	// 3. 解析租约文件
	leases, err := parseLeaseFile(leaseFile, ipv6NeighMap)
	if err != nil {
		return nil
	}

	return leases
}

// findLeaseFile 递归解析 dnsmasq 配置文件以寻找 dhcp-leasefile
func findLeaseFile(confPath string) string {
	visited := make(map[string]bool)
	var leaseFile string

	var parse func(path string)
	parse = func(path string) {
		absPath, err := filepath.Abs(path)
		if err != nil || visited[absPath] {
			return
		}
		visited[absPath] = true

		data, err := os.ReadFile(absPath)
		if err != nil {
			return
		}

		lines := strings.Split(string(data), "\n")

		for _, line := range lines {
			// 忽略注释和空行
			line = strings.TrimSpace(line)
			if line == "" || strings.HasPrefix(line, "#") {
				continue
			}

			// 匹配 dhcp-leasefile=/path/to/file
			if strings.HasPrefix(line, "dhcp-leasefile=") {
				leaseFile = strings.TrimSpace(strings.TrimPrefix(line, "dhcp-leasefile="))
			}

			// 匹配 conf-file=/path/to/other.conf
			if strings.HasPrefix(line, "conf-file=") {
				subConf := strings.TrimSpace(strings.TrimPrefix(line, "conf-file="))
				parse(subConf)
			}

			// 匹配 conf-dir=/etc/dnsmasq.d 或 conf-dir=/etc/dnsmasq.d,.conf
			if strings.HasPrefix(line, "conf-dir=") {
				dirSpec := strings.TrimSpace(strings.TrimPrefix(line, "conf-dir="))
				parts := strings.Split(dirSpec, ",")
				dirPath := parts[0]

				entries, err := os.ReadDir(dirPath)
				if err != nil {
					continue
				}
				for _, entry := range entries {
					if entry.IsDir() {
						continue
					}
					name := entry.Name()
					// 忽略隐藏文件和备份文件
					if strings.HasPrefix(name, ".") || strings.HasSuffix(name, "~") || strings.HasSuffix(name, ".bak") {
						continue
					}
					// 如果指定了后缀过滤（例如 .conf）
					// 后缀也有可能是 *.conf 或者其他通配符，也要考虑
					if len(parts) > 1 && parts[1] != "" {
						ok, err := filepath.Match(parts[1], name)
						if err != nil {
							// 这种一般来说就是配置本身写的有问题了
							continue
						}
						if !ok && !strings.HasSuffix(name, parts[1]) {
							continue
						}
					}
					parse(filepath.Join(dirPath, name))
				}
			}
		}
	}

	parse(confPath)
	return leaseFile
}

// getIPv6Neighbors 调用 `ip -6 neigh show` 获取系统 NDP 缓存中的 IPv6 -> MAC 映射
func getIPv6Neighbors() map[string]string {
	neighMap := make(map[string]string)
	cmd := exec.Command("ip", "-6", "neigh", "show")
	out, err := cmd.Output()
	if err != nil {
		return neighMap
	}

	// 匹配格式示例: fe80::1234:56ff:fe78:9abc dev eth0 lladdr 10:34:56:78:9a:bc REACHABLE
	re := regexp.MustCompile(`^([0-9a-fA-F:]+)\s+.*lladdr\s+([0-9a-fA-F:]{17})`)
	scanner := bufio.NewScanner(strings.NewReader(string(out)))
	for scanner.Scan() {
		matches := re.FindStringSubmatch(scanner.Text())
		if len(matches) == 3 {
			ip := net.ParseIP(matches[1])
			if ip != nil {
				neighMap[ip.String()] = strings.ToLower(matches[2])
			}
		}
	}
	return neighMap
}

// extractMACFromDUID 尝试从 DHCPv6 DUID (LLT 或 LL 类型) 中提取 MAC 地址作为备用手段
func extractMACFromDUID(duid string) string {
	clean := strings.ReplaceAll(duid, ":", "")
	// DUID-LLT (0001) + Hardware Type Ethernet (0001) + 4字节时间戳 = 8字节(16 hex字符) + 6字节MAC(12 hex字符) = 28字符
	if strings.HasPrefix(clean, "00010001") && len(clean) >= 28 {
		macHex := clean[len(clean)-12:]
		return formatMAC(macHex)
	}
	// DUID-LL (0003) + Hardware Type Ethernet (0001) = 4字节(8 hex字符) + 6字节MAC(12 hex字符) = 20字符
	if strings.HasPrefix(clean, "00030001") && len(clean) >= 20 {
		macHex := clean[len(clean)-12:]
		return formatMAC(macHex)
	}
	return ""
}

func formatMAC(hexStr string) string {
	if len(hexStr) != 12 {
		return ""
	}
	var parts []string
	for i := 0; i < 12; i += 2 {
		parts = append(parts, strings.ToLower(hexStr[i:i+2]))
	}
	return strings.Join(parts, ":")
}

// parseLeaseFile 解析 dnsmasq.leases 内容
func parseLeaseFile(path string, ipv6Neigh map[string]string) ([]LeaseRecord, error) {
	data, err := os.ReadFile(path)
	if err != nil {
		return nil, err
	}

	lines := strings.Split(string(data), "\n")

	var records []LeaseRecord

	for _, line := range lines {
		line = strings.TrimSpace(line)
		if line == "" {
			continue
		}

		fields := strings.Fields(line)
		if len(fields) < 5 {
			continue
		}

		// dnsmasq.leases 字段格式:
		// IPv4: <timestamp> <mac> <ip> <hostname> <client-id>
		// IPv6: <timestamp> <iaid> <ipv6> <hostname> <duid>
		tsStr, col2, ipStr, hostname, col5 := fields[0], fields[1], fields[2], fields[3], fields[4]

		parsedIP := net.ParseIP(ipStr)
		if parsedIP == nil {
			continue
		}

		// 转换过期时间
		expireStr := "Infinite"
		if ts, err := strconv.ParseInt(tsStr, 10, 64); err == nil && ts > 0 {
			expireStr = time.Unix(ts, 0).Format("2006-01-02 15:04:05")
		}

		if parsedIP.To4() != nil {
			// 处理 IPv4
			records = append(records, LeaseRecord{
				Protocol:   "IPv4",
				ExpireTime: expireStr,
				MAC:        strings.ToLower(col2),
				IP:         parsedIP.String(),
				Hostname:   hostname,
				ClientID:   col5,
			})
		} else {
			// 处理 IPv6
			mac := "Unknown"
			// 优先 1: 从系统 NDP 邻居表反查（最准确，适用于所有 DUID 类型及隐私扩展）
			if foundMAC, ok := ipv6Neigh[parsedIP.String()]; ok {
				mac = foundMAC
			} else if duidMAC := extractMACFromDUID(col5); duidMAC != "" {
				// 优先 2: 若邻居表已老化，尝试从 DUID-LLT / DUID-LL 中解析硬件地址
				mac = duidMAC
			}

			records = append(records, LeaseRecord{
				Protocol:   "IPv6",
				ExpireTime: expireStr,
				MAC:        mac,
				IP:         parsedIP.String(),
				Hostname:   hostname,
				ClientID:   fmt.Sprintf("IAID:%s DUID:%s", col2, col5),
			})
		}
	}

	return records, nil
}
