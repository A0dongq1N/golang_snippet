## Go 泛型（Generics）知识库

Go 1.18 起支持类型参数（Type Parameters）。本目录用可运行测试演示核心语法、约束和常见陷阱。

### 基本概念

泛型让函数/类型在**编译期**对多种类型复用同一套算法，同时保留静态类型检查。

```go
func Identity[T any] (v T) T {
    return v
}

n := Identity[int] (42)    // 显式指定类型实参（] 与 ( 之间留空格，避免 Markdown 误解析为链接）
s := Identity("hello")     // 多数情况下可类型推断
```

- `T` 是类型参数，`any` 是约束（这里等价于 `interface{}`）
- 调用时传入的具体类型叫类型实参
- 编译器为每种用到的类型实参做实例化（instantiation）

### 类型约束（Constraint）

约束是一个接口：类型实参必须实现该接口（更准确说：必须属于该接口的类型集）。

| 约束 | 含义 | 典型场景 |
|------|------|----------|
| `any` | 任意类型 | 容器、恒等函数 |
| `comparable` | 可用 `==` / `!=` | map key、去重 |
| 自定义接口 | 方法 + 类型集 | 数值运算、有序比较 |
| `~T` | 底层类型是 `T` 的命名类型 | `type MyInt int` 也能用 |

```go
type Number interface {
    ~int | ~int64 | ~float64
}

func Sum[T Number] (xs []T) T {
    var total T
    for _, x := range xs {
        total += x
    }
    return total
}
```

**类型集（type set）要点：**

- `interface { M() }`：所有实现了 `M()` 的类型
- `interface { int | string }`：只能是 `int` 或 `string`
- `~int`：包括 `int` 以及 `type MyInt int`
- 联合（union）里的类型必须两两没有重叠的方法集冲突

### 泛型类型

```go
type Pair[K comparable, V any] struct {
    Key   K
    Value V
}

p := Pair[string, int]{Key: "age", Value: 18}
```

- 结构体、接口、函数类型都可以带类型参数
- 方法可以复用接收者上已有的类型参数（Go 1.18）
- Go 1.27 起方法也能自己再声明类型参数

```go
func (p Pair[K, V]) Get() V { return p.Value }

// 1.18～1.26：额外类型参数写成包级函数
func MapPair[K comparable, V, U any] (p Pair[K, V], f func(V) U) Pair[K, U]

// 1.27：也可以写成方法
// func (p Pair[K, V]) Map[U any] (f func(V) U) Pair[K, U]
```

### 类型推断

编译器根据实参推断类型参数；返回值类型有时也能辅助推断。

```go
func Map[T, U any] (in []T, f func(T) U) []U { /* ... */ }

Map([]int{1, 2}, func(n int) string { return fmt.Sprint(n) })
// T=int, U=string，无需手写 Map[int, string]
```

推断失败时必须显式写类型实参，例如没有实参可推断的 `Make[T any] () T`。

### 泛型 vs 接口

| | 泛型 | 接口 |
|--|------|------|
| 决议时机 | 编译期 | 运行期 |
| 性能 | 接近具体类型，无装箱 | 可能装箱、间接调用 |
| 能做的运算 | 约束允许的运算（如 `+`、`<`） | 只能调接口方法 |
| 典型用途 | 容器、算法、数值 | 多态行为、依赖倒置 |

需要“不同实现、运行时切换”用接口；需要“同一算法、多种数据类型、保留具体类型”用泛型。

### 常见陷阱

1. **方法自带类型参数是 Go 1.27 才有的**；此前只能写包级泛型函数（见上文）。
2. **`comparable` 不含 slice/map/func**，它们不能做 map key。
3. **接口值作 `comparable` 类型实参**：接口本身 comparable，但运行时若动态类型不可比较会 panic。
4. **类型参数上不能取方法集之外的操作**：`T any` 不能 `+`、不能对 `T` 做字段访问（除非约束里写了结构，Go 目前也不支持在约束里写字段）。
5. **匿名结构体字段/未导出方法** 在跨包约束时需注意可见性。
6. **不要用 `any` 硬套所有场景**：约束越精确，编译器能帮你拦住越多错误。

### 运行示例

```bash
cd generic
go test -v
go test -v -run TestGenericFunc
```

后续泛型相关知识点请补充到本文档，并在 `generic_test.go` 中加对应可运行用例。
