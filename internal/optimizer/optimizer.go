package optimizer

import (
	"github.com/smartload/load-optimizer/internal/domain"
)

// Optimizer performs load optimization using bitmask DP.
type Optimizer struct{}

// New creates a new Optimizer instance.
func New() *Optimizer {
	return &Optimizer{}
}

// Optimize finds the optimal combination of orders that maximizes payout
// while respecting truck capacity and compatibility constraints.
func (o *Optimizer) Optimize(truck domain.Truck, orders []domain.Order) domain.OptimizationResult {
	if len(orders) == 0 {
		return domain.OptimizationResult{
			TruckID:                  truck.ID,
			SelectedOrders:           []domain.Order{},
			TotalPayoutCents:         0,
			TotalWeightLbs:           0,
			TotalVolumeCuft:          0,
			UtilizationWeightPercent: 0,
			UtilizationVolumePercent: 0,
		}
	}

	// Group orders by compatibility (lane + hazmat status)
	groups := GroupOrdersByCompatibility(orders)

	var bestResult domain.OptimizationResult
	bestResult.TruckID = truck.ID
	bestResult.SelectedOrders = []domain.Order{}

	// Optimize each group separately and pick the best
	for _, groupOrders := range groups {
		// Filter out orders that individually don't fit
		fittingOrders := FilterFittingOrders(truck, groupOrders)
		if len(fittingOrders) == 0 {
			continue
		}

		result := o.optimizeGroup(truck, fittingOrders)
		if result.TotalPayoutCents > bestResult.TotalPayoutCents {
			bestResult = result
		}
	}

	// Calculate utilization percentages
	if truck.MaxWeightLbs > 0 {
		bestResult.UtilizationWeightPercent = float64(bestResult.TotalWeightLbs) / float64(truck.MaxWeightLbs) * 100
	}
	if truck.MaxVolumeCuft > 0 {
		bestResult.UtilizationVolumePercent = float64(bestResult.TotalVolumeCuft) / float64(truck.MaxVolumeCuft) * 100
	}

	return bestResult
}

// optimizeGroup finds the optimal subset of orders within a compatible group.
// Uses bitmask enumeration for up to 22 orders.
func (o *Optimizer) optimizeGroup(truck domain.Truck, orders []domain.Order) domain.OptimizationResult {
	n := len(orders)
	if n == 0 {
		return domain.OptimizationResult{
			TruckID:        truck.ID,
			SelectedOrders: []domain.Order{},
		}
	}

	// For n orders, enumerate all 2^n subsets
	numSubsets := 1 << n

	var bestPayout int64 = 0
	var bestMask int = 0

	for mask := 1; mask < numSubsets; mask++ {
		var totalWeight, totalVolume, totalPayout int64

		// Calculate totals for this subset
		for i := 0; i < n; i++ {
			if mask&(1<<i) != 0 {
				totalWeight += orders[i].WeightLbs
				totalVolume += orders[i].VolumeCuft
				totalPayout += orders[i].PayoutCents
			}
		}

		// Check capacity constraints
		if totalWeight > truck.MaxWeightLbs || totalVolume > truck.MaxVolumeCuft {
			continue
		}

		// Update best if this subset has higher payout
		if totalPayout > bestPayout {
			bestPayout = totalPayout
			bestMask = mask
		}
	}

	// Build result from best mask
	selectedOrders := make([]domain.Order, 0)
	var totalWeight, totalVolume int64

	for i := 0; i < n; i++ {
		if bestMask&(1<<i) != 0 {
			selectedOrders = append(selectedOrders, orders[i])
			totalWeight += orders[i].WeightLbs
			totalVolume += orders[i].VolumeCuft
		}
	}

	return domain.OptimizationResult{
		TruckID:          truck.ID,
		SelectedOrders:   selectedOrders,
		TotalPayoutCents: bestPayout,
		TotalWeightLbs:   totalWeight,
		TotalVolumeCuft:  totalVolume,
	}
}
