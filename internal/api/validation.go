package api

import (
	"fmt"
	"time"
)

const (
	maxOrders  = 22
	dateFormat = "2006-01-02"
)

// ValidateRequest validates the optimize request and returns validation errors.
func ValidateRequest(req OptimizeRequest) []ValidationError {
	var errors []ValidationError

	// Validate truck
	if req.Truck.ID == "" {
		errors = append(errors, ValidationError{
			Field:   "truck.id",
			Message: "truck.id is required",
		})
	}
	if req.Truck.MaxWeightLbs <= 0 {
		errors = append(errors, ValidationError{
			Field:   "truck.max_weight_lbs",
			Message: "truck.max_weight_lbs must be positive",
		})
	}
	if req.Truck.MaxVolumeCuft <= 0 {
		errors = append(errors, ValidationError{
			Field:   "truck.max_volume_cuft",
			Message: "truck.max_volume_cuft must be positive",
		})
	}

	// Validate orders array
	if len(req.Orders) == 0 {
		errors = append(errors, ValidationError{
			Field:   "orders",
			Message: "at least one order is required",
		})
		return errors // No point validating individual orders
	}

	if len(req.Orders) > maxOrders {
		errors = append(errors, ValidationError{
			Field:   "orders",
			Message: fmt.Sprintf("maximum %d orders allowed", maxOrders),
		})
		return errors // Return early for payload too large
	}

	// Validate each order
	for i, order := range req.Orders {
		prefix := fmt.Sprintf("orders[%d]", i)

		if order.ID == "" {
			errors = append(errors, ValidationError{
				Field:   prefix + ".id",
				Message: "order.id is required",
			})
		}
		if order.PayoutCents < 0 {
			errors = append(errors, ValidationError{
				Field:   prefix + ".payout_cents",
				Message: "order.payout_cents must be non-negative",
			})
		}
		if order.WeightLbs <= 0 {
			errors = append(errors, ValidationError{
				Field:   prefix + ".weight_lbs",
				Message: "order.weight_lbs must be positive",
			})
		}
		if order.VolumeCuft <= 0 {
			errors = append(errors, ValidationError{
				Field:   prefix + ".volume_cuft",
				Message: "order.volume_cuft must be positive",
			})
		}
		if order.Origin == "" {
			errors = append(errors, ValidationError{
				Field:   prefix + ".origin",
				Message: "order.origin is required",
			})
		}
		if order.Destination == "" {
			errors = append(errors, ValidationError{
				Field:   prefix + ".destination",
				Message: "order.destination is required",
			})
		}

		// Validate dates
		pickupDate, pickupErr := time.Parse(dateFormat, order.PickupDate)
		if pickupErr != nil {
			errors = append(errors, ValidationError{
				Field:   prefix + ".pickup_date",
				Message: "order.pickup_date must be valid date (YYYY-MM-DD)",
			})
		}

		deliveryDate, deliveryErr := time.Parse(dateFormat, order.DeliveryDate)
		if deliveryErr != nil {
			errors = append(errors, ValidationError{
				Field:   prefix + ".delivery_date",
				Message: "order.delivery_date must be valid date (YYYY-MM-DD)",
			})
		}

		// Check date ordering only if both dates are valid
		if pickupErr == nil && deliveryErr == nil {
			if deliveryDate.Before(pickupDate) {
				errors = append(errors, ValidationError{
					Field:   prefix + ".delivery_date",
					Message: "order.delivery_date must be >= pickup_date",
				})
			}
		}
	}

	return errors
}

// IsTooManyOrders returns true if the request has too many orders (for 413 response).
func IsTooManyOrders(req OptimizeRequest) bool {
	return len(req.Orders) > maxOrders
}
