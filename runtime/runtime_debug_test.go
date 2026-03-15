package runtimesnippet

import (
	"runtime"
	"runtime/debug"
	"testing"
)

func TestRuntimeDebug(t *testing.T) {
	// 查看GC触发的百分比
	t.Logf("debug.SetGCPercent(-1): %v", debug.SetGCPercent(-1))

	// 查看内存限制
	t.Logf("debug.SetMemoryLimit(-1): %v", debug.SetMemoryLimit(-1))

	// 查看上次GC结束后的HeapAlloc
	runtime.GC()
	ms := runtime.MemStats{}
	runtime.ReadMemStats(&ms)
	t.Logf(
		"HeapAlloc: %dB (%.2fKB, %.4fMB)",
		ms.HeapAlloc,
		float64(ms.HeapAlloc)/1024.0,
		float64(ms.HeapAlloc)/1024.0/1024.0,
	)
}
