package api

import (
	"testing"
)

func TestValidateRequest_ValidRequest(t *testing.T) {
	req := OptimizeRequest{
		Truck: TruckDTO{
			ID:            "truck-1",
			MaxWeightLbs:  44000,
			MaxVolumeCuft: 3000,
		},
		Orders: []OrderDTO{
			{
				ID:           "ord-1",
				PayoutCents:  250000,
				WeightLbs:    18000,
				VolumeCuft:   1200,
				Origin:       "Los Angeles, CA",
				Destination:  "Dallas, TX",
				PickupDate:   "2025-12-05",
				DeliveryDate: "2025-12-09",
				IsHazmat:     false,
			},
		},
	}

	errors := ValidateRequest(req)

	if len(errors) != 0 {
		t.Errorf("expected no validation errors, got %d: %v", len(errors), errors)
	}
}

func TestValidateRequest_MissingTruckID(t *testing.T) {
	req := OptimizeRequest{
		Truck: TruckDTO{
			ID:            "",
			MaxWeightLbs:  44000,
			MaxVolumeCuft: 3000,
		},
		Orders: []OrderDTO{
			{
				ID:           "ord-1",
				PayoutCents:  250000,
				WeightLbs:    18000,
				VolumeCuft:   1200,
				Origin:       "LA",
				Destination:  "Dallas",
				PickupDate:   "2025-12-05",
				DeliveryDate: "2025-12-09",
			},
		},
	}

	errors := ValidateRequest(req)

	if len(errors) != 1 {
		t.Errorf("expected 1 validation error, got %d", len(errors))
	}
	if errors[0].Field != "truck.id" {
		t.Errorf("expected error on truck.id, got %s", errors[0].Field)
	}
}

func TestValidateRequest_NegativeWeight(t *testing.T) {
	req := OptimizeRequest{
		Truck: TruckDTO{
			ID:            "truck-1",
			MaxWeightLbs:  -100,
			MaxVolumeCuft: 3000,
		},
		Orders: []OrderDTO{
			{
				ID:           "ord-1",
				PayoutCents:  250000,
				WeightLbs:    18000,
				VolumeCuft:   1200,
				Origin:       "LA",
				Destination:  "Dallas",
				PickupDate:   "2025-12-05",
				DeliveryDate: "2025-12-09",
			},
		},
	}

	errors := ValidateRequest(req)

	hasWeightError := false
	for _, e := range errors {
		if e.Field == "truck.max_weight_lbs" {
			hasWeightError = true
			break
		}
	}
	if !hasWeightError {
		t.Error("expected validation error on truck.max_weight_lbs")
	}
}

func TestValidateRequest_EmptyOrders(t *testing.T) {
	req := OptimizeRequest{
		Truck: TruckDTO{
			ID:            "truck-1",
			MaxWeightLbs:  44000,
			MaxVolumeCuft: 3000,
		},
		Orders: []OrderDTO{},
	}

	errors := ValidateRequest(req)

	if len(errors) != 1 {
		t.Errorf("expected 1 validation error, got %d", len(errors))
	}
	if errors[0].Field != "orders" {
		t.Errorf("expected error on orders, got %s", errors[0].Field)
	}
}

func TestValidateRequest_InvalidDateFormat(t *testing.T) {
	req := OptimizeRequest{
		Truck: TruckDTO{
			ID:            "truck-1",
			MaxWeightLbs:  44000,
			MaxVolumeCuft: 3000,
		},
		Orders: []OrderDTO{
			{
				ID:           "ord-1",
				PayoutCents:  250000,
				WeightLbs:    18000,
				VolumeCuft:   1200,
				Origin:       "LA",
				Destination:  "Dallas",
				PickupDate:   "12/05/2025", // Wrong format
				DeliveryDate: "2025-12-09",
			},
		},
	}

	errors := ValidateRequest(req)

	hasDateError := false
	for _, e := range errors {
		if e.Field == "orders[0].pickup_date" {
			hasDateError = true
			break
		}
	}
	if !hasDateError {
		t.Error("expected validation error on pickup_date format")
	}
}

func TestValidateRequest_DeliveryBeforePickup(t *testing.T) {
	req := OptimizeRequest{
		Truck: TruckDTO{
			ID:            "truck-1",
			MaxWeightLbs:  44000,
			MaxVolumeCuft: 3000,
		},
		Orders: []OrderDTO{
			{
				ID:           "ord-1",
				PayoutCents:  250000,
				WeightLbs:    18000,
				VolumeCuft:   1200,
				Origin:       "LA",
				Destination:  "Dallas",
				PickupDate:   "2025-12-10",
				DeliveryDate: "2025-12-05", // Before pickup
			},
		},
	}

	errors := ValidateRequest(req)

	hasDateOrderError := false
	for _, e := range errors {
		if e.Field == "orders[0].delivery_date" && e.Message == "order.delivery_date must be >= pickup_date" {
			hasDateOrderError = true
			break
		}
	}
	if !hasDateOrderError {
		t.Error("expected validation error on delivery_date ordering")
	}
}

func TestIsTooManyOrders(t *testing.T) {
	// Create 23 orders
	orders := make([]OrderDTO, 23)
	for i := 0; i < 23; i++ {
		orders[i] = OrderDTO{ID: "ord"}
	}

	req := OptimizeRequest{
		Truck:  TruckDTO{ID: "truck-1", MaxWeightLbs: 44000, MaxVolumeCuft: 3000},
		Orders: orders,
	}

	if !IsTooManyOrders(req) {
		t.Error("expected IsTooManyOrders to return true for 23 orders")
	}

	// 22 orders should be fine
	req.Orders = orders[:22]
	if IsTooManyOrders(req) {
		t.Error("expected IsTooManyOrders to return false for 22 orders")
	}
}
