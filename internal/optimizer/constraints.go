package optimizer

import (
	"github.com/smartload/load-optimizer/internal/domain"
)

// groupKey creates a unique key for grouping compatible orders.
// Orders are grouped by lane (origin|destination) and hazmat status.
func groupKey(o domain.Order) string {
	hazmat := "N"
	if o.IsHazmat {
		hazmat = "H"
	}
	return o.LaneKey() + "|" + hazmat
}

// GroupOrdersByCompatibility groups orders by lane and hazmat status.
// Only orders in the same group can potentially be combined.
func GroupOrdersByCompatibility(orders []domain.Order) map[string][]domain.Order {
	groups := make(map[string][]domain.Order)
	for _, o := range orders {
		key := groupKey(o)
		groups[key] = append(groups[key], o)
	}
	return groups
}

// FitsInTruck checks if the total weight and volume of orders fits in the truck.
func FitsInTruck(truck domain.Truck, orders []domain.Order) bool {
	var totalWeight, totalVolume int64
	for _, o := range orders {
		totalWeight += o.WeightLbs
		totalVolume += o.VolumeCuft
	}
	return totalWeight <= truck.MaxWeightLbs && totalVolume <= truck.MaxVolumeCuft
}

// OrderFitsInTruck checks if a single order can fit in the truck.
func OrderFitsInTruck(truck domain.Truck, order domain.Order) bool {
	return order.WeightLbs <= truck.MaxWeightLbs && order.VolumeCuft <= truck.MaxVolumeCuft
}

// FilterFittingOrders removes orders that individually exceed truck capacity.
func FilterFittingOrders(truck domain.Truck, orders []domain.Order) []domain.Order {
	result := make([]domain.Order, 0, len(orders))
	for _, o := range orders {
		if OrderFitsInTruck(truck, o) {
			result = append(result, o)
		}
	}
	return result
}
