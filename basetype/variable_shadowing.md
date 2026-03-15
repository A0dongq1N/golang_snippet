# Go 变量遮蔽（Variable Shadowing）知识点总结

## 概述

**变量遮蔽**是指在内层作用域中声明的变量与外层作用域的同名变量产生遮蔽关系，导致内层变量"覆盖"了外层变量的可见性。内层作用域内访问的是内层变量，而外层变量保持不变。

## 核心概念

### 短变量声明 `:=`

- `:=` 是 Go 的短变量声明语法，会根据当前作用域**创建新变量**
- 当内层作用域存在同名变量时，`:=` 会声明新变量并遮蔽外层变量，**而非**修改外层变量

### 作用域层级

```go
package 作用域
  └── 文件作用域
        └── 函数作用域
              └── 块作用域（if、for、switch、{} 等）
```

变量遮蔽通常发生在**块作用域**中遮蔽**函数作用域**或**外层块**的变量。

## 典型场景

### 1. if 块内的遮蔽

```go
a := 1
if condition {
    a := 2   // 新变量，遮蔽外层的 a
    // 此处 a = 2
}
// 此处 a 仍为 1（外层未被修改）
```

**预期修改外层变量时**：应使用赋值 `a = 2`，而非 `a := 2`。

### 2. for 循环内的遮蔽

```go
var err error
for _, item := range items {
    err := process(item)  // 遮蔽！每次循环都声明新的 err
    if err != nil {
        return err
    }
}
// 外层的 err 从未被赋值
```

**正确写法**：`err = process(item)`，或使用不同的变量名。

### 3. switch/case 内的遮蔽

```go
x := 1
switch x {
case 1:
    x := 100  // 遮蔽
    fmt.Println(x)  // 100
}
fmt.Println(x)  // 1
```

### 4. 多变量短声明时的遮蔽

```go
a, b := 1, 2
if true {
    a, c := 3, 4  // a 被遮蔽，b 不可见，c 是新变量
    // a=3, c=4
}
// a=1, b=2
```

只要 `:=` 左侧有**至少一个**新变量，就会发生声明；已有变量会被重新声明并遮蔽。

## 如何避免非预期的遮蔽

| 做法 | 说明 |
|------|------|
| 使用 `=` 赋值 | 修改已有变量时用 `=`，不要用 `:=` |
| 使用不同变量名 | 内层逻辑用新名字，避免与外层冲突 |
| 使用 go vet | 启用 `shadow` 检查：`go install golang.org/x/tools/go/analysis/passes/shadow/cmd/shadow` |
| 显式块作用域 | 有意隔离时用 `{}`，便于理解作用域 |

## 遮蔽检查工具

```bash
# 安装 shadow 检查
go install golang.org/x/tools/go/analysis/passes/shadow/cmd/shadow@latest

# 在项目目录执行
shadow ./...
```

## 相关测试用例

参见同目录下的 `varible_shadowing_test.go`：

```go
func TestVariableShadowing(t *testing.T) {
    a := 1
    isValid := 1
    if isValid == 1 {
        a := 2          // 遮蔽：if 块内新建 a
        t.Logf("a: %v", a)  // 输出 2
    }
    t.Logf("a: %v", a)  // 输出 1（外层 a 未变）
}
```

## 小结

- **遮蔽**：内层同名变量覆盖外层变量的可见性，外层变量值不变
- **根源**：`:=` 在块作用域中会声明新变量
- **区分**：`a := x` 创建/遮蔽，`a = x` 赋值修改
- **建议**：修改已有变量用 `=`，用工具做 shadow 检查，减少隐蔽 bug
