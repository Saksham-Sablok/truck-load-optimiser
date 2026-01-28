package optimizer

import (
	"testing"

	"github.com/smartload/load-optimizer/internal/domain"
)

func TestGroupOrdersByCompatibility(t *testing.T) {
	orders := []domain.Order{
		{ID: "1", Origin: "LA", Destination: "Dallas", IsHazmat: false},
		{ID: "2", Origin: "LA", Destination: "Dallas", IsHazmat: false},
		{ID: "3", Origin: "LA", Destination: "Dallas", IsHazmat: true},
		{ID: "4", Origin: "LA", Destination: "Houston", IsHazmat: false},
	}

	groups := GroupOrdersByCompatibility(orders)

	// Should have 3 groups: LA|Dallas|N, LA|Dallas|H, LA|Houston|N
	if len(groups) != 3 {
		t.Errorf("expected 3 groups, got %d", len(groups))
	}

	// LA|Dallas non-hazmat should have 2 orders
	laDallasN := groups["LA|Dallas|N"]
	if len(laDallasN) != 2 {
		t.Errorf("expected 2 orders in LA|Dallas|N, got %d", len(laDallasN))
	}
}

func TestFitsInTruck(t *testing.T) {
	truck := domain.Truck{
		ID:            "truck-1",
		MaxWeightLbs:  40000,
		MaxVolumeCuft: 3000,
	}

	tests := []struct {
		name     string
		orders   []domain.Order
		expected bool
	}{
		{
			name:     "empty orders",
			orders:   []domain.Order{},
			expected: true,
		},
		{
			name: "fits",
			orders: []domain.Order{
				{WeightLbs: 20000, VolumeCuft: 1500},
				{WeightLbs: 10000, VolumeCuft: 500},
			},
			expected: true,
		},
		{
			name: "exceeds weight",
			orders: []domain.Order{
				{WeightLbs: 25000, VolumeCuft: 1000},
				{WeightLbs: 20000, VolumeCuft: 1000},
			},
			expected: false,
		},
		{
			name: "exceeds volume",
			orders: []domain.Order{
				{WeightLbs: 10000, VolumeCuft: 2000},
				{WeightLbs: 10000, VolumeCuft: 1500},
			},
			expected: false,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			result := FitsInTruck(truck, tt.orders)
			if result != tt.expected {
				t.Errorf("expected %v, got %v", tt.expected, result)
			}
		})
	}
}

func TestFilterFittingOrders(t *testing.T) {
	truck := domain.Truck{
		MaxWeightLbs:  30000,
		MaxVolumeCuft: 2000,
	}

	orders := []domain.Order{
		{ID: "1", WeightLbs: 20000, VolumeCuft: 1000}, // fits
		{ID: "2", WeightLbs: 35000, VolumeCuft: 1000}, // too heavy
		{ID: "3", WeightLbs: 10000, VolumeCuft: 2500}, // too large
		{ID: "4", WeightLbs: 15000, VolumeCuft: 800},  // fits
	}

	result := FilterFittingOrders(truck, orders)

	if len(result) != 2 {
		t.Errorf("expected 2 fitting orders, got %d", len(result))
	}

	if result[0].ID != "1" || result[1].ID != "4" {
		t.Errorf("unexpected order IDs: %s, %s", result[0].ID, result[1].ID)
	}
}
