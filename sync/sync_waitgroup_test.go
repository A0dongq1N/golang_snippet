package syncsnippet

import (
	"sync"
	"testing"
	"time"
)

/*
sync.WaitGroup 本质上是一个并发安全的“任务计数器”，只有 3 个核心方法：
1. Add(n) ：计数器 +n（表示新增 n 个待完成任务）
2. Done() ：计数器 -1（等价于 Add(-1)，通常配合 defer 在协程结束时调用）
3. Wait() ：阻塞当前协程，直到计数器归 0 才放行
*/

// TestWaitGroup_Basic 演示最基础的用法：主协程等待多个并发任务全部完成。
func TestWaitGroup_Basic(t *testing.T) {
	var wg sync.WaitGroup

	for i := 1; i <= 3; i++ {
		// 坑点提示：wg.Add(1) 必须写在 go 启动协程之前！
		// 如果写在协程内部，主协程可能还没等子协程跑起来就执行到 wg.Wait()，此时计数器为 0 会直接提前返回。
		wg.Add(1)

		go func(taskID int) {
			defer wg.Done() // 函数返回时计数器 -1
			t.Logf("任务 %d 开始执行", taskID)
			time.Sleep(time.Duration(taskID*50) * time.Millisecond)
			t.Logf("任务 %d 执行完成", taskID)
		}(i)
	}

	t.Log("主协程调用 wg.Wait()，等待所有任务完成...")
	wg.Wait() // 阻塞，直到 3 个任务都调用了 Done()（计数器从 3 -> 0）
	t.Log("所有任务已完成，主协程继续往下走")
}

// worker 接收 *sync.WaitGroup 指针
func worker(t *testing.T, id int, wg *sync.WaitGroup) {
	defer wg.Done()
	t.Logf("worker %d 处理中...", id)
	time.Sleep(30 * time.Millisecond)
	t.Logf("worker %d 完成", id)
}

// TestWaitGroup_PassPointer 演示把 WaitGroup 传给函数时必须传指针。
// 如果按值传递（wg sync.WaitGroup），函数内 Done() 修改的是副本的计数器，
// 主协程持有的原 WaitGroup 计数器永远不会归 0，导致死锁（fatal error: all goroutines are asleep - deadlock!）。
func TestWaitGroup_PassPointer(t *testing.T) {
	var wg sync.WaitGroup

	for i := 1; i <= 3; i++ {
		wg.Add(1)
		go worker(t, i, &wg) // 必须传 &wg
	}

	wg.Wait()
	t.Log("所有 worker 完成")
}

// TestWaitGroup_TwoStage 演示两个 WaitGroup 配合实现“分阶段同步”（对应 TestRWMutexStrictOrder 的场景）：
// - ready：等所有协程“就绪”（到达某个检查点，但协程还没退出）
// - done ：等所有协程“彻底结束”
func TestWaitGroup_TwoStage(t *testing.T) {
	var ready sync.WaitGroup
	var done sync.WaitGroup

	const workers = 3
	ready.Add(workers)
	done.Add(workers)

	for i := 1; i <= workers; i++ {
		go func(id int) {
			defer done.Done() // 阶段2：整个协程退出时才减 1

			// 模拟初始化准备工作
			time.Sleep(30 * time.Millisecond)
			t.Logf("worker %d 准备就绪", id)
			ready.Done() // 阶段1：准备好就减 1，此时协程继续往下干活，并不会退出

			// 模拟正式干活
			time.Sleep(80 * time.Millisecond)
			t.Logf("worker %d 干活结束", id)
		}(i)
	}

	ready.Wait() // 只要所有 worker 准备就绪就放行（此时它们还在继续干活）
	t.Log(">>> 主协程：所有 worker 已就绪，可以开始下一步协调 <<<")

	done.Wait() // 等所有 worker 彻底干完活退出
	t.Log(">>> 主协程：所有 worker 已全部结束 <<<")
}

// TestWaitGroup_Reuse 演示 WaitGroup 的复用：
// 只要上一轮 Wait() 已经返回（计数器归 0），就可以安全地用于下一轮。
func TestWaitGroup_Reuse(t *testing.T) {
	var wg sync.WaitGroup

	for round := 1; round <= 2; round++ {
		t.Logf("=== 第 %d 轮开始 ===", round)
		for i := 1; i <= 2; i++ {
			wg.Add(1)
			go func(r, id int) {
				defer wg.Done()
				time.Sleep(20 * time.Millisecond)
				t.Logf("第 %d 轮 - 任务 %d 完成", r, id)
			}(round, i)
		}
		wg.Wait()
		t.Logf("=== 第 %d 轮全部完成 ===", round)
	}
}
