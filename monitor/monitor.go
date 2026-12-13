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

var monData atomic.Pointer[MonitorData]

func GetMonitorData() *MonitorData {
	// 将持续刷新数据的剩余时间调整为15秒
	atomic.StoreInt32(&mLoopLifeTime, 15)
	ret := monData.Load()
	if ret == nil {
		chNotify := make(chan struct{})
		select {
		case chLoopQuickWake <- chNotify:
			select {
			case <-chNotify:
				ret = monData.Load()
				return ret
			case <-chLoopStopConfirm:
				// 真的会出现这个状况吗？ chNotify 给到了快速唤醒通道，但是回来之前采集线程就停了？无论如何还是保险吧
				return ret
			}
		case <-chLoopStopConfirm:
			// 虽然几乎不可能出现这个情况，但是 monitorLoop() 停了
			// 只是保证至少这个函数绝不能一直卡住
			return ret
		}
	}
	return ret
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
var chLoopStop chan struct{} = make(chan struct{})
var chLoopStopConfirm chan struct{} = make(chan struct{})
var chLoopQuickWake chan chan struct{} = make(chan chan struct{})

func monitorLoop() {
	defer close(chLoopStopConfirm) // 确保这个channel代表了采集线程的真正停止
	for {
		select {
		case <-chLoopStop:
			return
		case chNotify := <-chLoopQuickWake:
			if monData.Load() == nil {
				updateMonitorData()
				time.Sleep(time.Second / 4)
				updateMonitorData()
			}
			if monData.Load().CPU == nil || len(monData.Load().CPU.Load) == 0 {
				// 虽然此时的 monData.Load().CPU 已经不可能是nil，不过还是加一个断路器判断吧
				time.Sleep(time.Second / 4)
				updateMonitorData()
			}
			close(chNotify)
		case <-time.After(time.Second):
			if atomic.AddInt32(&mLoopLifeTime, -1) >= 0 {
				updateMonitorData()
			} else {
				monData.Store(nil)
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
	monData.Store(data)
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
