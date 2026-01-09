package chansnippet

import (
	"sync"
	"testing"
	"time"
)

// 示例 1: 使用 range 遍历通道
// 这种方式会自动不断接收数据，直到通道被 close()
func TestChanRange(t *testing.T) {
	ch := make(chan int)

	// 生产者：发送数据并关闭通道
	go func() {
		for i := 0; i < 5; i++ {
			ch <- i
			t.Logf("Sent: %d", i)
		}
		// close(ch) // 重要：发送完毕必须关闭，否则 range 会死锁
	}()

	// 消费者：使用 range 自动遍历
	for val := range ch {
		t.Logf("Received: %d", val)
	}
	t.Log("Channel closed, loop finished")
}

// 示例 2: 使用 select 处理多通道和超时
// select 可以同时监听多个通道的操作，哪个好了执行哪个
func TestChanSelect(t *testing.T) {
	ch1 := make(chan string)
	ch2 := make(chan string)

	// 模拟两个耗时任务
	go func() {
		time.Sleep(100 * time.Millisecond)
		ch1 <- "Result form service 1"
	}()

	go func() {
		time.Sleep(200 * time.Millisecond)
		ch2 <- "Result form service 2"
	}()

	// 监听哪个结果先回来
	// 还可以加上 time.After 做超时控制
	for i := 0; i < 2; i++ {
		select {
		case msg1 := <-ch1:
			t.Logf("Received from ch1: %s", msg1)
		case msg2 := <-ch2:
			t.Logf("Received from ch2: %s", msg2)
		case <-time.After(500 * time.Millisecond):
			t.Log("Timeout!")
		}
	}
}

// 示例 3: 判断通道是否关闭
// 使用 v, ok := <-ch 语法，ok 为 false 表示通道关闭且无数据
func TestChanCloseCheck(t *testing.T) {
	ch := make(chan int, 2)
	ch <- 10
	ch <- 20
	close(ch)

	// 第一次接收
	v1, ok1 := <-ch
	t.Logf("v: %d, ok: %v", v1, ok1) // ok: true

	// 第二次接收
	v2, ok2 := <-ch
	t.Logf("v: %d, ok: %v", v2, ok2) // ok: true

	// 第三次接收：缓冲区空且已关闭
	v3, ok3 := <-ch
	t.Logf("v: %d, ok: %v", v3, ok3) // ok: false, v: 0 (零值)

	if !ok3 {
		t.Log("Channel is closed and empty")
	}
}
