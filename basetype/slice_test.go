package basetypesnippet

import "testing"

func TestSliceIndex(t *testing.T) {
	slice := []int{1, 2, 3, 4, 5}
	index := 2
	value := slice[index]
	t.Logf("value: %d", value)

	// golang不支持负数索引
	// index = -1
	// value = slice[index]
	// t.Logf("value: %d", value)

	index = len(slice) - 1
	value = slice[index]
	t.Logf("value: %d", value)

}
