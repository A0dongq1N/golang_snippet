package leetcodesnippet

import (
	"fmt"
	"sort"
	"testing"
)

func Test(t *testing.T) {
	nums := []int{5, 100, 2, 20, 200, 7, 100, 2, 7, 20}
	result := largestNumber2(nums)
	t.Log(result)
}

func largestNumber2(nums []int) string {
	sort.SliceStable(nums, func(i, j int) bool {
		a, b := nums[i], nums[j]
		sa, sb := fmt.Sprintf("%d%d", a, b), fmt.Sprintf("%d%d", b, a)
		return sa > sb
	})
	var result string
	for _, v := range nums {
		result += fmt.Sprintf("%d", v)
	}
	return result
}
