package http_snippet

import (
	"bytes"
	"fmt"
	"io"
	"net/http"
	"net/http/httptest"
	"sync"
	"testing"
	"time"
)

// 示例 1: 模拟 HTTP Keep-Alive 竞态条件导致的错误
// 使用 POST 请求，因为 Go 不会自动重试 POST，更容易复现错误
func TestHTTPKeepAliveRaceCondition(t *testing.T) {
	t.Log("=== 模拟 HTTP Keep-Alive 竞态条件 ===")

	requestCount := 0
	mu := sync.Mutex{}

	// 创建一个会在第二批请求时关闭连接的 Server
	server := httptest.NewUnstartedServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		mu.Lock()
		requestCount++
		currentCount := requestCount
		mu.Unlock()

		// 第一次请求正常处理
		if currentCount == 1 {
			body, _ := io.ReadAll(r.Body)
			w.WriteHeader(http.StatusOK)
			fmt.Fprintf(w, "Received: %s at %s", string(body), time.Now().Format("15:04:05.000"))
			return
		}

		// 第二批请求：随机决定是否关闭连接（模拟竞态条件）
		// 有 50% 的概率在读取 body 后立即关闭连接
		if currentCount > 1 && currentCount%2 == 0 {
			// 读取 body 后立即关闭连接，不发送响应
			io.ReadAll(r.Body)
			hj, ok := w.(http.Hijacker)
			if ok {
				conn, _, _ := hj.Hijack()
				conn.Close() // 直接关闭底层连接
				t.Logf("Server 主动关闭了第 %d 个请求的连接", currentCount)
				return
			}
		}

		// 其他请求正常处理
		body, _ := io.ReadAll(r.Body)
		w.WriteHeader(http.StatusOK)
		fmt.Fprintf(w, "Received: %s at %s", string(body), time.Now().Format("15:04:05.000"))
	}))

	// 自定义 Server 配置，设置很短的空闲超时
	server.Config.IdleTimeout = 1 * time.Second
	server.Config.ReadHeaderTimeout = 5 * time.Second

	server.Start()
	defer server.Close()

	// 创建一个启用 Keep-Alive 的 HTTP Client
	// 注意：这里的 IdleConnTimeout 设置得比 Server 的 IdleTimeout 长
	client := &http.Client{
		Transport: &http.Transport{
			MaxIdleConns:        1,                // 只保持 1 个连接，确保会复用
			MaxIdleConnsPerHost: 1,                // 每个 host 只保持 1 个连接
			IdleConnTimeout:     10 * time.Second, // Client 认为连接可以保持 10 秒
			DisableKeepAlives:   false,            // 启用 Keep-Alive
		},
		Timeout: 3 * time.Second,
	}

	// 第一次请求：建立连接（使用 POST）
	t.Log("第一次请求（POST）：建立连接")
	postData := []byte(`{"message": "first request"}`)
	resp1, err := client.Post(server.URL, "application/json", bytes.NewReader(postData))
	if err != nil {
		t.Fatalf("第一次请求失败: %v", err)
	}
	body1, _ := io.ReadAll(resp1.Body)
	resp1.Body.Close()
	t.Logf("第一次请求成功: %s", string(body1))

	// 稍等片刻，让连接回到连接池
	time.Sleep(100 * time.Millisecond)

	// 第二批请求：尝试复用连接，Server 会随机关闭部分连接
	t.Log("\n第二批请求（POST）：尝试复用连接，Server 会主动关闭部分连接")

	var wg sync.WaitGroup
	errorCount := 0
	successCount := 0
	muResult := sync.Mutex{}

	for i := 0; i < 10; i++ {
		wg.Add(1)
		go func(idx int) {
			defer wg.Done()

			// 稍微错开请求时间
			time.Sleep(time.Duration(idx) * 50 * time.Millisecond)

			postData := []byte(fmt.Sprintf(`{"message": "request #%d"}`, idx))
			resp, err := client.Post(server.URL, "application/json", bytes.NewReader(postData))

			muResult.Lock()
			defer muResult.Unlock()

			if err != nil {
				errorCount++
				t.Logf("❌ 请求 #%d 失败: %v", idx, err)
				// 常见的错误信息：
				// - "EOF"
				// - "connection reset by peer"
				// - "use of closed network connection"
			} else {
				successCount++
				body, _ := io.ReadAll(resp.Body)
				resp.Body.Close()
				t.Logf("✅ 请求 #%d 成功: %s", idx, string(body))
			}
		}(i)
	}

	wg.Wait()

	t.Logf("\n=== 结果统计 ===")
	t.Logf("成功请求数: %d", successCount)
	t.Logf("失败请求数: %d", errorCount)

	if errorCount > 0 {
		t.Logf("\n⚠️  成功复现问题！POST 请求遇到了连接关闭错误。")
		t.Logf("原因：Client 复用连接时，Server 主动关闭了连接")
		t.Logf("这模拟了生产环境中 Server 因超时而关闭连接的场景")
		t.Logf("解决方案：")
		t.Logf("  1. 设置 Client IdleConnTimeout < Server IdleTimeout")
		t.Logf("  2. 对 POST 等非幂等请求添加应用层重试逻辑")
	} else {
		t.Logf("\n说明：本次未触发错误（所有请求都避开了被关闭的连接）")
		t.Logf("但在生产环境中，这种连接复用失败的情况是真实存在的")
		t.Logf("建议参考解决方案进行优化，避免间歇性错误。")
	}
}
