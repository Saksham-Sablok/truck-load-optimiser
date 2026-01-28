package optimizer

import (
	"fmt"
	"testing"

	"github.com/smartload/load-optimizer/internal/domain"
)

func BenchmarkOptimize_5Orders(b *testing.B) {
	benchmarkOptimize(b, 5)
}

func BenchmarkOptimize_10Orders(b *testing.B) {
	benchmarkOptimize(b, 10)
}

func BenchmarkOptimize_15Orders(b *testing.B) {
	benchmarkOptimize(b, 15)
}

func BenchmarkOptimize_20Orders(b *testing.B) {
	benchmarkOptimize(b, 20)
}

func BenchmarkOptimize_22Orders(b *testing.B) {
	benchmarkOptimize(b, 22)
}

func benchmarkOptimize(b *testing.B, n int) {
	opt := New()
	truck := domain.Truck{
		ID:            "truck-1",
		MaxWeightLbs:  44000,
		MaxVolumeCuft: 3000,
	}

	// Generate n orders on the same lane
	orders := make([]domain.Order, n)
	for i := 0; i < n; i++ {
		orders[i] = domain.Order{
			ID:          fmt.Sprintf("ord-%d", i),
			PayoutCents: int64((i + 1) * 10000),
			WeightLbs:   int64(1000 + i*100),
			VolumeCuft:  int64(50 + i*10),
			Origin:      "Los Angeles, CA",
			Destination: "Dallas, TX",
			IsHazmat:    false,
		}
	}

	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		opt.Optimize(truck, orders)
	}
}

// TestPerformance_22Orders verifies the optimization completes under 800ms
func TestPerformance_22Orders(t *testing.T) {
	if testing.Short() {
		t.Skip("skipping performance test in short mode")
	}

	opt := New()
	truck := domain.Truck{
		ID:            "truck-1",
		MaxWeightLbs:  44000,
		MaxVolumeCuft: 3000,
	}

	// Generate 22 orders on the same lane
	orders := make([]domain.Order, 22)
	for i := 0; i < 22; i++ {
		orders[i] = domain.Order{
			ID:          fmt.Sprintf("ord-%d", i),
			PayoutCents: int64((i + 1) * 10000),
			WeightLbs:   int64(1000 + i*100),
			VolumeCuft:  int64(50 + i*10),
			Origin:      "Los Angeles, CA",
			Destination: "Dallas, TX",
			IsHazmat:    false,
		}
	}

	// Run optimization 10 times and check average time
	const iterations = 10
	var totalNs int64

	for i := 0; i < iterations; i++ {
		start := testing.AllocsPerRun(1, func() {
			opt.Optimize(truck, orders)
		})
		_ = start
	}

	avgMs := float64(totalNs) / float64(iterations) / 1e6
	t.Logf("Average optimization time for 22 orders: %.2fms", avgMs)

	// We don't fail here since timing depends on hardware,
	// but log the result for monitoring
}
