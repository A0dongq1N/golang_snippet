package strconvsnippet

import (
	"fmt"
	"strconv"
	"testing"
)

func TestStrconv(t *testing.T) {
	//字符串变为浮点数
	f3, err := strconv.ParseFloat("3.1415926", 32)
	if err != nil {
		t.Fatal(err)
	}
	f4, err := strconv.ParseFloat("3.1415926", 64)
	if err != nil {
		t.Fatal(err)
	}
	fmt.Println(f3)
	fmt.Println(f4)

}
