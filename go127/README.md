## Go 1.27：结构体字面量字段选择器

Go 1.27 起，结构体字面量的 key 可以是**字段选择器**，不再只能是顶层字段名。  
实际最常用的是：对**嵌入字段提升出来的字段**，直接写在外层字面量里。

### 1.26 及以前：三层套娃

```go
cfg := Config{
    AppName: "billing",
    DatabaseOpts: DatabaseOpts{
        MaxConns: 32,
        ServerOpts: ServerOpts{
            Host: "db.internal",
            Port: 5432,
        },
    },
}
```

### 1.27：拍平成一层

前提：中间层用**嵌入**（anonymous field），`Host` / `Port` / `MaxConns` 才会被提升到 `Config`：

```go
type ServerOpts struct {
    Host string
    Port int
}

type DatabaseOpts struct {
    ServerOpts
    MaxConns int
}

type Config struct {
    DatabaseOpts
    AppName string
}

cfg := Config{
    AppName:  "billing",
    MaxConns: 32,
    Host:     "db.internal",
    Port:     5432,
}
```

两种写法初始化结果相同，但 1.27 写法少了很多嵌套噪音。

### 注意

- 如果 `Database` 是**命名字段**（`Database DatabaseOpts`），不能写成 `Database.Host: "..."` 这种 key；仍需嵌套字面量，或改成嵌入。
- 示例文件带 `//go:build go1.27`，需要 Go 1.27+。

### 运行

```bash
go test -v ./go127
```
