package main

import (
	"fmt"
	"os"
)

func main() {
	executable, err := os.Executable()
	if err != nil {
		panic(err)
	}
	fmt.Println(executable)
}
