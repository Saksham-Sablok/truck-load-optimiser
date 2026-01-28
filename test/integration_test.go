package test

import (
	"bytes"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/smartload/load-optimizer/internal/api"
	"github.com/smartload/load-optimizer/internal/middleware"
	"github.com/smartload/load-optimizer/internal/optimizer"
)

func setupServer() http.Handler {
	opt := optimizer.New()
	handler := api.NewHandler(opt)

	mux := http.NewServeMux()
	mux.HandleFunc("POST /api/v1/load-optimizer/optimize", handler.Optimize)
	mux.HandleFunc("GET /healthz", handler.HealthCheck)

	var h http.Handler = mux
	h = middleware.Recovery(h)
	h = middleware.Logging(h)

	return h
}

func TestIntegration_FullOptimization(t *testing.T) {
	server := setupServer()

	reqBody := api.OptimizeRequest{
		Truck: api.TruckDTO{
			ID:            "truck-123",
			MaxWeightLbs:  44000,
			MaxVolumeCuft: 3000,
		},
		Orders: []api.OrderDTO{
			{
				ID:           "ord-001",
				PayoutCents:  250000,
				WeightLbs:    18000,
				VolumeCuft:   1200,
				Origin:       "Los Angeles, CA",
				Destination:  "Dallas, TX",
				PickupDate:   "2025-12-05",
				DeliveryDate: "2025-12-09",
				IsHazmat:     false,
			},
			{
				ID:           "ord-002",
				PayoutCents:  180000,
				WeightLbs:    12000,
				VolumeCuft:   900,
				Origin:       "Los Angeles, CA",
				Destination:  "Dallas, TX",
				PickupDate:   "2025-12-04",
				DeliveryDate: "2025-12-10",
				IsHazmat:     false,
			},
			{
				ID:           "ord-003",
				PayoutCents:  320000,
				WeightLbs:    30000,
				VolumeCuft:   1800,
				Origin:       "Los Angeles, CA",
				Destination:  "Dallas, TX",
				PickupDate:   "2025-12-06",
				DeliveryDate: "2025-12-08",
				IsHazmat:     true,
			},
		},
	}

	body, _ := json.Marshal(reqBody)
	req := httptest.NewRequest("POST", "/api/v1/load-optimizer/optimize", bytes.NewBuffer(body))
	req.Header.Set("Content-Type", "application/json")

	rr := httptest.NewRecorder()
	server.ServeHTTP(rr, req)

	if rr.Code != http.StatusOK {
		t.Fatalf("expected status 200, got %d: %s", rr.Code, rr.Body.String())
	}

	var resp api.OptimizeResponse
	if err := json.Unmarshal(rr.Body.Bytes(), &resp); err != nil {
		t.Fatalf("failed to parse response: %v", err)
	}

	// Expected: ord-001 + ord-002 (non-hazmat) = $4300 total
	// vs ord-003 (hazmat) = $3200
	// Both non-hazmat orders fit: 30000 lbs, 2100 cuft
	if resp.TotalPayoutCents != 430000 {
		t.Errorf("expected payout 430000, got %d", resp.TotalPayoutCents)
	}
	if len(resp.SelectedOrderIDs) != 2 {
		t.Errorf("expected 2 selected orders, got %d", len(resp.SelectedOrderIDs))
	}
}

func TestIntegration_HazmatIsolation(t *testing.T) {
	server := setupServer()

	reqBody := api.OptimizeRequest{
		Truck: api.TruckDTO{
			ID:            "truck-123",
			MaxWeightLbs:  50000,
			MaxVolumeCuft: 5000,
		},
		Orders: []api.OrderDTO{
			{
				ID:           "hazmat-1",
				PayoutCents:  500000,
				WeightLbs:    10000,
				VolumeCuft:   1000,
				Origin:       "LA",
				Destination:  "Dallas",
				PickupDate:   "2025-12-05",
				DeliveryDate: "2025-12-09",
				IsHazmat:     true,
			},
			{
				ID:           "normal-1",
				PayoutCents:  200000,
				WeightLbs:    10000,
				VolumeCuft:   1000,
				Origin:       "LA",
				Destination:  "Dallas",
				PickupDate:   "2025-12-05",
				DeliveryDate: "2025-12-09",
				IsHazmat:     false,
			},
			{
				ID:           "normal-2",
				PayoutCents:  200000,
				WeightLbs:    10000,
				VolumeCuft:   1000,
				Origin:       "LA",
				Destination:  "Dallas",
				PickupDate:   "2025-12-05",
				DeliveryDate: "2025-12-09",
				IsHazmat:     false,
			},
		},
	}

	body, _ := json.Marshal(reqBody)
	req := httptest.NewRequest("POST", "/api/v1/load-optimizer/optimize", bytes.NewBuffer(body))
	req.Header.Set("Content-Type", "application/json")

	rr := httptest.NewRecorder()
	server.ServeHTTP(rr, req)

	if rr.Code != http.StatusOK {
		t.Fatalf("expected status 200, got %d", rr.Code)
	}

	var resp api.OptimizeResponse
	json.Unmarshal(rr.Body.Bytes(), &resp)

	// Hazmat order pays $5000, non-hazmat combo pays $4000
	// Hazmat should win
	if resp.TotalPayoutCents != 500000 {
		t.Errorf("expected payout 500000 (hazmat), got %d", resp.TotalPayoutCents)
	}
	if len(resp.SelectedOrderIDs) != 1 {
		t.Errorf("expected 1 selected order, got %d", len(resp.SelectedOrderIDs))
	}
}

func TestIntegration_HealthCheck(t *testing.T) {
	server := setupServer()

	req := httptest.NewRequest("GET", "/healthz", nil)
	rr := httptest.NewRecorder()
	server.ServeHTTP(rr, req)

	if rr.Code != http.StatusOK {
		t.Errorf("expected status 200, got %d", rr.Code)
	}
}

func TestIntegration_EmptyOrders(t *testing.T) {
	server := setupServer()

	reqBody := api.OptimizeRequest{
		Truck: api.TruckDTO{
			ID:            "truck-123",
			MaxWeightLbs:  44000,
			MaxVolumeCuft: 3000,
		},
		Orders: []api.OrderDTO{},
	}

	body, _ := json.Marshal(reqBody)
	req := httptest.NewRequest("POST", "/api/v1/load-optimizer/optimize", bytes.NewBuffer(body))
	req.Header.Set("Content-Type", "application/json")

	rr := httptest.NewRecorder()
	server.ServeHTTP(rr, req)

	if rr.Code != http.StatusBadRequest {
		t.Errorf("expected status 400, got %d", rr.Code)
	}
}

func TestIntegration_NoFeasibleSolution(t *testing.T) {
	server := setupServer()

	reqBody := api.OptimizeRequest{
		Truck: api.TruckDTO{
			ID:            "truck-123",
			MaxWeightLbs:  10000,
			MaxVolumeCuft: 500,
		},
		Orders: []api.OrderDTO{
			{
				ID:           "big-1",
				PayoutCents:  500000,
				WeightLbs:    20000, // Exceeds truck capacity
				VolumeCuft:   1000,
				Origin:       "LA",
				Destination:  "Dallas",
				PickupDate:   "2025-12-05",
				DeliveryDate: "2025-12-09",
				IsHazmat:     false,
			},
		},
	}

	body, _ := json.Marshal(reqBody)
	req := httptest.NewRequest("POST", "/api/v1/load-optimizer/optimize", bytes.NewBuffer(body))
	req.Header.Set("Content-Type", "application/json")

	rr := httptest.NewRecorder()
	server.ServeHTTP(rr, req)

	if rr.Code != http.StatusOK {
		t.Fatalf("expected status 200, got %d", rr.Code)
	}

	var resp api.OptimizeResponse
	json.Unmarshal(rr.Body.Bytes(), &resp)

	// No orders fit, should return empty result
	if len(resp.SelectedOrderIDs) != 0 {
		t.Errorf("expected 0 selected orders, got %d", len(resp.SelectedOrderIDs))
	}
	if resp.TotalPayoutCents != 0 {
		t.Errorf("expected 0 payout, got %d", resp.TotalPayoutCents)
	}
}
