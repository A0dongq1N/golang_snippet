## Go 1.27 标准库 `uuid`

Go 1.27 在标准库新增 [`uuid`](https://pkg.go.dev/uuid) 包（RFC 9562），随机部分使用 `crypto/rand`。

> 仓库根目录的 [`uuid/`](/uuid) 演示的是第三方库 `github.com/google/uuid`；本目录演示**标准库**用法。

### 生成

```go
import "uuid"

id := uuid.New()    // 当前等价于 NewV4()
v4 := uuid.NewV4()  // 122 位随机
v7 := uuid.NewV7()  // 高 48 位为毫秒时间戳，可排序
```

### 解析

支持多种格式（大小写不敏感）：

```go
u, err := uuid.Parse("f81d4fae-7dec-11d0-a765-00a0c91e6bf6")
u = uuid.MustParse("{f81d4fae-7dec-11d0-a765-00a0c91e6bf6}")
```

### 比较与排序

```go
if a.Compare(b) < 0 { /* a 排在 b 前 */ }

nilID := uuid.Nil()
maxID := uuid.Max()
```

`NewV7()` 生成的 UUID 在正常情况下按创建时间递增，适合数据库主键。

### JSON

`uuid.UUID` 实现了 `encoding.TextMarshaler` / `TextUnmarshaler`，可直接嵌入结构体：

```go
type User struct {
    ID   uuid.UUID `json:"id"`
    Name string    `json:"name"`
}
```

### 与 `github.com/google/uuid` 选型

| | 标准库 `uuid` | `google/uuid` |
|--|--|--|
| 引入方式 | Go 1.27+ 内置 | `go get` 第三方 |
| v4 / v7 | 支持 | 支持 |
| 生态与扩展 | 精简 | 更成熟、周边更多 |
| 适用 | 新项目、少依赖 | 老项目、已有依赖 |

### 运行

需要 Go 1.27+（文件带 `//go:build go1.27`）：

```bash
go test -v ./go127/uuid
```
