package tcp_snippet

import (
	"fmt"
	"io"
	"net"
	"sync"
	"testing"
	"time"
)

// 示例 1: 启用 TCP_NODELAY（禁用 Nagle 算法）
// 禁用 Nagle 后，数据立即发送，不会缓冲等待
// 优点：降低延迟，适合实时应用
// 缺点：可能产生更多小包，降低网络利用率
func TestTCPWithNoDelay(t *testing.T) {
	t.Log("=== 测试：禁用 Nagle 算法（TCP_NODELAY = true）===")

	// 创建监听器
	listener, err := net.Listen("tcp", "127.0.0.1:0")
	if err != nil {
		t.Fatalf("创建监听器失败: %v", err)
	}
	defer listener.Close()

	serverAddr := listener.Addr().String()
	t.Logf("服务器监听地址: %s", serverAddr)

	// 用于统计的变量
	var totalLatency time.Duration
	var packetCount int
	mu := sync.Mutex{}

	// 启动服务器
	var wg sync.WaitGroup
	wg.Add(1)
	go func() {
		defer wg.Done()
		conn, err := listener.Accept()
		if err != nil {
			return
		}
		defer conn.Close()

		// 服务器：立即回显收到的数据
		buf := make([]byte, 1024)
		for {
			n, err := conn.Read(buf)
			if err != nil {
				if err != io.EOF {
					t.Logf("服务器读取错误: %v", err)
				}
				break
			}

			// 立即回显
			_, err = conn.Write(buf[:n])
			if err != nil {
				t.Logf("服务器写入错误: %v", err)
				break
			}
		}
	}()

	// 稍等，确保服务器启动
	time.Sleep(100 * time.Millisecond)

	// 客户端连接
	conn, err := net.Dial("tcp", serverAddr)
	if err != nil {
		t.Fatalf("客户端连接失败: %v", err)
	}
	defer conn.Close()

	// 关键：启用 TCP_NODELAY，禁用 Nagle 算法
	tcpConn := conn.(*net.TCPConn)
	err = tcpConn.SetNoDelay(true) // true = 禁用 Nagle 算法
	if err != nil {
		t.Fatalf("设置 NoDelay 失败: %v", err)
	}
	t.Log("✅ TCP_NODELAY = true (禁用 Nagle 算法)")

	// 发送多个小数据包，测量往返延迟
	numPackets := 20
	packetSize := 10 // 小数据包（10 字节）

	t.Logf("\n发送 %d 个小数据包，每个 %d 字节", numPackets, packetSize)

	for i := 0; i < numPackets; i++ {
		// 准备数据
		data := []byte(fmt.Sprintf("PKT_%05d", i))

		// 记录发送时间
		sendTime := time.Now()

		// 发送数据
		_, err := conn.Write(data)
		if err != nil {
			t.Fatalf("发送数据失败: %v", err)
		}

		// 读取回显
		buf := make([]byte, len(data))
		_, err = io.ReadFull(conn, buf)
		if err != nil {
			t.Fatalf("读取回显失败: %v", err)
		}

		// 计算往返延迟
		latency := time.Since(sendTime)

		mu.Lock()
		totalLatency += latency
		packetCount++
		mu.Unlock()

		t.Logf("数据包 #%d: 往返延迟 = %v", i, latency)

		// 短暂间隔，模拟真实场景
		time.Sleep(5 * time.Millisecond)
	}

	// 关闭连接，等待服务器退出
	conn.Close()
	listener.Close()
	wg.Wait()

	// 统计结果
	avgLatency := totalLatency / time.Duration(packetCount)
	t.Logf("\n=== 统计结果（禁用 Nagle 算法）===")
	t.Logf("数据包数量: %d", packetCount)
	t.Logf("总延迟: %v", totalLatency)
	t.Logf("平均往返延迟: %v", avgLatency)
	t.Logf("\n说明：")
	t.Logf("  - 禁用 Nagle 后，数据立即发送，不等待缓冲")
	t.Logf("  - 延迟更低，适合实时应用（游戏、SSH、视频通话）")
	t.Logf("  - 可能产生更多小网络包")
}

// 示例 2: 模拟批量小数据传输场景（禁用 Nagle 算法）
// 展示禁用 Nagle 后网络包数量的变化
func TestTCPNoDelay_BulkSmallData(t *testing.T) {
	t.Log("=== 测试：批量小数据传输（禁用 Nagle 算法）===")

	// 创建监听器
	listener, err := net.Listen("tcp", "127.0.0.1:0")
	if err != nil {
		t.Fatalf("创建监听器失败: %v", err)
	}
	defer listener.Close()

	serverAddr := listener.Addr().String()

	// 服务器：统计接收到的数据包数量
	receivedPackets := 0
	totalBytes := 0
	var wg sync.WaitGroup
	wg.Add(1)

	go func() {
		defer wg.Done()
		conn, err := listener.Accept()
		if err != nil {
			return
		}
		defer conn.Close()

		buf := make([]byte, 4096)
		for {
			n, err := conn.Read(buf)
			if err != nil {
				break
			}
			receivedPackets++
			totalBytes += n
			t.Logf("服务器收到数据包 #%d: %d 字节", receivedPackets, n)
		}
	}()

	time.Sleep(100 * time.Millisecond)

	// 客户端连接
	conn, err := net.Dial("tcp", serverAddr)
	if err != nil {
		t.Fatalf("客户端连接失败: %v", err)
	}
	defer conn.Close()

	// 禁用 Nagle 算法
	tcpConn := conn.(*net.TCPConn)
	err = tcpConn.SetNoDelay(true)
	if err != nil {
		t.Fatalf("设置 NoDelay 失败: %v", err)
	}
	t.Log("✅ 禁用 Nagle 算法（TCP_NODELAY = true）")

	// 连续发送多个小数据包
	numWrites := 100
	dataSize := 20
	startTime := time.Now()

	t.Logf("\n连续发送 %d 个小数据包（每个 %d 字节）", numWrites, dataSize)

	for i := 0; i < numWrites; i++ {
		data := []byte(fmt.Sprintf("DATA_%015d", i))
		_, err := conn.Write(data)
		if err != nil {
			t.Fatalf("写入失败: %v", err)
		}
		// 不等待，立即发送下一个
	}

	// 等待数据发送完成
	time.Sleep(100 * time.Millisecond)

	duration := time.Since(startTime)

	// 关闭连接
	conn.Close()
	listener.Close()
	wg.Wait()

	// 统计结果
	t.Logf("\n=== 统计结果（禁用 Nagle 算法）===")
	t.Logf("客户端发送次数: %d 次", numWrites)
	t.Logf("服务器接收包数: %d 个", receivedPackets)
	t.Logf("总字节数: %d 字节", totalBytes)
	t.Logf("总耗时: %v", duration)
	t.Logf("包合并率: %.2f%% (%d 次写入 → %d 个网络包)",
		float64(numWrites-receivedPackets)/float64(numWrites)*100,
		numWrites, receivedPackets)
	t.Logf("\n特点：禁用 Nagle 后，每个 write() 调用更可能对应一个网络包")
	t.Logf("优点：延迟低")
	t.Logf("缺点：网络包数量更多，网络效率可能降低")
}

// 示例 3: 模拟交互式应用（禁用 Nagle 改善延迟）
// 展示禁用 Nagle 算法在交互式应用中的优势
func TestTCPNoDelay_InteractiveApp(t *testing.T) {
	t.Log("=== 测试：交互式应用（禁用 Nagle 算法）===")

	listener, err := net.Listen("tcp", "127.0.0.1:0")
	if err != nil {
		t.Fatalf("创建监听器失败: %v", err)
	}
	defer listener.Close()

	serverAddr := listener.Addr().String()

	// 服务器：模拟需要立即响应的场景
	var wg sync.WaitGroup
	wg.Add(1)
	go func() {
		defer wg.Done()
		conn, err := listener.Accept()
		if err != nil {
			return
		}
		defer conn.Close()

		buf := make([]byte, 1024)
		for {
			n, err := conn.Read(buf)
			if err != nil {
				break
			}

			// 立即响应
			response := []byte(fmt.Sprintf("ACK:%s", string(buf[:n])))
			conn.Write(response)
		}
	}()

	time.Sleep(100 * time.Millisecond)

	// 客户端
	conn, err := net.Dial("tcp", serverAddr)
	if err != nil {
		t.Fatalf("客户端连接失败: %v", err)
	}
	defer conn.Close()

	// 禁用 Nagle 算法
	tcpConn := conn.(*net.TCPConn)
	tcpConn.SetNoDelay(true)
	t.Log("✅ 禁用 Nagle 算法（TCP_NODELAY = true）")

	t.Logf("\n模拟用户输入场景（每次输入一个字符）")

	// 模拟用户逐字符输入（交互式场景）
	input := "Hello"
	var totalLatency time.Duration

	for i, char := range input {
		startTime := time.Now()

		// 发送单个字符
		_, err := conn.Write([]byte{byte(char)})
		if err != nil {
			t.Fatalf("发送失败: %v", err)
		}

		// 等待响应
		buf := make([]byte, 128)
		n, err := conn.Read(buf)
		if err != nil {
			t.Fatalf("读取失败: %v", err)
		}

		latency := time.Since(startTime)
		totalLatency += latency

		t.Logf("字符 '%c' (#%d): 延迟 = %v, 响应 = %s",
			char, i+1, latency, string(buf[:n]))
	}

	avgLatency := totalLatency / time.Duration(len(input))

	t.Logf("\n=== 结果 ===")
	t.Logf("平均响应延迟: %v", avgLatency)
	t.Logf("\n✅ 优势：禁用 Nagle 后，数据立即发送")
	t.Logf("  - 每个字符立即传输，无缓冲延迟")
	t.Logf("  - 交互式应用体验更好")
	t.Logf("  - 适用场景：SSH、Telnet、在线游戏、即时通讯")

	conn.Close()
	listener.Close()
	wg.Wait()
}

// 示例 4: 对比测试 - 同时运行启用和禁用 NoDelay 的场景
func TestTCPNoDelay_Comparison(t *testing.T) {
	t.Log("=== 对比测试：Nagle vs No-Nagle ===")

	// 测试函数
	runTest := func(useNoDelay bool, label string) time.Duration {
		listener, _ := net.Listen("tcp", "127.0.0.1:0")
		defer listener.Close()

		var wg sync.WaitGroup
		wg.Add(1)
		go func() {
			defer wg.Done()
			conn, _ := listener.Accept()
			defer conn.Close()
			buf := make([]byte, 1024)
			for {
				n, err := conn.Read(buf)
				if err != nil {
					break
				}
				conn.Write(buf[:n])
			}
		}()

		time.Sleep(50 * time.Millisecond)

		conn, _ := net.Dial("tcp", listener.Addr().String())
		defer conn.Close()

		tcpConn := conn.(*net.TCPConn)
		tcpConn.SetNoDelay(useNoDelay)

		// 发送 10 个小包，测量总延迟
		var totalLatency time.Duration
		for i := 0; i < 10; i++ {
			start := time.Now()
			conn.Write([]byte("X"))
			buf := make([]byte, 1)
			io.ReadFull(conn, buf)
			totalLatency += time.Since(start)
		}

		conn.Close()
		listener.Close()
		wg.Wait()

		avgLatency := totalLatency / 10
		t.Logf("%s: 平均延迟 = %v", label, avgLatency)
		return avgLatency
	}

	// 运行对比测试
	t.Log("\n测试 1: 使用 Nagle 算法")
	latencyWithNagle := runTest(false, "Nagle 启用")

	t.Log("\n测试 2: 禁用 Nagle 算法")
	latencyNoNagle := runTest(true, "Nagle 禁用")

	// 对比结果
	improvement := float64(latencyWithNagle-latencyNoNagle) / float64(latencyWithNagle) * 100
	t.Logf("\n=== 对比结果 ===")
	t.Logf("使用 Nagle:  %v", latencyWithNagle)
	t.Logf("禁用 Nagle:  %v", latencyNoNagle)
	if improvement > 0 {
		t.Logf("延迟改善:    %.1f%%", improvement)
		t.Logf("✅ 禁用 Nagle 算法降低了延迟")
	} else {
		t.Logf("延迟变化:    %.1f%%", improvement)
	}
}
