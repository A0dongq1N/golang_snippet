package basetypesnippet

import (
	"strconv"
	"testing"
)

func TestInt32ToString(t *testing.T) {
	var a int32 = 2014
	// 方法1: 使用 strconv.FormatInt
	s1 := strconv.FormatInt(int64(a), 10)
	t.Logf("方法1 - strconv.FormatInt: %v", s1)

	// 方法2: 使用 strconv.Itoa (需要先转为int)
	s2 := strconv.Itoa(int(a))
	t.Logf("方法2 - strconv.Itoa: %v", s2)
}

func TestInt(t *testing.T) {
	a := 2014
	t.Logf("a: %v", strconv.Itoa(a))

}

func TestIntPointerAddressability(t *testing.T) {
	type test struct {
		a *int64
		b int64
	}

	val := int64(100)
	tt := test{
		a: &val,
		b: 100,
	}

	t.Logf("test: %v", *tt.a)
	t.Logf("test: %v", tt.b)
}
