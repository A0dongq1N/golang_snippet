package reflect_snippet

import (
	"reflect"
	"testing"
)

// 示例 1: 基本类型比较（原有示例）
func TestReflectDeepEqual_BasicTypes(t *testing.T) {
	var a int = 1
	var b int = 1
	var c interface{} = a
	var d interface{} = b

	t.Logf("直接比较: a == b: %v", reflect.DeepEqual(a, b))         // true
	t.Logf("interface 比较: c == d: %v", reflect.DeepEqual(c, d)) // true
	t.Logf("值与 interface: a == c: %v", reflect.DeepEqual(a, c)) // true

	// 不同类型
	var e int = 1
	var f int64 = 1
	t.Logf("不同类型: int vs int64: %v", reflect.DeepEqual(e, f)) // false
}

// 示例 2: 切片比较（最常用）
func TestReflectDeepEqual_Slices(t *testing.T) {
	t.Log("=== 切片比较 ===")

	// 相同的切片
	slice1 := []int{1, 2, 3}
	slice2 := []int{1, 2, 3}
	t.Logf("相同内容的切片: %v", reflect.DeepEqual(slice1, slice2)) // true

	// 不同顺序
	slice3 := []int{3, 2, 1}
	t.Logf("不同顺序的切片: %v", reflect.DeepEqual(slice1, slice3)) // false

	// nil vs 空切片
	var nilSlice []int
	emptySlice := []int{}
	t.Logf("nil vs 空切片: %v", reflect.DeepEqual(nilSlice, emptySlice)) // false ⚠️ 注意

	// 嵌套切片
	nested1 := [][]int{{1, 2}, {3, 4}}
	nested2 := [][]int{{1, 2}, {3, 4}}
	t.Logf("嵌套切片: %v", reflect.DeepEqual(nested1, nested2)) // true
}

// 示例 3: Map 比较（常用于测试）
func TestReflectDeepEqual_Maps(t *testing.T) {
	t.Log("=== Map 比较 ===")

	// 相同的 map
	map1 := map[string]int{"a": 1, "b": 2}
	map2 := map[string]int{"b": 2, "a": 1}                 // 顺序不同
	t.Logf("相同内容的 map: %v", reflect.DeepEqual(map1, map2)) // true（map 不关心顺序）

	// 不同的 map
	map3 := map[string]int{"a": 1, "b": 3}
	t.Logf("不同值的 map: %v", reflect.DeepEqual(map1, map3)) // false

	// nil vs 空 map
	var nilMap map[string]int
	emptyMap := map[string]int{}
	t.Logf("nil vs 空 map: %v", reflect.DeepEqual(nilMap, emptyMap)) // false ⚠️ 注意

	// 嵌套 map
	nested1 := map[string]map[string]int{
		"outer": {"inner": 1},
	}
	nested2 := map[string]map[string]int{
		"outer": {"inner": 1},
	}
	t.Logf("嵌套 map: %v", reflect.DeepEqual(nested1, nested2)) // true
}

// 示例 4: 结构体比较（单元测试常用）
func TestReflectDeepEqual_Structs(t *testing.T) {
	t.Log("=== 结构体比较 ===")

	type Person struct {
		Name string
		Age  int
	}

	// 相同的结构体
	p1 := Person{Name: "Alice", Age: 30}
	p2 := Person{Name: "Alice", Age: 30}
	t.Logf("相同的结构体: %v", reflect.DeepEqual(p1, p2)) // true

	// 不同的结构体
	p3 := Person{Name: "Bob", Age: 30}
	t.Logf("不同的结构体: %v", reflect.DeepEqual(p1, p3)) // false

	// 包含切片的结构体
	type Team struct {
		Name    string
		Members []string
	}

	t1 := Team{Name: "Dev", Members: []string{"Alice", "Bob"}}
	t2 := Team{Name: "Dev", Members: []string{"Alice", "Bob"}}
	t.Logf("包含切片的结构体: %v", reflect.DeepEqual(t1, t2)) // true

	// 私有字段也会比较
	type Secret struct {
		Public  string
		private string // 私有字段
	}

	s1 := Secret{Public: "hello", private: "world"}
	s2 := Secret{Public: "hello", private: "world"}
	t.Logf("包含私有字段: %v", reflect.DeepEqual(s1, s2)) // true
}

// 示例 5: 指针比较
func TestReflectDeepEqual_Pointers(t *testing.T) {
	t.Log("=== 指针比较 ===")

	// 指向相同值的不同指针
	a := 42
	b := 42
	ptrA := &a
	ptrB := &b
	t.Logf("不同指针，相同值: %v", reflect.DeepEqual(ptrA, ptrB)) // true（比较的是值）

	// 相同指针
	ptrC := ptrA
	t.Logf("相同指针: %v", reflect.DeepEqual(ptrA, ptrC)) // true

	// nil 指针
	var nilPtr *int
	t.Logf("两个 nil 指针: %v", reflect.DeepEqual(nilPtr, nilPtr)) // true

	// 循环引用
	type Node struct {
		Value int
		Next  *Node
	}

	node1 := &Node{Value: 1}
	node1.Next = node1 // 指向自己

	node2 := &Node{Value: 1}
	node2.Next = node2

	t.Logf("循环引用: %v", reflect.DeepEqual(node1, node2)) // true
}

// 示例 6: 数组 vs 切片
func TestReflectDeepEqual_ArraysVsSlices(t *testing.T) {
	t.Log("=== 数组 vs 切片 ===")

	// 数组比较
	arr1 := [3]int{1, 2, 3}
	arr2 := [3]int{1, 2, 3}
	t.Logf("相同的数组: %v", reflect.DeepEqual(arr1, arr2)) // true

	// 数组 vs 切片（类型不同）
	slice := []int{1, 2, 3}
	t.Logf("数组 vs 切片: %v", reflect.DeepEqual(arr1, slice)) // false ⚠️ 类型不同
}

// 示例 7: 接口比较
func TestReflectDeepEqual_Interfaces(t *testing.T) {
	t.Log("=== 接口比较 ===")

	var i1 interface{} = []int{1, 2, 3}
	var i2 interface{} = []int{1, 2, 3}
	t.Logf("接口包含切片: %v", reflect.DeepEqual(i1, i2)) // true

	var i3 interface{} = map[string]int{"a": 1}
	var i4 interface{} = map[string]int{"a": 1}
	t.Logf("接口包含 map: %v", reflect.DeepEqual(i3, i4)) // true

	// nil 接口
	var nilInterface interface{}
	t.Logf("两个 nil 接口: %v", reflect.DeepEqual(nilInterface, nilInterface)) // true
}

// 示例 8: 实际应用 - 测试函数返回值
func TestReflectDeepEqual_RealWorld(t *testing.T) {
	t.Log("=== 实际应用示例 ===")

	// 模拟一个返回复杂数据结构的函数
	type Response struct {
		Code    int
		Message string
		Data    map[string]interface{}
	}

	getResponse := func() Response {
		return Response{
			Code:    200,
			Message: "success",
			Data: map[string]interface{}{
				"users": []string{"Alice", "Bob"},
				"count": 2,
			},
		}
	}

	// 期望的结果
	expected := Response{
		Code:    200,
		Message: "success",
		Data: map[string]interface{}{
			"users": []string{"Alice", "Bob"},
			"count": 2,
		},
	}

	// 实际结果
	actual := getResponse()

	// 使用 DeepEqual 比较
	if !reflect.DeepEqual(expected, actual) {
		t.Errorf("结果不匹配\n期望: %+v\n实际: %+v", expected, actual)
	} else {
		t.Log("✅ 测试通过：结果完全匹配")
	}
}

// 示例 9: 常见陷阱
func TestReflectDeepEqual_Pitfalls(t *testing.T) {
	t.Log("=== 常见陷阱 ===")

	// 陷阱 1: nil vs 空切片
	var nilSlice []int
	emptySlice := []int{}
	t.Logf("陷阱 1 - nil vs 空切片: %v", reflect.DeepEqual(nilSlice, emptySlice)) // false

	// 陷阱 2: nil vs 空 map
	var nilMap map[string]int
	emptyMap := map[string]int{}
	t.Logf("陷阱 2 - nil vs 空 map: %v", reflect.DeepEqual(nilMap, emptyMap)) // false

	// 陷阱 3: 函数不能比较
	func1 := func() {}
	func2 := func() {}
	t.Logf("陷阱 3 - 函数不能比较: %v", reflect.DeepEqual(func1, func2)) // false
	// 函数比较时的源码
	// case Func:
	// if v1.IsNil() && v2.IsNil() {
	//     return true
	// }
	// // Can't do better than this:
	// return false  // 直接返回 false，不会 panic

	// 陷阱 4: channel 比较的是引用
	ch1 := make(chan int)
	ch2 := make(chan int)
	t.Logf("陷阱 4 - 不同 channel: %v", reflect.DeepEqual(ch1, ch2)) // false

	ch3 := ch1
	t.Logf("陷阱 4 - 相同 channel: %v", reflect.DeepEqual(ch1, ch3)) // true

	ch4 := make(chan int, 2)
	ch4 <- 1
	ch4 <- 2
	ch5 := make(chan int, 2)
	ch5 <- 1
	ch5 <- 2
	t.Logf("陷阱 5 - 不同 channel: %v", reflect.DeepEqual(ch4, ch5)) // false
}

// 示例 10: DeepEqual 的比较规则详解
func TestReflectDeepEqual_ComparisonRules(t *testing.T) {
	t.Log("=== DeepEqual 比较规则详解 ===")

	// 规则 1: 类型必须完全相同
	t.Log("\n【规则 1: 类型必须相同】")
	var a int = 10
	var b int64 = 10
	t.Logf("int(10) vs int64(10): %v", reflect.DeepEqual(a, b)) // false ⚠️ 类型不同

	var c float64 = 10.0
	t.Logf("int(10) vs float64(10.0): %v", reflect.DeepEqual(a, c)) // false

	// 规则 2: 切片和数组是不同类型
	t.Log("\n【规则 2: 切片 vs 数组】")
	arr := [3]int{1, 2, 3}
	slice := []int{1, 2, 3}
	t.Logf("数组[3]int vs 切片[]int: %v", reflect.DeepEqual(arr, slice)) // false ⚠️

	// 规则 3: nil 和零值不相等
	t.Log("\n【规则 3: nil vs 零值】")
	var nilSlice []int
	emptySlice := []int{}
	t.Logf("nil切片 vs 空切片: %v", reflect.DeepEqual(nilSlice, emptySlice)) // false ⚠️

	var nilMap map[string]int
	emptyMap := map[string]int{}
	t.Logf("nil map vs 空map: %v", reflect.DeepEqual(nilMap, emptyMap)) // false ⚠️

	var nilPtr *int
	zero := new(int)                                               // 指向 0 的指针
	t.Logf("nil指针 vs 指向0的指针: %v", reflect.DeepEqual(nilPtr, zero)) // false ⚠️

	// 规则 4: 指针比较的是指向的值，不是地址
	t.Log("\n【规则 4: 指针比较】")
	x := 42
	y := 42
	px := &x
	py := &y
	t.Logf("不同地址，相同值: %v", reflect.DeepEqual(px, py)) // true ✅ 比较值
	t.Logf("地址是否相同: %v", px == py)                    // false（地址不同）

	// 规则 5: 结构体所有字段必须相等（包括私有字段）
	t.Log("\n【规则 5: 结构体比较】")
	type Person struct {
		Name string
		age  int // 私有字段
	}
	p1 := Person{Name: "Alice", age: 30}
	p2 := Person{Name: "Alice", age: 30}
	p3 := Person{Name: "Alice", age: 31}            // 私有字段不同
	t.Logf("所有字段相同: %v", reflect.DeepEqual(p1, p2)) // true
	t.Logf("私有字段不同: %v", reflect.DeepEqual(p1, p3)) // false ⚠️

	// 规则 6: 切片元素顺序必须相同
	t.Log("\n【规则 6: 切片顺序】")
	s1 := []int{1, 2, 3}
	s2 := []int{3, 2, 1}
	t.Logf("不同顺序: %v", reflect.DeepEqual(s1, s2)) // false ⚠️

	// 规则 7: Map 不关心顺序（因为 map 本身无序）
	t.Log("\n【规则 7: Map 顺序】")
	m1 := map[string]int{"a": 1, "b": 2, "c": 3}
	m2 := map[string]int{"c": 3, "a": 1, "b": 2}
	t.Logf("不同插入顺序: %v", reflect.DeepEqual(m1, m2)) // true ✅

	// 规则 8: 循环引用可以正确处理
	t.Log("\n【规则 8: 循环引用】")
	type Node struct {
		Value int
		Next  *Node
	}
	n1 := &Node{Value: 1}
	n1.Next = n1 // 指向自己

	n2 := &Node{Value: 1}
	n2.Next = n2
	t.Logf("循环引用: %v", reflect.DeepEqual(n1, n2)) // true ✅

	// 规则 9: Channel 比较的是引用
	t.Log("\n【规则 9: Channel 比较】")
	ch1 := make(chan int)
	ch2 := make(chan int)
	ch3 := ch1
	t.Logf("不同 channel: %v", reflect.DeepEqual(ch1, ch2)) // false
	t.Logf("相同 channel: %v", reflect.DeepEqual(ch1, ch3)) // true

	// 规则 10: 接口包装的值会被解包比较
	t.Log("\n【规则 10: 接口比较】")
	var i1 interface{} = 42
	var i2 interface{} = 42
	var i3 interface{} = int64(42)
	t.Logf("接口包装相同类型: %v", reflect.DeepEqual(i1, i2)) // true
	t.Logf("接口包装不同类型: %v", reflect.DeepEqual(i1, i3)) // false ⚠️
}

// 示例 11: 特殊情况和边界条件
func TestReflectDeepEqual_EdgeCases(t *testing.T) {
	t.Log("=== 特殊情况 ===")

	// 边界 1: 两个 nil
	t.Log("\n【边界 1: 两个 nil】")
	var nil1 []int
	var nil2 []int
	t.Logf("两个 nil 切片: %v", reflect.DeepEqual(nil1, nil2)) // true

	var nilMap1 map[string]int
	var nilMap2 map[string]int
	t.Logf("两个 nil map: %v", reflect.DeepEqual(nilMap1, nilMap2)) // true

	// 边界 2: 空结构体
	t.Log("\n【边界 2: 空结构体】")
	type Empty struct{}
	e1 := Empty{}
	e2 := Empty{}
	t.Logf("空结构体: %v", reflect.DeepEqual(e1, e2)) // true

	// 边界 3: 嵌套的 nil
	t.Log("\n【边界 3: 嵌套的 nil】")
	var nested1 [][]int
	nested2 := [][]int{}
	t.Logf("nil vs 空嵌套切片: %v", reflect.DeepEqual(nested1, nested2)) // false

	nested3 := [][]int{nil, nil}
	nested4 := [][]int{nil, nil}
	t.Logf("包含 nil 的切片: %v", reflect.DeepEqual(nested3, nested4)) // true

	// 边界 4: 不同长度
	t.Log("\n【边界 4: 不同长度】")
	s1 := []int{1, 2, 3}
	s2 := []int{1, 2}
	t.Logf("不同长度的切片: %v", reflect.DeepEqual(s1, s2)) // false

	// 边界 5: 字符串
	t.Log("\n【边界 5: 字符串】")
	str1 := "hello"
	str2 := "hello"
	str3 := "Hello"
	t.Logf("相同字符串: %v", reflect.DeepEqual(str1, str2)) // true
	t.Logf("大小写不同: %v", reflect.DeepEqual(str1, str3)) // false

	// 边界 6: 字节切片 vs 字符串
	t.Log("\n【边界 6: 字节切片 vs 字符串】")
	bytes := []byte("hello")
	str := "hello"
	t.Logf("[]byte vs string: %v", reflect.DeepEqual(bytes, str)) // false ⚠️ 类型不同

	// 边界 7: 复数
	t.Log("\n【边界 7: 复数】")
	c1 := complex(1, 2)
	c2 := complex(1, 2)
	t.Logf("相同复数: %v", reflect.DeepEqual(c1, c2)) // true
}

// 示例 13: 实际对比 - DeepEqual vs ==
func TestReflectDeepEqual_VsOperator(t *testing.T) {
	t.Log("=== DeepEqual vs == 运算符 ===")

	// 场景 1: 切片（== 不能用）
	t.Log("\n【场景 1: 切片】")
	s1 := []int{1, 2, 3}
	s2 := []int{1, 2, 3}
	// s1 == s2  // 编译错误：slice can only be compared to nil
	t.Logf("DeepEqual 可以比较切片: %v", reflect.DeepEqual(s1, s2))

	// 场景 2: Map（== 不能用）
	t.Log("\n【场景 2: Map】")
	m1 := map[string]int{"a": 1}
	m2 := map[string]int{"a": 1}
	// m1 == m2  // 编译错误：map can only be compared to nil
	t.Logf("DeepEqual 可以比较 map: %v", reflect.DeepEqual(m1, m2))

	// 场景 3: 结构体（== 可以用，但有限制）
	t.Log("\n【场景 3: 结构体】")
	type Simple struct {
		A int
		B string
	}
	simple1 := Simple{A: 1, B: "hello"}
	simple2 := Simple{A: 1, B: "hello"}
	t.Logf("== 运算符: %v", simple1 == simple2)                     // true
	t.Logf("DeepEqual: %v", reflect.DeepEqual(simple1, simple2)) // true

	// 但如果结构体包含切片，== 就不能用了
	type Complex struct {
		A int
		B []int
	}
	complex1 := Complex{A: 1, B: []int{1, 2}}
	complex2 := Complex{A: 1, B: []int{1, 2}}
	// complex1 == complex2  // 编译错误：struct containing []int cannot be compared
	t.Logf("包含切片的结构体，只能用 DeepEqual: %v", reflect.DeepEqual(complex1, complex2))

	// 场景 4: 指针（== 比较地址，DeepEqual 比较值）
	t.Log("\n【场景 4: 指针】")
	x := 42
	y := 42
	px := &x
	py := &y
	t.Logf("== 比较地址: %v", px == py)                        // false（地址不同）
	t.Logf("DeepEqual 比较值: %v", reflect.DeepEqual(px, py)) // true（值相同）
}

// 示例 14: 性能考虑
func BenchmarkDeepEqual(b *testing.B) {
	slice1 := []int{1, 2, 3, 4, 5}
	slice2 := []int{1, 2, 3, 4, 5}

	b.Run("DeepEqual", func(b *testing.B) {
		for i := 0; i < b.N; i++ {
			reflect.DeepEqual(slice1, slice2)
		}
	})

	// 对比：手动比较
	b.Run("ManualCompare", func(b *testing.B) {
		for i := 0; i < b.N; i++ {
			if len(slice1) != len(slice2) {
				continue
			}
			equal := true
			for j := range slice1 {
				if slice1[j] != slice2[j] {
					equal = false
					break
				}
			}
			_ = equal
		}
	})
}
