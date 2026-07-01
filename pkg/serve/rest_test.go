package serve

import (
	"bytes"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/takehaya/xdperf/pkg/otg"
	"go.uber.org/zap"
)

func newTestServer() *Server {
	logger, _ := zap.NewDevelopment()
	return &Server{
		controller: otg.NewController(logger),
		logger:     logger,
	}
}

func TestSetConfig_REST(t *testing.T) {
	srv := newTestServer()

	cfg := otg.Config{
		Ports: []otg.Port{
			{Name: "p1", Location: "eth1"},
		},
		Flows: []otg.Flow{
			{
				Name: "f1",
				TxRx: otg.FlowTxRx{
					Choice: "port",
					Port:   &otg.FlowPort{TxName: "p1"},
				},
				Packet: []otg.FlowHeader{
					{Choice: "ethernet"},
					{Choice: "ipv4"},
					{Choice: "udp"},
				},
			},
		},
	}

	body, _ := json.Marshal(cfg)
	req := httptest.NewRequest("POST", "/config", bytes.NewReader(body))
	w := httptest.NewRecorder()

	srv.handleSetConfig(w, req)

	if w.Code != http.StatusOK {
		t.Errorf("expected 200, got %d: %s", w.Code, w.Body.String())
	}
}

func TestSetConfig_REST_InvalidJSON(t *testing.T) {
	srv := newTestServer()

	req := httptest.NewRequest("POST", "/config", bytes.NewReader([]byte("invalid")))
	w := httptest.NewRecorder()

	srv.handleSetConfig(w, req)

	if w.Code != http.StatusBadRequest {
		t.Errorf("expected 400, got %d", w.Code)
	}
}

func TestSetConfig_REST_DuplicatePort(t *testing.T) {
	srv := newTestServer()

	cfg := otg.Config{
		Ports: []otg.Port{
			{Name: "p1", Location: "eth1"},
		},
		Flows: []otg.Flow{
			{
				Name: "f1",
				TxRx: otg.FlowTxRx{Choice: "port", Port: &otg.FlowPort{TxName: "p1"}},
				Packet: []otg.FlowHeader{
					{Choice: "ethernet"}, {Choice: "ipv4"}, {Choice: "udp"},
				},
			},
			{
				Name: "f2",
				TxRx: otg.FlowTxRx{Choice: "port", Port: &otg.FlowPort{TxName: "p1"}},
				Packet: []otg.FlowHeader{
					{Choice: "ethernet"}, {Choice: "ipv4"}, {Choice: "udp"},
				},
			},
		},
	}

	body, _ := json.Marshal(cfg)
	req := httptest.NewRequest("POST", "/config", bytes.NewReader(body))
	w := httptest.NewRecorder()

	srv.handleSetConfig(w, req)

	if w.Code != http.StatusBadRequest {
		t.Errorf("expected 400, got %d: %s", w.Code, w.Body.String())
	}
}

func TestGetMetrics_REST_Empty(t *testing.T) {
	srv := newTestServer()

	metricsReq := otg.MetricsRequest{Choice: "flow"}
	body, _ := json.Marshal(metricsReq)
	req := httptest.NewRequest("POST", "/monitor/metrics", bytes.NewReader(body))
	w := httptest.NewRecorder()

	srv.handleGetMetrics(w, req)

	if w.Code != http.StatusOK {
		t.Errorf("expected 200, got %d", w.Code)
	}

	var resp otg.MetricsResponse
	if err := json.NewDecoder(w.Body).Decode(&resp); err != nil {
		t.Fatalf("failed to decode response: %v", err)
	}
	if resp.Choice != "flow_metrics" {
		t.Errorf("expected choice flow_metrics, got %s", resp.Choice)
	}
}

func TestSetTransmitState_REST_NoConfig(t *testing.T) {
	srv := newTestServer()

	state := otg.TransmitState{State: "start"}
	body, _ := json.Marshal(state)
	req := httptest.NewRequest("POST", "/control/transmit", bytes.NewReader(body))
	w := httptest.NewRecorder()

	srv.handleSetTransmitState(w, req)

	if w.Code != http.StatusInternalServerError {
		t.Errorf("expected 500, got %d: %s", w.Code, w.Body.String())
	}
}

func TestSetTransmitState_REST_Stop(t *testing.T) {
	srv := newTestServer()

	state := otg.TransmitState{State: "stop"}
	body, _ := json.Marshal(state)
	req := httptest.NewRequest("POST", "/control/transmit", bytes.NewReader(body))
	w := httptest.NewRecorder()

	srv.handleSetTransmitState(w, req)

	if w.Code != http.StatusOK {
		t.Errorf("expected 200, got %d: %s", w.Code, w.Body.String())
	}
}
