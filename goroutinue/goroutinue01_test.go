package goroutinuesnippet

import (
	"fmt"
	"sync"
	"testing"
	"time"
)

// 1. 通过sync.WaitGroup等待goroutine结束
func TestGoroutinue01(t *testing.T) {
	var wg = new(sync.WaitGroup)
	wg.Add(1)
	go f(wg, 10)
	wg.Wait()
	t.Logf("main goroutine done, time: %v", time.Now().Format(time.RFC3339Nano))
}

// 这里的wg必须是指针类型，因为必须保证主协程和子协程持有同一个wg对象，子协程在退出前调用 wg.Done()，它实际上是在减少副本的计数器。
// 主协程调用的 wg.Wait() 一直在等待原始 wg 的计数器归零。如果持有的不是同一个wg对象，wg 的计数器从未被减少，主协程会永久阻塞，导致死锁。
func f(wg *sync.WaitGroup, n int) {
	for i := 0; i < 10; i++ {
		n++
		fmt.Println(n)
		time.Sleep(1 * time.Second)
	}
	fmt.Printf("sub goroutine done, time: %v", time.Now().Format(time.RFC3339Nano))
	defer wg.Done()

}
