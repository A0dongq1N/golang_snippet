package string

import (
	"fmt"
	"testing"
	"time"
)

func test(str *string) int {

	return len(*str)
}
func test2(str string) int {

	return len(str)
}

func TestCompare(t *testing.T) {
	str := "abcdgjsiogjerhodsifjtudfmjadskdospfiorejtgdfkhkhijdsuyfuirnfclkvjkhiiddusyfuewndsodsdsafdfsyfuewndsodsdsafdfsyfuewndsodsdsafdfsyfuewndsodsdsafdfsyfuewndsodsdsafdfsyfuewndsodsdsafdfsyfuewndsodsdsafdfsyfuewndsodsdsafdfsyfuewndsodsdsafdfsyfuewndsodsdsafdfsyfuewndsodsdsafdf"

	var res int
	time1 := time.Now().UnixNano() / int64(time.Millisecond)
	for i := 0; i < 1000000000; i++ {
		res += test2(str)
	}
	time2 := time.Now().UnixNano() / int64(time.Millisecond)

	for i := 0; i < 1000000000; i++ {
		res += test(&str)
	}
	time3 := time.Now().UnixNano() / int64(time.Millisecond)
	fmt.Println("res:", res)
	fmt.Println("milliseconds:,", time2-time1)
	fmt.Println("milliseconds,", time3-time2)
}
