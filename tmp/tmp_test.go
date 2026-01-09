package tmp

import (
	"sync"
	"testing"
)

func TestTmp(t *testing.T) {
	var wg sync.WaitGroup

	for i := 0; i < 10; i++ {
		wg.Add(1)
		go func(i int) {
			defer wg.Done()
			t.Log(i)
		}(i)
	}
	wg.Wait()
}
