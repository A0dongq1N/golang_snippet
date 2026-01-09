package main

import "fmt"

func main() {
	cha := make(chan int)
	chb := make(chan int)
	chc := make(chan int)

	go func() {
		for i := 0; i <= 100; {
			<-cha
			fmt.Printf("even,i=%d\n", i)
			if i >= 100 {
				chc <- i
				break
			}
			i = i + 2
			chb <- i
		}
	}()
	go func() {
		for k := 1; k <= 100; {
			<-chb
			fmt.Printf("odd,i=%d\n", k)
			if k >= 100 {
				break
			}
			k = k + 2
			cha <- k
		}
	}()
	cha <- 0
	<-chc
}
