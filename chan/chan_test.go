package chansnippet

import (
	"testing"
)

func TestChan(t *testing.T) {
	// 修改为缓冲通道，容量为3，这样写入前3个元素不会阻塞
	ch := make(chan int, 3)
	ch <- 1
	ch <- 2
	ch <- 3
	t.Log("Done sending")

	// 演示接收操作：箭头从 ch 出来 (<-ch)
	val := <-ch
	t.Logf("Received value: %d", val)
}
