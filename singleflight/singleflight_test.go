package singleflight_test

import (
	"context"
	"errors"
	"fmt"
	"sync"
	"sync/atomic"
	"testing"
	"time"

	"golang.org/x/sync/singleflight"
)

// TestSingleFlight_Do 演示最基础的 Do 用法：
// 多个 goroutine 并发请求同一个 key 时，底层函数只会执行一次，其余调用方共享结果（典型场景：防缓存击穿）。
func TestSingleFlight_Do(t *testing.T) {
	var g singleflight.Group
	var dbCallCount atomic.Int32

	queryDB := func(key string) (string, error) {
		dbCallCount.Add(1)
		time.Sleep(50 * time.Millisecond) // 模拟耗时查询
		return fmt.Sprintf("value-for-%s", key), nil
	}

	const concurrency = 10
	var wg sync.WaitGroup
	wg.Add(concurrency)

	for i := 0; i < concurrency; i++ {
		go func(id int) {
			defer wg.Done()
			val, err, shared := g.Do("user:1001", func() (any, error) {
				return queryDB("user:1001")
			})
			if err != nil {
				t.Errorf("goroutine %d unexpected err: %v", id, err)
				return
			}
			t.Logf("goroutine %d got val=%v, shared=%v", id, val, shared)
		}(i)
	}

	wg.Wait()

	if got := dbCallCount.Load(); got != 1 {
		t.Fatalf("expected dbCallCount=1, got %d", got)
	}
}

// TestSingleFlight_Do_DifferentKeys 演示不同 key 之间互不影响，会各自并发执行。
func TestSingleFlight_Do_DifferentKeys(t *testing.T) {
	var g singleflight.Group
	var callCount atomic.Int32

	keys := []string{"k1", "k2", "k3"}
	var wg sync.WaitGroup
	wg.Add(len(keys))

	for _, k := range keys {
		go func(key string) {
			defer wg.Done()
			val, err, shared := g.Do(key, func() (any, error) {
				callCount.Add(1)
				time.Sleep(30 * time.Millisecond)
				return "res:" + key, nil
			})
			if err != nil {
				t.Errorf("key %s err: %v", key, err)
			}
			t.Logf("key=%s, val=%v, shared=%v", key, val, shared)
		}(k)
	}

	wg.Wait()

	if got := callCount.Load(); got != int32(len(keys)) {
		t.Fatalf("expected callCount=%d, got %d", len(keys), got)
	}
}

// TestSingleFlight_DoChan_WithContext 演示 DoChan 配合 context 实现超时控制。
// Do 是阻塞的，如果某个慢请求卡住会导致所有等待方一起卡住；使用 DoChan + select 可以让调用方按自身超时提前返回。
func TestSingleFlight_DoChan_WithContext(t *testing.T) {
	var g singleflight.Group

	fetchWithTimeout := func(ctx context.Context, key string) (string, error) {
		ch := g.DoChan(key, func() (any, error) {
			time.Sleep(150 * time.Millisecond) // 模拟慢接口
			return "slow-result", nil
		})

		select {
		case <-ctx.Done():
			return "", ctx.Err()
		case res := <-ch:
			if res.Err != nil {
				return "", res.Err
			}
			return res.Val.(string), nil
		}
	}

	// 1. 超时时间较短的调用方会提前返回 context.DeadlineExceeded
	shortCtx, cancelShort := context.WithTimeout(context.Background(), 40*time.Millisecond)
	defer cancelShort()
	if _, err := fetchWithTimeout(shortCtx, "slow-key"); !errors.Is(err, context.DeadlineExceeded) {
		t.Fatalf("expected DeadlineExceeded, got %v", err)
	}

	// 2. 超时时间充足的调用方可以正常拿到结果
	longCtx, cancelLong := context.WithTimeout(context.Background(), 300*time.Millisecond)
	defer cancelLong()
	val, err := fetchWithTimeout(longCtx, "slow-key")
	if err != nil || val != "slow-result" {
		t.Fatalf("expected slow-result, got val=%q err=%v", val, err)
	}
}

// TestSingleFlight_Forget 演示 Forget 的用法：
// 主动从 Group 中移除正在执行中的 key，使后续到达的请求不再复用当前正在执行的调用，而是发起一次新的执行。
func TestSingleFlight_Forget(t *testing.T) {
	var g singleflight.Group
	var callCount atomic.Int32

	started := make(chan struct{})
	release := make(chan struct{})

	// 第一个请求进入并阻塞在 fn 中
	firstDone := make(chan any, 1)
	go func() {
		val, _, _ := g.Do("hot-key", func() (any, error) {
			n := callCount.Add(1)
			close(started)
			<-release
			return fmt.Sprintf("call-%d", n), nil
		})
		firstDone <- val
	}()

	<-started

	// 忘记 hot-key，后续新请求会重新执行 fn，而不会等待第一个请求
	g.Forget("hot-key")

	secondVal, err, _ := g.Do("hot-key", func() (any, error) {
		n := callCount.Add(1)
		return fmt.Sprintf("call-%d", n), nil
	})
	if err != nil {
		t.Fatalf("second call unexpected err: %v", err)
	}

	close(release)
	firstVal := <-firstDone

	t.Logf("firstVal=%v, secondVal=%v, totalCalls=%d", firstVal, secondVal, callCount.Load())
	if callCount.Load() != 2 {
		t.Fatalf("expected 2 calls after Forget, got %d", callCount.Load())
	}
}

// TestSingleFlight_ErrorShared 演示错误传播行为：
// 当 fn 返回 error 时，同一批次合并的所有调用方都会收到这个 error。
func TestSingleFlight_ErrorShared(t *testing.T) {
	var g singleflight.Group
	errDB := errors.New("db connection failed")

	const concurrency = 5
	var wg sync.WaitGroup
	var errCount atomic.Int32
	wg.Add(concurrency)

	for i := 0; i < concurrency; i++ {
		go func() {
			defer wg.Done()
			_, err, _ := g.Do("bad-key", func() (any, error) {
				time.Sleep(30 * time.Millisecond)
				return nil, errDB
			})
			if errors.Is(err, errDB) {
				errCount.Add(1)
			}
		}()
	}

	wg.Wait()

	if got := errCount.Load(); got != concurrency {
		t.Fatalf("expected all %d callers to receive errDB, got %d", concurrency, got)
	}
}
