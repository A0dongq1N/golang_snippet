package generic

import (
	"fmt"
	"testing"
)

// Identity 最简泛型函数：T 由调用处的实参推断。
//
// [T any] 就是泛型语法：
//   - T：类型参数（调用时被替换成 int、string 等具体类型）
//   - any：约束，表示 T 可以是任意类型（等价于 interface{}）
//
// 不用泛型时，常见两种写法：
//
//  1. 每种类型各写一份（类型安全，但要复制代码）
//     func IdentityInt(v int) int { return v }
//     func IdentityString(v string) string { return v }
//
//  2. 用空接口（一份代码，但丢掉静态类型，调用方还要断言）
//     func IdentityAny(v interface{}) interface{} { return v }
//     n := IdentityAny(42).(int)
//
// 泛型同时保住「一份实现」和「编译期类型」。
func Identity[T any](v T) T {
	return v
}

func TestGenericFunc(t *testing.T) {
	n := Identity(42)
	s := Identity("go")
	t.Logf("int=%d string=%s", n, s)

	// 无法推断时必须显式写类型实参
	var zeroInt = Zero[int]()
	t.Logf("Zero[int]=%d", zeroInt)
}

func Zero[T any]() T {
	var z T
	return z
}

// 泛型约束
// Number 用类型集约束可做加法的底层类型；~ 让 type MyInt int 也能用。
type Number interface {
	~int | ~int64 | ~float64
}

func Sum[T Number](xs []T) T {
	var total T
	for _, x := range xs {
		total += x
	}
	return total
}

type MyInt int

func TestConstraintTypeSet(t *testing.T) {
	t.Log("Sum int =", Sum([]int{1, 2, 3}))
	t.Log("Sum MyInt =", Sum([]MyInt{1, 2, 3}))
	t.Log("Sum float64 =", Sum([]float64{1.5, 2.5}))
}

// Keys 要求 K comparable，才能作为 map 的 key。
func Keys[K comparable, V any](m map[K]V) []K {
	out := make([]K, 0, len(m))
	for k := range m {
		out = append(out, k)
	}
	return out
}

func TestComparableConstraint(t *testing.T) {
	m := map[string]int{"a": 1, "b": 2}
	t.Log("keys =", Keys(m))
}

// Pair 泛型结构体；方法只能使用接收者上的类型参数。
type Pair[K comparable, V any] struct {
	Key   K
	Value V
}

func (p Pair[K, V]) String() string {
	return fmt.Sprintf("%v=%v", p.Key, p.Value)
}

func MapPair[K comparable, V, U any](p Pair[K, V], f func(V) U) Pair[K, U] {
	return Pair[K, U]{Key: p.Key, Value: f(p.Value)}
}

func TestGenericTypeAndMethod(t *testing.T) {
	p := Pair[string, int]{Key: "age", Value: 18}
	t.Log(p.String())

	mapped := MapPair(p, func(v int) string { return fmt.Sprintf("%d岁", v) })
	t.Log(mapped.String())
}

func Map[T, U any](in []T, f func(T) U) []U {
	out := make([]U, len(in))
	for i, v := range in {
		out[i] = f(v)
	}
	return out
}

func TestTypeInference(t *testing.T) {
	got := Map([]int{1, 2, 3}, func(n int) string {
		return fmt.Sprintf("#%d", n)
	})
	t.Log(got)
}

// Getter 展示：约束可以是“带方法的接口”，类型参数上可直接调这些方法。
type Getter[T any] interface {
	Get() T
}

type Box[T any] struct {
	v T
}

func (b Box[T]) Get() T { return b.v }

func Read[G Getter[T], T any](g G) T {
	return g.Get()
}

func TestGenericInterfaceConstraint(t *testing.T) {
	b := Box[string]{v: "hello"}
	t.Log(Read[Box[string], string](b))
	// 多数情况下也能推断：
	t.Log(Read(b))
}

func TestZeroValueOfTypeParam(t *testing.T) {
	t.Logf("zero string %q", Zero[string]())
	t.Logf("zero pointer %v", Zero[*int]())
	t.Logf("zero slice nil=%v", Zero[[]int]() == nil)
}
