package tcp_snippet

import (
	"fmt"
	"io"
	"net"
	"sync"
	"testing"
	"time"
)

// 示例 1: 禁用 TCP_NODELAY（使用 Nagle 算法）
// Nagle 算法会缓冲小数据包，等待更多数据或 ACK 后再发送
// 优点：减少小包数量，提高网络利用率
// 缺点：增加延迟，不适合实时性要求高的场景
func TestTCPWithNagleAlgorithm(t *testing.T) {
	t.Log("=== 测试：使用 Nagle 算法（TCP_NODELAY = false）===")

	// 创建监听器
	// 127.0.0.1:0 表示随机分配一个可用端口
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

	// 关键：禁用 TCP_NODELAY，使用 Nagle 算法
	tcpConn := conn.(*net.TCPConn)
	err = tcpConn.SetNoDelay(false) // false = 使用 Nagle 算法
	if err != nil {
		t.Fatalf("设置 NoDelay 失败: %v", err)
	}
	t.Log("✅ TCP_NODELAY = false (启用 Nagle 算法)")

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
	t.Logf("\n=== 统计结果（使用 Nagle 算法）===")
	t.Logf("数据包数量: %d", packetCount)
	t.Logf("总延迟: %v", totalLatency)
	t.Logf("平均往返延迟: %v", avgLatency)
	t.Logf("\n说明：")
	t.Logf("  - Nagle 算法会缓冲小数据包，等待 ACK 或更多数据")
	t.Logf("  - 适合批量传输大量数据的场景")
	t.Logf("  - 不适合需要低延迟的实时应用（如游戏、SSH）")
}

// 示例 2: 模拟批量小数据传输场景（使用 Nagle 算法）
// 这个场景展示 Nagle 算法如何减少网络包数量
func TestTCPWithNagle_BulkSmallData(t *testing.T) {
	t.Log("=== 测试：批量小数据传输（使用 Nagle 算法）===")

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

	// 使用 Nagle 算法
	tcpConn := conn.(*net.TCPConn)
	err = tcpConn.SetNoDelay(false)
	if err != nil {
		t.Fatalf("设置 NoDelay 失败: %v", err)
	}
	t.Log("✅ 启用 Nagle 算法")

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
	t.Logf("\n=== 统计结果（使用 Nagle 算法）===")
	t.Logf("客户端发送次数: %d 次", numWrites)
	t.Logf("服务器接收包数: %d 个", receivedPackets)
	t.Logf("总字节数: %d 字节", totalBytes)
	t.Logf("总耗时: %v", duration)
	t.Logf("包合并率: %.2f%% (%d 次写入 → %d 个网络包)",
		float64(numWrites-receivedPackets)/float64(numWrites)*100,
		numWrites, receivedPackets)
	t.Logf("\n优点：Nagle 算法将多个小包合并，减少了网络包数量")
	t.Logf("缺点：每个小包会有额外的缓冲延迟")
}

// 示例 3: 模拟交互式应用（使用 Nagle 会导致延迟）
// 这个场景展示 Nagle 算法在交互式应用中的问题
func TestTCPWithNagle_InteractiveApp(t *testing.T) {
	t.Log("=== 测试：交互式应用延迟（使用 Nagle 算法）===")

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

	// 使用 Nagle 算法
	tcpConn := conn.(*net.TCPConn)
	tcpConn.SetNoDelay(false)
	t.Log("✅ 使用 Nagle 算法")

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
	t.Logf("\n⚠️  问题：Nagle 算法会延迟单字符发送")
	t.Logf("  - 等待更多数据或 ACK 才发送")
	t.Logf("  - 导致交互式应用体验变差")
	t.Logf("  - 解决：禁用 Nagle（启用 TCP_NODELAY）")

	conn.Close()
	listener.Close()
	wg.Wait()
}
