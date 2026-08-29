package randomsnippet

import (
	"math/rand/v2"
	"sync"
	"testing"
)

// TestRandV2Basic 演示 v2 基础用法：无需 Seed，API 命名也有调整。
func TestRandV2Basic(t *testing.T) {
	// 包级函数自动播种，直接调用即可（v1 需要 rand.Seed 或 NewSource）
	t.Log("IntN(100) =", rand.IntN(100))       // v1: rand.Intn
	t.Log("Int64N(1000) =", rand.Int64N(1000)) // v1: rand.Int63n / Intn
	t.Log("Float64 =", rand.Float64())
	t.Log("Perm(5) =", rand.Perm(5))

	// 泛型 N：任意整数类型都能用，不必为 int32/int64 各写一套
	var n32 int32 = rand.N[int32](100)
	var n64 int64 = rand.N[int64](1000)
	t.Logf("N[int32](100)=%d N[int64](1000)=%d", n32, n64)
}

// TestRandV2Reproducible 需要可复现序列时，用独立 *Rand + 显式种子源。
func TestRandV2Reproducible(t *testing.T) {
	// PCG：速度快，适合模拟/压测；不适合安全场景
	r1 := rand.New(rand.NewPCG(42, 1024))
	r2 := rand.New(rand.NewPCG(42, 1024))

	seq1 := make([]int, 5)
	seq2 := make([]int, 5)
	for i := range seq1 {
		seq1[i] = r1.IntN(1000)
		seq2[i] = r2.IntN(1000)
	}

	t.Log("PCG seq1 =", seq1)
	t.Log("PCG seq2 =", seq2)
	if seq1[0] != seq2[0] {
		t.Fatalf("same seed should produce same sequence: %v vs %v", seq1, seq2)
	}
}

// TestRandV2ChaCha8 ChaCha8 比 PCG 更难预测，仍不是 crypto/rand。
func TestRandV2ChaCha8(t *testing.T) {
	var seed [32]byte
	copy(seed[:], []byte("golang_snippet_chacha8_seed!!"))

	r := rand.New(rand.NewChaCha8(seed))
	t.Log("ChaCha8 samples:", r.IntN(100), r.IntN(100), r.Float64())
}

// TestRandV2ConcurrentSafe 包级函数并发安全；*Rand 实例仍需每个 goroutine 独占。
func TestRandV2ConcurrentSafe(t *testing.T) {
	const workers = 50
	const perWorker = 200

	t.Run("top_level_safe", func(t *testing.T) {
		var wg sync.WaitGroup
		for range workers {
			wg.Add(1)
			go func() {
				defer wg.Done()
				for range perWorker {
					_ = rand.IntN(1000) // v2 包级函数可并发调用
				}
			}()
		}
		wg.Wait()
		t.Log("top-level rand.IntN concurrent call finished")
	})

	t.Run("instance_per_goroutine", func(t *testing.T) {
		var wg sync.WaitGroup
		for i := range workers {
			wg.Add(1)
			go func(id int) {
				defer wg.Done()
				// *Rand 不是并发安全的，和 v1 一样要各 goroutine 各持一份
				r := rand.New(rand.NewPCG(uint64(id), 1))
				for range perWorker {
					_ = r.IntN(1000)
				}
			}(i)
		}
		wg.Wait()
		t.Log("per-goroutine *Rand finished")
	})
}

// TestRandV2VsV1 对照 v1 常见迁移点（注释说明，不混用两个包）。
func TestRandV2VsV1(t *testing.T) {
	// v1                          -> v2
	// rand.Seed(x)                -> 不再需要；包级函数自动播种
	// rand.NewSource(x)           -> rand.NewPCG / rand.NewChaCha8
	// rand.Intn(n)                -> rand.IntN(n)
	// rand.Int63n(n)              -> rand.Int64N(n)
	// rand.New(src).Intn(n)       -> rand.New(src).IntN(n)

	t.Log("v2 top-level IntN:", rand.IntN(10))
}
