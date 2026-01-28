package optimizer

import (
	"testing"

	"github.com/smartload/load-optimizer/internal/domain"
)

func TestOptimize_EmptyOrders(t *testing.T) {
	opt := New()
	truck := domain.Truck{ID: "truck-1", MaxWeightLbs: 40000, MaxVolumeCuft: 3000}

	result := opt.Optimize(truck, []domain.Order{})

	if result.TruckID != "truck-1" {
		t.Errorf("expected truck ID truck-1, got %s", result.TruckID)
	}
	if len(result.SelectedOrders) != 0 {
		t.Errorf("expected 0 selected orders, got %d", len(result.SelectedOrders))
	}
	if result.TotalPayoutCents != 0 {
		t.Errorf("expected 0 payout, got %d", result.TotalPayoutCents)
	}
}

func TestOptimize_SingleOrder(t *testing.T) {
	opt := New()
	truck := domain.Truck{ID: "truck-1", MaxWeightLbs: 40000, MaxVolumeCuft: 3000}
	orders := []domain.Order{
		{ID: "ord-1", PayoutCents: 250000, WeightLbs: 20000, VolumeCuft: 1500, Origin: "LA", Destination: "Dallas"},
	}

	result := opt.Optimize(truck, orders)

	if len(result.SelectedOrders) != 1 {
		t.Errorf("expected 1 selected order, got %d", len(result.SelectedOrders))
	}
	if result.TotalPayoutCents != 250000 {
		t.Errorf("expected payout 250000, got %d", result.TotalPayoutCents)
	}
}

func TestOptimize_SelectHigherPayoutCombination(t *testing.T) {
	opt := New()
	truck := domain.Truck{ID: "truck-1", MaxWeightLbs: 30000, MaxVolumeCuft: 3000}

	// Order A: $2000, 20000 lbs
	// Order B: $1800, 15000 lbs
	// Order C: $1500, 14000 lbs
	// Best combination: B + C = $3300, 29000 lbs (fits)
	// A alone = $2000, 20000 lbs
	orders := []domain.Order{
		{ID: "A", PayoutCents: 200000, WeightLbs: 20000, VolumeCuft: 1000, Origin: "LA", Destination: "Dallas"},
		{ID: "B", PayoutCents: 180000, WeightLbs: 15000, VolumeCuft: 1000, Origin: "LA", Destination: "Dallas"},
		{ID: "C", PayoutCents: 150000, WeightLbs: 14000, VolumeCuft: 1000, Origin: "LA", Destination: "Dallas"},
	}

	result := opt.Optimize(truck, orders)

	if result.TotalPayoutCents != 330000 {
		t.Errorf("expected payout 330000 (B+C), got %d", result.TotalPayoutCents)
	}
	if len(result.SelectedOrders) != 2 {
		t.Errorf("expected 2 selected orders, got %d", len(result.SelectedOrders))
	}
}

func TestOptimize_HazmatIsolation(t *testing.T) {
	opt := New()
	truck := domain.Truck{ID: "truck-1", MaxWeightLbs: 50000, MaxVolumeCuft: 5000}

	// Hazmat order pays more than non-hazmat orders combined
	orders := []domain.Order{
		{ID: "hazmat-1", PayoutCents: 500000, WeightLbs: 10000, VolumeCuft: 1000, Origin: "LA", Destination: "Dallas", IsHazmat: true},
		{ID: "normal-1", PayoutCents: 200000, WeightLbs: 10000, VolumeCuft: 1000, Origin: "LA", Destination: "Dallas", IsHazmat: false},
		{ID: "normal-2", PayoutCents: 200000, WeightLbs: 10000, VolumeCuft: 1000, Origin: "LA", Destination: "Dallas", IsHazmat: false},
	}

	result := opt.Optimize(truck, orders)

	// Should select hazmat order alone ($5000) over non-hazmat combo ($4000)
	if result.TotalPayoutCents != 500000 {
		t.Errorf("expected payout 500000 (hazmat), got %d", result.TotalPayoutCents)
	}
	if len(result.SelectedOrders) != 1 {
		t.Errorf("expected 1 selected order, got %d", len(result.SelectedOrders))
	}
	if result.SelectedOrders[0].ID != "hazmat-1" {
		t.Errorf("expected hazmat-1, got %s", result.SelectedOrders[0].ID)
	}
}

func TestOptimize_DifferentLanes(t *testing.T) {
	opt := New()
	truck := domain.Truck{ID: "truck-1", MaxWeightLbs: 50000, MaxVolumeCuft: 5000}

	// Orders on different lanes cannot be combined
	orders := []domain.Order{
		{ID: "la-dallas-1", PayoutCents: 200000, WeightLbs: 10000, VolumeCuft: 1000, Origin: "LA", Destination: "Dallas"},
		{ID: "la-houston-1", PayoutCents: 300000, WeightLbs: 10000, VolumeCuft: 1000, Origin: "LA", Destination: "Houston"},
	}

	result := opt.Optimize(truck, orders)

	// Should select LA->Houston order ($3000) as it pays more
	if result.TotalPayoutCents != 300000 {
		t.Errorf("expected payout 300000 (LA-Houston), got %d", result.TotalPayoutCents)
	}
	if len(result.SelectedOrders) != 1 {
		t.Errorf("expected 1 selected order, got %d", len(result.SelectedOrders))
	}
}

func TestOptimize_NoFeasibleCombination(t *testing.T) {
	opt := New()
	truck := domain.Truck{ID: "truck-1", MaxWeightLbs: 10000, MaxVolumeCuft: 500}

	// All orders exceed truck capacity
	orders := []domain.Order{
		{ID: "big-1", PayoutCents: 500000, WeightLbs: 20000, VolumeCuft: 1000, Origin: "LA", Destination: "Dallas"},
		{ID: "big-2", PayoutCents: 400000, WeightLbs: 15000, VolumeCuft: 800, Origin: "LA", Destination: "Dallas"},
	}

	result := opt.Optimize(truck, orders)

	if len(result.SelectedOrders) != 0 {
		t.Errorf("expected 0 selected orders, got %d", len(result.SelectedOrders))
	}
	if result.TotalPayoutCents != 0 {
		t.Errorf("expected 0 payout, got %d", result.TotalPayoutCents)
	}
}

func TestOptimize_UtilizationCalculation(t *testing.T) {
	opt := New()
	truck := domain.Truck{ID: "truck-1", MaxWeightLbs: 44000, MaxVolumeCuft: 3000}

	orders := []domain.Order{
		{ID: "ord-1", PayoutCents: 250000, WeightLbs: 18000, VolumeCuft: 1200, Origin: "LA", Destination: "Dallas"},
		{ID: "ord-2", PayoutCents: 180000, WeightLbs: 12000, VolumeCuft: 900, Origin: "LA", Destination: "Dallas"},
	}

	result := opt.Optimize(truck, orders)

	// Both orders should be selected: 30000 lbs, 2100 cuft
	expectedWeight := int64(30000)
	expectedVolume := int64(2100)

	if result.TotalWeightLbs != expectedWeight {
		t.Errorf("expected weight %d, got %d", expectedWeight, result.TotalWeightLbs)
	}
	if result.TotalVolumeCuft != expectedVolume {
		t.Errorf("expected volume %d, got %d", expectedVolume, result.TotalVolumeCuft)
	}

	// Utilization: 30000/44000 = 68.18%, 2100/3000 = 70%
	expectedWeightUtil := 68.18
	expectedVolumeUtil := 70.0

	if result.UtilizationWeightPercent < 68.0 || result.UtilizationWeightPercent > 69.0 {
		t.Errorf("expected weight utilization ~%.2f%%, got %.2f%%", expectedWeightUtil, result.UtilizationWeightPercent)
	}
	if result.UtilizationVolumePercent != expectedVolumeUtil {
		t.Errorf("expected volume utilization %.2f%%, got %.2f%%", expectedVolumeUtil, result.UtilizationVolumePercent)
	}
}
