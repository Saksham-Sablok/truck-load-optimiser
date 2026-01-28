package api

import (
	"encoding/json"
	"net/http"
	"time"

	"github.com/smartload/load-optimizer/internal/domain"
	"github.com/smartload/load-optimizer/internal/optimizer"
)

// Handler handles HTTP requests for the load optimizer API.
type Handler struct {
	optimizer *optimizer.Optimizer
}

// NewHandler creates a new API handler.
func NewHandler(opt *optimizer.Optimizer) *Handler {
	return &Handler{optimizer: opt}
}

// Optimize handles POST /api/v1/load-optimizer/optimize
func (h *Handler) Optimize(w http.ResponseWriter, r *http.Request) {
	// Parse request body
	var req OptimizeRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		writeError(w, http.StatusBadRequest, "invalid JSON", nil)
		return
	}

	// Check for too many orders (413)
	if IsTooManyOrders(req) {
		writeError(w, http.StatusRequestEntityTooLarge, "maximum 22 orders allowed", nil)
		return
	}

	// Validate request (400)
	if validationErrors := ValidateRequest(req); len(validationErrors) > 0 {
		writeError(w, http.StatusBadRequest, "validation failed", validationErrors)
		return
	}

	// Convert DTOs to domain models
	truck := domain.Truck{
		ID:            req.Truck.ID,
		MaxWeightLbs:  req.Truck.MaxWeightLbs,
		MaxVolumeCuft: req.Truck.MaxVolumeCuft,
	}

	orders := make([]domain.Order, len(req.Orders))
	for i, o := range req.Orders {
		pickupDate, _ := time.Parse("2006-01-02", o.PickupDate)
		deliveryDate, _ := time.Parse("2006-01-02", o.DeliveryDate)

		orders[i] = domain.Order{
			ID:           o.ID,
			PayoutCents:  o.PayoutCents,
			WeightLbs:    o.WeightLbs,
			VolumeCuft:   o.VolumeCuft,
			Origin:       o.Origin,
			Destination:  o.Destination,
			PickupDate:   pickupDate,
			DeliveryDate: deliveryDate,
			IsHazmat:     o.IsHazmat,
		}
	}

	// Run optimization
	result := h.optimizer.Optimize(truck, orders)

	// Build response
	response := OptimizeResponse{
		TruckID:                  result.TruckID,
		SelectedOrderIDs:         result.SelectedOrderIDs(),
		TotalPayoutCents:         result.TotalPayoutCents,
		TotalWeightLbs:           result.TotalWeightLbs,
		TotalVolumeCuft:          result.TotalVolumeCuft,
		UtilizationWeightPercent: round2(result.UtilizationWeightPercent),
		UtilizationVolumePercent: round2(result.UtilizationVolumePercent),
	}

	writeJSON(w, http.StatusOK, response)
}

// HealthCheck handles GET /healthz
func (h *Handler) HealthCheck(w http.ResponseWriter, r *http.Request) {
	writeJSON(w, http.StatusOK, HealthResponse{Status: "healthy"})
}

// writeJSON writes a JSON response with the given status code.
func writeJSON(w http.ResponseWriter, status int, data interface{}) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	json.NewEncoder(w).Encode(data)
}

// writeError writes an error response.
func writeError(w http.ResponseWriter, status int, message string, details []ValidationError) {
	resp := ErrorResponse{
		Error:   message,
		Details: details,
	}
	writeJSON(w, status, resp)
}

// round2 rounds a float to 2 decimal places.
func round2(f float64) float64 {
	return float64(int(f*100+0.5)) / 100
}
