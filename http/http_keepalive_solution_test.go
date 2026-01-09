package http_snippet

import (
	"bytes"
	"errors"
	"fmt"
	"io"
	"net/http"
	"net/http/httptest"
	"strings"
	"sync"
	"testing"
	"time"
)

// 解决方案 1: 调整 Client 的 IdleConnTimeout 小于 Server 的 IdleTimeout
// 这是最推荐的方案，让 Client 主动清理过期连接
func TestHTTPKeepAliveSolution_IdleTimeout(t *testing.T) {
	t.Log("=== 解决方案 1: 合理配置 IdleConnTimeout ===")

	// 创建 Server，IdleTimeout 设置为 3 秒
	server := httptest.NewUnstartedServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusOK)
		fmt.Fprintf(w, "Response at %s", time.Now().Format("15:04:05.000"))
	}))
	server.Config.IdleTimeout = 3 * time.Second
	server.Start()
	defer server.Close()

	// 创建 Client，IdleConnTimeout 设置为 2 秒（小于 Server 的 3 秒）
	// 这样 Client 会在 Server 关闭连接之前主动清理
	client := &http.Client{
		Transport: &http.Transport{
			MaxIdleConns:        10,
			MaxIdleConnsPerHost: 5,
			IdleConnTimeout:     2 * time.Second, // 关键：小于 Server 的 IdleTimeout
			DisableKeepAlives:   false,
		},
	}

	// 第一次请求
	t.Log("第一次请求：建立连接")
	resp1, err := client.Get(server.URL)
	if err != nil {
		t.Fatalf("第一次请求失败: %v", err)
	}
	body1, _ := io.ReadAll(resp1.Body)
	resp1.Body.Close()
	t.Logf("第一次请求成功: %s", string(body1))

	// 等待 2.5 秒，超过 Client 的 IdleConnTimeout (2s)，但小于 Server 的 IdleTimeout (3s)
	t.Log("等待 2.5 秒...")
	time.Sleep(2500 * time.Millisecond)

	// 第二次请求：Client 已经清理了过期连接，会建立新连接
	t.Log("第二次请求：Client 会建立新连接（因为旧连接已过期）")

	var wg sync.WaitGroup
	successCount := 0
	errorCount := 0
	mu := sync.Mutex{}

	for i := 0; i < 10; i++ {
		wg.Add(1)
		go func(idx int) {
			defer wg.Done()
			resp, err := client.Get(server.URL)

			mu.Lock()
			defer mu.Unlock()

			if err != nil {
				errorCount++
				t.Logf("请求 #%d 失败: %v", idx, err)
			} else {
				successCount++
				body, _ := io.ReadAll(resp.Body)
				resp.Body.Close()
				t.Logf("请求 #%d 成功: %s", idx, string(body))
			}
		}(i)
	}

	wg.Wait()

	t.Logf("\n=== 结果统计 ===")
	t.Logf("成功请求数: %d", successCount)
	t.Logf("失败请求数: %d", errorCount)
	t.Logf("\n✅ 通过合理配置 IdleConnTimeout，几乎不会出现连接复用失败的问题")
}

// 解决方案 2: 应用层重试机制
// 针对 POST 等非幂等请求，或 Body 是流的情况，需要应用层自己处理重试
func TestHTTPKeepAliveSolution_ManualRetry(t *testing.T) {
	t.Log("=== 解决方案 2: 应用层重试机制 ===")

	requestCount := 0
	server := httptest.NewUnstartedServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		requestCount++

		// 模拟第一次请求正常
		if requestCount == 1 {
			w.WriteHeader(http.StatusOK)
			body, _ := io.ReadAll(r.Body)
			fmt.Fprintf(w, "Received: %s", string(body))
			return
		}

		// 模拟第二次请求时，连接在接收数据过程中断开
		if requestCount == 2 {
			// 读取部分数据后关闭连接
			io.ReadAll(r.Body)
			hj, ok := w.(http.Hijacker)
			if ok {
				conn, _, _ := hj.Hijack()
				conn.Close()
				t.Logf("Server 在第 2 次请求时关闭了连接")
			}
			return
		}

		// 第三次请求（重试后）正常响应
		w.WriteHeader(http.StatusOK)
		body, _ := io.ReadAll(r.Body)
		fmt.Fprintf(w, "Received after retry: %s", string(body))
	}))
	server.Config.IdleTimeout = 1 * time.Second
	server.Start()
	defer server.Close()

	client := &http.Client{
		Transport: &http.Transport{
			DisableKeepAlives: false,
		},
		Timeout: 3 * time.Second,
	}

	// 封装一个带重试的请求函数
	doRequestWithRetry := func(method, url string, body []byte, maxRetries int) (*http.Response, error) {
		var lastErr error

		for attempt := 0; attempt <= maxRetries; attempt++ {
			// 每次重试都创建新的 Request（因为 Body 可能已被读取）
			req, err := http.NewRequest(method, url, bytes.NewReader(body))
			if err != nil {
				return nil, err
			}

			resp, err := client.Do(req)

			// 检查是否是连接关闭相关的错误
			if err != nil {
				// 判断是否是可重试的错误
				if isRetriableError(err) && attempt < maxRetries {
					lastErr = err
					t.Logf("请求失败（尝试 %d/%d）: %v，准备重试...", attempt+1, maxRetries+1, err)
					time.Sleep(100 * time.Millisecond) // 短暂延迟后重试
					continue
				}
				return nil, err
			}

			// 请求成功
			return resp, nil
		}

		return nil, fmt.Errorf("请求失败，已重试 %d 次: %w", maxRetries, lastErr)
	}

	// 第一次请求：建立连接
	t.Log("第一次请求（POST）")
	postData := []byte(`{"message": "hello"}`)
	resp1, err := doRequestWithRetry("POST", server.URL, postData, 2)
	if err != nil {
		t.Fatalf("第一次请求失败: %v", err)
	}
	body1, _ := io.ReadAll(resp1.Body)
	resp1.Body.Close()
	t.Logf("第一次请求成功: %s", string(body1))

	// 等待，让连接进入空闲状态
	time.Sleep(1200 * time.Millisecond)

	// 第二次请求：会遇到连接关闭，但会自动重试
	t.Log("第二次请求（POST，会遇到连接关闭）")
	resp2, err := doRequestWithRetry("POST", server.URL, postData, 2)
	if err != nil {
		t.Logf("第二次请求最终失败: %v", err)
	} else {
		body2, _ := io.ReadAll(resp2.Body)
		resp2.Body.Close()
		t.Logf("✅ 第二次请求最终成功（经过重试）: %s", string(body2))
	}
}

// 判断错误是否可重试
func isRetriableError(err error) bool {
	if err == nil {
		return false
	}

	// 检查是否是 EOF 或连接重置错误
	if errors.Is(err, io.EOF) {
		return true
	}

	errStr := err.Error()
	retriableErrors := []string{
		"connection reset by peer",
		"broken pipe",
		"use of closed network connection",
		"EOF",
	}

	for _, retryErr := range retriableErrors {
		if strings.Contains(errStr, retryErr) {
			return true
		}
	}

	return false
}

// 解决方案 3: 使用 HTTP/2（更好的连接管理）
// HTTP/2 支持多路复用，一个连接可以处理多个请求，减少了连接管理的复杂性
func TestHTTPKeepAliveSolution_HTTP2(t *testing.T) {
	t.Log("=== 解决方案 3: 使用 HTTP/2 ===")

	// 创建支持 HTTP/2 的 Server
	server := httptest.NewUnstartedServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusOK)
		fmt.Fprintf(w, "Protocol: %s, Response at %s", r.Proto, time.Now().Format("15:04:05.000"))
	}))
	server.EnableHTTP2 = true
	server.StartTLS()
	defer server.Close()

	// 创建支持 HTTP/2 的 Client
	client := server.Client()
	client.Transport.(*http.Transport).ForceAttemptHTTP2 = true

	// 发送多个请求
	for i := 0; i < 5; i++ {
		resp, err := client.Get(server.URL)
		if err != nil {
			t.Logf("请求 #%d 失败: %v", i, err)
			continue
		}

		body, _ := io.ReadAll(resp.Body)
		resp.Body.Close()
		t.Logf("请求 #%d 成功: %s", i, string(body))

		if i == 2 {
			// 等待一段时间
			time.Sleep(500 * time.Millisecond)
		}
	}

	t.Logf("\n✅ HTTP/2 通过多路复用，在单个连接上处理多个请求，")
	t.Logf("   减少了连接管理的复杂性，提高了稳定性")
}

// 解决方案 4: 禁用 Keep-Alive（不推荐，但在某些场景下有用）
// 适用于请求频率低、对延迟不敏感的场景
func TestHTTPKeepAliveSolution_DisableKeepAlive(t *testing.T) {
	t.Log("=== 解决方案 4: 禁用 Keep-Alive（不推荐）===")

	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusOK)
		fmt.Fprintf(w, "Connection: %s", r.Header.Get("Connection"))
	}))
	defer server.Close()

	// 方式 1: 在 Transport 级别禁用
	client1 := &http.Client{
		Transport: &http.Transport{
			DisableKeepAlives: true, // 禁用 Keep-Alive，每次都是短连接
		},
	}

	resp1, err := client1.Get(server.URL)
	if err != nil {
		t.Fatalf("请求失败: %v", err)
	}
	body1, _ := io.ReadAll(resp1.Body)
	resp1.Body.Close()
	t.Logf("方式 1 - Transport 级别禁用: %s", string(body1))

	// 方式 2: 在单个 Request 级别禁用
	client2 := &http.Client{}
	req, _ := http.NewRequest("GET", server.URL, nil)
	req.Close = true // 仅此请求禁用 Keep-Alive

	resp2, err := client2.Do(req)
	if err != nil {
		t.Fatalf("请求失败: %v", err)
	}
	body2, _ := io.ReadAll(resp2.Body)
	resp2.Body.Close()
	t.Logf("方式 2 - Request 级别禁用: %s", string(body2))

	t.Logf("\n⚠️  禁用 Keep-Alive 会增加 TCP 握手开销，")
	t.Logf("   仅在特殊场景下使用（如请求频率很低）")
}

// 解决方案 5: 综合最佳实践
// 结合多种策略，提供一个生产级别的 HTTP Client 配置示例
func TestHTTPKeepAliveSolution_BestPractice(t *testing.T) {
	t.Log("=== 解决方案 5: 综合最佳实践 ===")

	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusOK)
		fmt.Fprintf(w, "OK")
	}))
	defer server.Close()

	// 生产级别的 HTTP Client 配置
	transport := &http.Transport{
		// 连接池配置
		MaxIdleConns:        100,              // 最大空闲连接数
		MaxIdleConnsPerHost: 10,               // 每个 host 的最大空闲连接数
		MaxConnsPerHost:     100,              // 每个 host 的最大连接数（包括活跃的）
		IdleConnTimeout:     30 * time.Second, // 空闲连接超时（应小于 Server 端设置）

		// 超时配置
		TLSHandshakeTimeout:   10 * time.Second, // TLS 握手超时
		ResponseHeaderTimeout: 10 * time.Second, // 等待响应头超时
		ExpectContinueTimeout: 1 * time.Second,  // 等待 100-Continue 响应超时

		// Keep-Alive 配置
		DisableKeepAlives: false, // 启用 Keep-Alive

		// HTTP/2 配置
		ForceAttemptHTTP2: true, // 尝试使用 HTTP/2
	}

	client := &http.Client{
		Transport: transport,
		Timeout:   30 * time.Second, // 整个请求的总超时
	}

	// 测试多个并发请求
	var wg sync.WaitGroup
	successCount := 0
	errorCount := 0
	mu := sync.Mutex{}

	for i := 0; i < 20; i++ {
		wg.Add(1)
		go func(idx int) {
			defer wg.Done()

			resp, err := client.Get(server.URL)

			mu.Lock()
			defer mu.Unlock()

			if err != nil {
				errorCount++
				t.Logf("请求 #%d 失败: %v", idx, err)
			} else {
				successCount++
				resp.Body.Close()
			}
		}(i)

		// 模拟请求间隔
		time.Sleep(50 * time.Millisecond)
	}

	wg.Wait()

	t.Logf("\n=== 结果统计 ===")
	t.Logf("成功请求数: %d", successCount)
	t.Logf("失败请求数: %d", errorCount)
	t.Logf("\n✅ 最佳实践总结：")
	t.Logf("1. IdleConnTimeout < Server IdleTimeout")
	t.Logf("2. 设置合理的超时时间")
	t.Logf("3. 限制连接池大小，避免资源浪费")
	t.Logf("4. 启用 HTTP/2 支持")
	t.Logf("5. 对于非幂等请求，应用层添加重试逻辑")
}
