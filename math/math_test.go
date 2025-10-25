package mathsnippet

import (
	"math"
	"testing"
)

func TestMathRound(t *testing.T) {
	var r float64
	r = math.Round(4.32)
	t.Logf("r: %v", r) //4

	r = math.Round(4.52)
	t.Logf("r: %v", r) //5

	r = math.Round(4.62)
	t.Logf("r: %v", r) //5
}

func TestMathCeil(t *testing.T) {
	//向上取整
	t.Log(math.Ceil(4.12)) //5
	// 向下取整
	t.Log(math.Floor(4.32)) //4
	t.Log(math.Ceil(4.52))  //5
	t.Log(math.Floor(4.52)) //4
	t.Log(math.Ceil(4.62))  //5
	t.Log(math.Floor(4.62)) //4
}

func TestMathModf(t *testing.T) {
	//返回x的整数部分和小数部分
	//整数部分
	t.Log(math.Modf(4.1200)) //4 0.12
	//小数部分
	t.Log(math.Modf(4.52)) //4 0.52
	t.Log(math.Modf(4.62)) //4 0.62
}
