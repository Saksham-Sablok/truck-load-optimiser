package api

// OptimizeRequest is the input for the optimize endpoint.
type OptimizeRequest struct {
	Truck  TruckDTO   `json:"truck"`
	Orders []OrderDTO `json:"orders"`
}

// TruckDTO represents truck data in API requests.
type TruckDTO struct {
	ID            string `json:"id"`
	MaxWeightLbs  int64  `json:"max_weight_lbs"`
	MaxVolumeCuft int64  `json:"max_volume_cuft"`
}

// OrderDTO represents order data in API requests.
type OrderDTO struct {
	ID           string `json:"id"`
	PayoutCents  int64  `json:"payout_cents"`
	WeightLbs    int64  `json:"weight_lbs"`
	VolumeCuft   int64  `json:"volume_cuft"`
	Origin       string `json:"origin"`
	Destination  string `json:"destination"`
	PickupDate   string `json:"pickup_date"`
	DeliveryDate string `json:"delivery_date"`
	IsHazmat     bool   `json:"is_hazmat"`
}
