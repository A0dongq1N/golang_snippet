package goroutinuesnippet

import (
	"context"
	"fmt"
	"testing"
	"time"
)

func TestGoroutineContext(t *testing.T) {
	ctx, cancel := context.WithCancel(context.Background())
	// 防御编程：defer 确保在函数退出时调用 cancel 函数，cancel多次执行支持幂等
	defer cancel()
	go GoroutineFunc(ctx, cancel)
	<-ctx.Done()
	fmt.Println("main goroutine received cancel signal")
}

func GoroutineFunc(ctx context.Context, cancel context.CancelFunc) {
	fmt.Println("sub goroutine started")
	time.Sleep(1 * time.Second)
	fmt.Println("sub goroutine finished")
	cancel()
}

func TestContextCustomCancelFunc(t *testing.T) {
	ctx, originalCancel := context.WithCancel(context.Background())
	customCancel := func() {
		fmt.Println("custom cancel function called")
		originalCancel()
	}
	defer customCancel()
	go GoroutineCustomCancelFunc(ctx, customCancel)
	<-ctx.Done()
	fmt.Println("main goroutine received cancel signal")
}

func GoroutineCustomCancelFunc(ctx context.Context, cancel context.CancelFunc) {
	fmt.Println("sub goroutine started")
	time.Sleep(1 * time.Second)
	fmt.Println("sub goroutine finished")
	cancel()
}
