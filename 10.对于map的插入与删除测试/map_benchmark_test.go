package mapbenchmark

import (
	"flag"
	"math/rand"
	"testing"
)

var (
	benchmarkN = flag.Int("map_n", 100_000, "number of random insert/delete operations in each benchmark iteration")
	benchmarkM = flag.Int("map_m", 10_000, "largest possible positive key (keys are in [1, m])")
)

type operation struct {
	key    int
	insert bool
}

// makeOperations returns a deterministic mixed workload, so the two benchmarks
// always perform exactly the same insert/delete sequence.
func makeOperations(n, m int) []operation {
	if n < 1 {
		panic("map_n must be greater than zero")
	}
	if m < 1 {
		panic("map_m must be greater than zero")
	}

	rng := rand.New(rand.NewSource(1))
	ops := make([]operation, n)
	for i := range ops {
		ops[i] = operation{
			key:    rng.Intn(m) + 1,
			insert: rng.Intn(2) == 0,
		}
	}
	return ops
}

func BenchmarkMapPrepopulatedBool(b *testing.B) {
	ops := makeOperations(*benchmarkN, *benchmarkM)

	// Setup is intentionally outside the timed region: this benchmark measures
	// updates after every possible key has already been allocated in the map.
	b.StopTimer()
	values := make(map[int]bool, *benchmarkM)
	for key := 1; key <= *benchmarkM; key++ {
		values[key] = false
	}
	b.StartTimer()

	b.ReportAllocs()
	for i := 0; i < b.N; i++ {
		for _, op := range ops {
			values[op.key] = op.insert
		}
	}
}

func BenchmarkMapInsertDelete(b *testing.B) {
	ops := makeOperations(*benchmarkN, *benchmarkM)
	// No capacity hint: this represents a map that grows naturally as keys are
	// inserted, rather than reserving storage for every possible key up front.
	values := make(map[int]bool)

	b.ReportAllocs()
	for i := 0; i < b.N; i++ {
		for _, op := range ops {
			if op.insert {
				values[op.key] = true
			} else {
				delete(values, op.key)
			}
		}
	}
}

func TestBenchmarkConfiguration(t *testing.T) {
	if *benchmarkN < 1 || *benchmarkM < 1 {
		t.Fatalf("invalid benchmark configuration: map_n=%d, map_m=%d; both must be greater than zero", *benchmarkN, *benchmarkM)
	}
	if got := len(makeOperations(*benchmarkN, *benchmarkM)); got != *benchmarkN {
		t.Fatalf("operation count = %d, want %d", got, *benchmarkN)
	}
}
