package api

import (
	"bytes"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/smartload/load-optimizer/internal/optimizer"
)

func TestHandler_Optimize_Success(t *testing.T) {
	opt := optimizer.New()
	handler := NewHandler(opt)

	reqBody := OptimizeRequest{
		Truck: TruckDTO{
			ID:            "truck-123",
			MaxWeightLbs:  44000,
			MaxVolumeCuft: 3000,
		},
		Orders: []OrderDTO{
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
		},
	}

	body, _ := json.Marshal(reqBody)
	req := httptest.NewRequest("POST", "/api/v1/load-optimizer/optimize", bytes.NewBuffer(body))
	req.Header.Set("Content-Type", "application/json")

	rr := httptest.NewRecorder()
	handler.Optimize(rr, req)

	if rr.Code != http.StatusOK {
		t.Errorf("expected status 200, got %d", rr.Code)
	}

	var resp OptimizeResponse
	if err := json.Unmarshal(rr.Body.Bytes(), &resp); err != nil {
		t.Fatalf("failed to parse response: %v", err)
	}

	if resp.TruckID != "truck-123" {
		t.Errorf("expected truck_id truck-123, got %s", resp.TruckID)
	}
	if len(resp.SelectedOrderIDs) != 2 {
		t.Errorf("expected 2 selected orders, got %d", len(resp.SelectedOrderIDs))
	}
	if resp.TotalPayoutCents != 430000 {
		t.Errorf("expected payout 430000, got %d", resp.TotalPayoutCents)
	}
}

func TestHandler_Optimize_InvalidJSON(t *testing.T) {
	opt := optimizer.New()
	handler := NewHandler(opt)

	req := httptest.NewRequest("POST", "/api/v1/load-optimizer/optimize", bytes.NewBufferString("invalid json"))
	req.Header.Set("Content-Type", "application/json")

	rr := httptest.NewRecorder()
	handler.Optimize(rr, req)

	if rr.Code != http.StatusBadRequest {
		t.Errorf("expected status 400, got %d", rr.Code)
	}
}

func TestHandler_Optimize_ValidationError(t *testing.T) {
	opt := optimizer.New()
	handler := NewHandler(opt)

	reqBody := OptimizeRequest{
		Truck: TruckDTO{
			ID:            "", // Missing ID
			MaxWeightLbs:  44000,
			MaxVolumeCuft: 3000,
		},
		Orders: []OrderDTO{
			{
				ID:           "ord-001",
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

	body, _ := json.Marshal(reqBody)
	req := httptest.NewRequest("POST", "/api/v1/load-optimizer/optimize", bytes.NewBuffer(body))
	req.Header.Set("Content-Type", "application/json")

	rr := httptest.NewRecorder()
	handler.Optimize(rr, req)

	if rr.Code != http.StatusBadRequest {
		t.Errorf("expected status 400, got %d", rr.Code)
	}

	var errResp ErrorResponse
	if err := json.Unmarshal(rr.Body.Bytes(), &errResp); err != nil {
		t.Fatalf("failed to parse error response: %v", err)
	}

	if len(errResp.Details) == 0 {
		t.Error("expected validation error details")
	}
}

func TestHandler_Optimize_TooManyOrders(t *testing.T) {
	opt := optimizer.New()
	handler := NewHandler(opt)

	orders := make([]OrderDTO, 25)
	for i := 0; i < 25; i++ {
		orders[i] = OrderDTO{
			ID:           "ord",
			PayoutCents:  100000,
			WeightLbs:    1000,
			VolumeCuft:   100,
			Origin:       "LA",
			Destination:  "Dallas",
			PickupDate:   "2025-12-05",
			DeliveryDate: "2025-12-09",
		}
	}

	reqBody := OptimizeRequest{
		Truck: TruckDTO{
			ID:            "truck-1",
			MaxWeightLbs:  44000,
			MaxVolumeCuft: 3000,
		},
		Orders: orders,
	}

	body, _ := json.Marshal(reqBody)
	req := httptest.NewRequest("POST", "/api/v1/load-optimizer/optimize", bytes.NewBuffer(body))
	req.Header.Set("Content-Type", "application/json")

	rr := httptest.NewRecorder()
	handler.Optimize(rr, req)

	if rr.Code != http.StatusRequestEntityTooLarge {
		t.Errorf("expected status 413, got %d", rr.Code)
	}
}

func TestHandler_HealthCheck(t *testing.T) {
	opt := optimizer.New()
	handler := NewHandler(opt)

	req := httptest.NewRequest("GET", "/healthz", nil)
	rr := httptest.NewRecorder()

	handler.HealthCheck(rr, req)

	if rr.Code != http.StatusOK {
		t.Errorf("expected status 200, got %d", rr.Code)
	}

	var resp HealthResponse
	if err := json.Unmarshal(rr.Body.Bytes(), &resp); err != nil {
		t.Fatalf("failed to parse response: %v", err)
	}

	if resp.Status != "healthy" {
		t.Errorf("expected status healthy, got %s", resp.Status)
	}
}
