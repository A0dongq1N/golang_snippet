# HTTP Keep-Alive 连接复用问题与解决方案

## 问题背景

在使用 HTTP Keep-Alive（长连接）时，Client 端可能会遇到以下场景：

1. Client 从连接池中取出一个空闲连接
2. 准备发送请求时，Server 端刚好关闭了这个连接（因为超时或其他原因）
3. Client 的请求失败，可能收到 `EOF`、`connection reset by peer` 等错误

这是一个典型的 **竞态条件（Race Condition）**，在物理上无法完全避免，但可以通过工程手段来解决。

## 为什么会发生？

### 时间线示例

```
时间轴:
t0: Client 和 Server 建立连接
t1: 请求完成，连接进入空闲状态
t2: ...（空闲时间）
t3: Server 端判断连接空闲超时，发送 FIN 包
t4: FIN 包在网络中传输（需要几十毫秒）
t5: Client 从连接池取出此连接，准备发送请求（此时 Client 还不知道 Server 已关闭）
t6: Client 发送请求
t7: Client 收到 FIN 包，或 Server 返回 RST
t8: 请求失败
```

### 核心原因

- **网络延迟**：Server 发送的 FIN 包需要时间才能到达 Client
- **配置不当**：Client 的 `IdleConnTimeout` > Server 的 `IdleTimeout`
- **并发竞争**：多个 goroutine 同时从连接池取连接

## 示例代码

### 1. 模拟问题发生

见 `http_keepalive_race_test.go`：

- **TestHTTPKeepAliveRaceCondition**: 使用 POST 请求模拟连接复用时 Server 关闭连接的场景
  - 能够稳定复现 EOF 错误（50% 失败率）
  - 展示了 POST 请求在连接关闭时不会自动重试的特性
  - 模拟真实生产环境中的竞态条件

运行测试：
```bash
cd /data/workspace/github/golang_snippet/http
go test -v -run TestHTTPKeepAliveRaceCondition
```

### 2. 解决方案

见 `http_keepalive_solution_test.go`，包含 5 种解决方案：

#### 方案 1: 合理配置 IdleConnTimeout（最推荐）⭐

**原则：Client 的 IdleConnTimeout < Server 的 IdleTimeout**

```go
client := &http.Client{
    Transport: &http.Transport{
        IdleConnTimeout: 30 * time.Second, // 必须小于 Server 的超时时间
    },
}
```

**示例：**
- 如果 Server 设置了 60 秒超时，Client 应设置 50 秒或更短
- 这样 Client 会主动清理过期连接，而不是等 Server 来踢

**测试：** `TestHTTPKeepAliveSolution_IdleTimeout`

#### 方案 2: 应用层重试机制

针对 POST 等非幂等请求，或 Body 是流的情况，Go 的自动重试可能不生效，需要应用层自己处理。

```go
func doRequestWithRetry(method, url string, body []byte, maxRetries int) (*http.Response, error) {
    for attempt := 0; attempt <= maxRetries; attempt++ {
        req, _ := http.NewRequest(method, url, bytes.NewReader(body))
        resp, err := client.Do(req)
        
        if err != nil && isRetriableError(err) && attempt < maxRetries {
            time.Sleep(100 * time.Millisecond)
            continue
        }
        return resp, err
    }
    return nil, errors.New("max retries exceeded")
}
```

**测试：** `TestHTTPKeepAliveSolution_ManualRetry`

#### 方案 3: 使用 HTTP/2

HTTP/2 支持多路复用，一个连接可以处理多个并发请求，大大减少了连接管理的复杂性。

```go
client := &http.Client{
    Transport: &http.Transport{
        ForceAttemptHTTP2: true,
    },
}
```

**测试：** `TestHTTPKeepAliveSolution_HTTP2`

#### 方案 4: 禁用 Keep-Alive（不推荐）

仅适用于请求频率低、对延迟不敏感的场景。

```go
// 方式 1: Transport 级别
transport := &http.Transport{
    DisableKeepAlives: true,
}

// 方式 2: Request 级别
req.Close = true
```

**缺点：** 每次请求都需要 TCP 三次握手，增加延迟。

**测试：** `TestHTTPKeepAliveSolution_DisableKeepAlive`

#### 方案 5: 综合最佳实践（生产推荐）⭐

结合多种策略的生产级配置：

```go
transport := &http.Transport{
    // 连接池配置
    MaxIdleConns:        100,
    MaxIdleConnsPerHost: 10,
    MaxConnsPerHost:     100,
    IdleConnTimeout:     30 * time.Second, // 小于 Server 端
    
    // 超时配置
    TLSHandshakeTimeout:   10 * time.Second,
    ResponseHeaderTimeout: 10 * time.Second,
    ExpectContinueTimeout: 1 * time.Second,
    
    // 启用 HTTP/2
    ForceAttemptHTTP2: true,
}

client := &http.Client{
    Transport: transport,
    Timeout:   30 * time.Second, // 整个请求的总超时
}
```

**测试：** `TestHTTPKeepAliveSolution_BestPractice`

## Go 标准库的自动重试

Go 的 `net/http` 包内置了一些自动重试逻辑：

### 会自动重试的情况

1. **GET/HEAD 等幂等请求**
2. **请求还没发出去就发现连接断了**
3. **连接是复用的（Reused: true）且发生了特定错误**

### 不会自动重试的情况

1. **POST/PUT 等非幂等请求（Body 是流）**
2. **请求已经部分发送**
3. **无法重置 Request Body**

## 常见错误类型

| 错误信息 | 含义 | 是否可重试 |
|---------|------|----------|
| `EOF` | 连接被对方关闭 | ✅ 是 |
| `connection reset by peer` | 连接被对方重置（RST） | ✅ 是 |
| `broken pipe` | 向已关闭的连接写数据 | ✅ 是 |
| `use of closed network connection` | 使用了已关闭的连接 | ✅ 是 |
| `context deadline exceeded` | 请求超时 | ❌ 否 |

## 运行所有测试

```bash
# 运行所有测试
cd /data/workspace/github/golang_snippet/http
go test -v

# 运行特定测试
go test -v -run TestHTTPKeepAliveRace
go test -v -run TestHTTPKeepAliveSolution

# 查看更详细的日志
go test -v -run TestHTTPKeepAliveSolution_IdleTimeout
```

## 总结

### 核心要点

1. ✅ **HTTP Keep-Alive 竞态条件无法物理避免**，但可以工程解决
2. ✅ **最佳实践：IdleConnTimeout < Server IdleTimeout**
3. ✅ **Go 的 http.Client 会自动重试 GET 请求**
4. ✅ **对于 POST 请求，建议应用层添加重试逻辑**
5. ✅ **使用 HTTP/2 可以减少连接管理复杂性**

### 生产环境建议

1. **配置合理的超时时间**（Client < Server）
2. **监控连接池状态**（空闲连接数、活跃连接数）
3. **记录重试日志**（分析重试频率和原因）
4. **使用 HTTP/2**（如果 Server 支持）
5. **对关键请求添加重试逻辑**（特别是非幂等操作）

## 参考资料

- [Go net/http 源码](https://github.com/golang/go/blob/master/src/net/http/transport.go)
- [HTTP Keep-Alive RFC](https://datatracker.ietf.org/doc/html/rfc2616#section-8.1)
- [HTTP/2 RFC](https://datatracker.ietf.org/doc/html/rfc7540)
