package monitor

import (
	"sort"
	"sync/atomic"
	"time"
)

type MonitorData struct {
	CPU   *CPUStats     `json:"cpu"`
	Mem   *MemStats     `json:"mem"`
	Disks []DiskStat    `json:"disks"`
	Net   []NetStats    `json:"net"`
	DHCP  []LeaseRecord `json:"dhcp"`
}

var monData *MonitorData

func GetMonitorData() *MonitorData {
	// 将持续刷新数据的剩余时间调整为15秒
	atomic.StoreInt32(&mLoopLifeTime, 15)
	return monData
}

func StartMonitorLoop() {
	if atomic.CompareAndSwapInt32(&mLoopStarted, 0, 1) {
		go monitorLoop()
	}
}

func StopMonitorLoop() {
	if atomic.CompareAndSwapInt32(&mLoopStopped, 0, 1) {
		close(chLoopStop)
		<-chLoopStopConfirm
	}
}

var mLoopStarted int32 = 0
var mLoopStopped int32 = 0
var mLoopLifeTime int32 = 0
var chLoopStop chan bool = make(chan bool)
var chLoopStopConfirm chan bool = make(chan bool)

func monitorLoop() {
	for {
		select {
		case <-chLoopStop:
			close(chLoopStopConfirm)
			return
		case <-time.After(time.Second):
			if atomic.AddInt32(&mLoopLifeTime, -1) >= 0 {
				updateMonitorData()
			} else {
				monData = nil
				atomic.AddInt32(&mLoopLifeTime, 1)
			}
		}
	}
}

func updateMonitorData() {
	data := &MonitorData{CPU: getCPUStats()}
	data.Mem, _ = getMemStats()
	data.Disks, _ = getPhysicalPartitions()
	data.Net = getNetworkStats()
	data.DHCP = getDHCPLease()
	monData = data
}

//-----------------------------------------------------------

func flattenMap[V, V2 any](kv map[string]V, gen func(string, V) V2) []V2 {
	if len(kv) == 0 {
		return nil
	}

	keys := mapSortedKeys(kv)

	ret := make([]V2, 0, len(kv))
	for _, k := range keys {
		ret = append(ret, gen(k, kv[k]))
	}

	return ret
}

func mapSortedKeys[V any](kv map[string]V) []string {
	if len(kv) == 0 {
		return nil
	}

	keys := make([]string, 0, len(kv))
	for k := range kv {
		keys = append(keys, k)
	}
	sort.Strings(keys)

	return keys
}

func isSameSlice[V comparable](a1, a2 []V) bool {
	if len(a1) != len(a2) {
		return false
	}

	for idx := range a1 {
		if a1[idx] != a2[idx] {
			return false
		}
	}

	return true
}
