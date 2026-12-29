package ctxsnippet

import (
	"context"
	"errors"
	"sync"
	"testing"
	"time"
)

/*
ctx.Done() 返回一个只读 channel（<-chan struct{}）：
- 在 context 未结束前，这个 channel 一直处于阻塞状态（读不到数据）。
- 当 context 被取消（cancel）或超时（timeout/deadline）时，这个 channel 会被 close。
- 在 Go 中，读取一个已关闭的 channel 会立刻返回零值而不再阻塞，因此常配合 select 监听退出信号。
*/

// TestCtxDone_WithCancel 演示主动调用 cancel() 触发 ctx.Done()，此时 ctx.Err() == context.Canceled。
func TestCtxDone_WithCancel(t *testing.T) {
	ctx, cancel := context.WithCancel(context.Background())

	go func() {
		time.Sleep(50 * time.Millisecond)
		t.Log("准备调用 cancel()")
		cancel() // 关闭 ctx.Done() channel
	}()

	t.Log("主协程等待 ctx.Done()...")
	<-ctx.Done() // 阻塞直到 cancel() 被调用

	t.Logf("收到结束信号，ctx.Err() = %v", ctx.Err())
	if !errors.Is(ctx.Err(), context.Canceled) {
		t.Fatalf("expected context.Canceled, got %v", ctx.Err())
	}
}

// TestCtxDone_WithTimeout 演示超时自动触发 ctx.Done()，此时 ctx.Err() == context.DeadlineExceeded。
func TestCtxDone_WithTimeout(t *testing.T) {
	ctx, cancel := context.WithTimeout(context.Background(), 60*time.Millisecond)
	defer cancel() // 即使会超时，也应 defer cancel() 释放底层 timer 资源

	workDone := make(chan string, 1)
	go func() {
		time.Sleep(200 * time.Millisecond) // 模拟耗时操作（比超时时间长）
		workDone <- "result"
	}()

	select {
	case res := <-workDone:
		t.Fatalf("预期超时，但收到了结果: %s", res)
	case <-ctx.Done():
		t.Logf("任务超时退出，ctx.Err() = %v", ctx.Err())
		if !errors.Is(ctx.Err(), context.DeadlineExceeded) {
			t.Fatalf("expected context.DeadlineExceeded, got %v", ctx.Err())
		}
	}
}

// TestCtxDone_GracefulWorker 演示最常见的实战用法：
// 后台轮询/消费协程在 for + select 中监听 <-ctx.Done()，实现优雅退出，避免 goroutine 泄漏。
func TestCtxDone_GracefulWorker(t *testing.T) {
	ctx, cancel := context.WithCancel(context.Background())

	var wg sync.WaitGroup
	wg.Add(1)
	go func() {
		defer wg.Done()
		ticker := time.NewTicker(30 * time.Millisecond)
		defer ticker.Stop()

		for {
			select {
			case <-ctx.Done():
				t.Logf("worker 收到退出信号(%v)，清理资源并退出", ctx.Err())
				return
			case tick := <-ticker.C:
				t.Logf("worker 执行定时任务: %v", tick.Format("15:04:05.000"))
			}
		}
	}()

	time.Sleep(100 * time.Millisecond)
	cancel()  // 通知 worker 退出
	wg.Wait() // 等待 worker 彻底退出
	t.Log("主协程确认 worker 已优雅退出")
}

// TestCtxDone_ParentCancelChildren 演示级联取消：
// 父 context 取消后，所有基于它派生出来的子 context 的 Done() 都会同时关闭（广播机制）。
func TestCtxDone_ParentCancelChildren(t *testing.T) {
	parentCtx, cancelParent := context.WithCancel(context.Background())

	const childCount = 3
	var wg sync.WaitGroup
	wg.Add(childCount)

	for i := 1; i <= childCount; i++ {
		childCtx, _ := context.WithCancel(parentCtx)
		go func(id int, ctx context.Context) {
			defer wg.Done()
			<-ctx.Done()
			t.Logf("子协程 %d 感知到父 context 取消，退出 (err=%v)", id, ctx.Err())
		}(i, childCtx)
	}

	// time.Sleep(40 * time.Millisecond)
	t.Log("取消 parentCtx，一次性广播通知所有子协程")
	cancelParent()

	wg.Wait()
	t.Log("所有子协程已退出")
}
