package runtimesnippet

import (
	"runtime"
	"testing"
	"time"
)

func TestGC(t *testing.T) {
	const (
		chunkSize      = 4 << 20 // 4MB (1<<10<<10<<4)
		maxTotalAlloc  = 512 << 20
		triggerPercent = 95 // 达到 NextGC 的 95% 后主动触发 GC
	)

	var (
		blocks     = make([][]byte, 0, 128)
		ms         runtime.MemStats
		initialMS  runtime.MemStats
		totalAlloc uint64
	)

	runtime.ReadMemStats(&initialMS)
	startNumGC := initialMS.NumGC
	t.Logf("start: HeapAlloc=%dMB HeapSys=%dMB NextGC=%dMB NumGC=%d",
		initialMS.HeapAlloc>>20, initialMS.HeapSys>>20, initialMS.NextGC>>20, initialMS.NumGC)

	ticker := time.NewTicker(200 * time.Millisecond)
	defer ticker.Stop()

	thresholdReached := false
	for !thresholdReached && totalAlloc < maxTotalAlloc {
		<-ticker.C

		// 按页写入，确保内存被真实提交。
		buf := make([]byte, chunkSize)
		for i := 0; i < len(buf); i += 4096 {
			buf[i] = byte(i)
		}
		blocks = append(blocks, buf)
		totalAlloc += chunkSize

		runtime.ReadMemStats(&ms)
		t.Logf("alloc=%dMB chunks=%d HeapAlloc=%dMB HeapInuse=%dMB NextGC=%dMB NumGC=%d PauseTotal=%dms",
			totalAlloc>>20, len(blocks), ms.HeapAlloc>>20, ms.HeapInuse>>20, ms.NextGC>>20, ms.NumGC, ms.PauseTotalNs/1e6)

		if ms.NextGC > 0 && ms.HeapAlloc*100 >= ms.NextGC*triggerPercent {
			thresholdReached = true
		}
	}

	runtime.ReadMemStats(&ms)
	preNumGC := ms.NumGC
	prePauseTotal := ms.PauseTotalNs

	start := time.Now()
	runtime.GC()
	gcElapsed := time.Since(start)

	runtime.ReadMemStats(&ms)
	pauseDelta := ms.PauseTotalNs - prePauseTotal

	t.Logf("forced GC: wall=%s pause=%s NumGC(before=%d after=%d)",
		gcElapsed, time.Duration(pauseDelta), preNumGC, ms.NumGC)
	t.Logf("after: HeapAlloc=%dMB HeapSys=%dMB NextGC=%dMB NumGC=%d",
		ms.HeapAlloc>>20, ms.HeapSys>>20, ms.NextGC>>20, ms.NumGC)
	runtime.KeepAlive(blocks)

	if ms.NumGC <= startNumGC {
		t.Fatalf("expect NumGC increased, before=%d after=%d", startNumGC, ms.NumGC)
	}
}
