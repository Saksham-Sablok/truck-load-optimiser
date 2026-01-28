package domain

import "time"

// Truck represents a carrier truck with capacity constraints.
type Truck struct {
	ID            string
	MaxWeightLbs  int64
	MaxVolumeCuft int64
}

// Order represents a shipment order that can be loaded onto a truck.
type Order struct {
	ID           string
	PayoutCents  int64 // Always int64, never float
	WeightLbs    int64
	VolumeCuft   int64
	Origin       string
	Destination  string
	PickupDate   time.Time
	DeliveryDate time.Time
	IsHazmat     bool
}

// LaneKey returns a unique key for the order's lane (origin -> destination).
func (o Order) LaneKey() string {
	return o.Origin + "|" + o.Destination
}

// OptimizationResult contains the result of the load optimization.
type OptimizationResult struct {
	TruckID                  string
	SelectedOrders           []Order
	TotalPayoutCents         int64
	TotalWeightLbs           int64
	TotalVolumeCuft          int64
	UtilizationWeightPercent float64
	UtilizationVolumePercent float64
}

// SelectedOrderIDs returns just the IDs of selected orders.
func (r OptimizationResult) SelectedOrderIDs() []string {
	ids := make([]string, len(r.SelectedOrders))
	for i, o := range r.SelectedOrders {
		ids[i] = o.ID
	}
	return ids
}
