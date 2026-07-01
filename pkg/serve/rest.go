package serve

import (
	"encoding/json"
	"net/http"

	"github.com/takehaya/xdperf/pkg/otg"
	"go.uber.org/zap"
)

func (s *Server) handleSetConfig(w http.ResponseWriter, r *http.Request) {
	var cfg otg.Config
	if err := json.NewDecoder(r.Body).Decode(&cfg); err != nil {
		writeError(w, http.StatusBadRequest, "invalid request body: "+err.Error())
		return
	}

	if err := s.controller.SetConfig(cfg); err != nil {
		s.logger.Error("SetConfig failed", zap.Error(err))
		writeError(w, http.StatusBadRequest, err.Error())
		return
	}

	s.logger.Info("config set", zap.Int("ports", len(cfg.Ports)), zap.Int("flows", len(cfg.Flows)))
	writeJSON(w, http.StatusOK, cfg)
}

func (s *Server) handleSetTransmitState(w http.ResponseWriter, r *http.Request) {
	var state otg.TransmitState
	if err := json.NewDecoder(r.Body).Decode(&state); err != nil {
		writeError(w, http.StatusBadRequest, "invalid request body: "+err.Error())
		return
	}

	if err := s.controller.SetTransmitState(state.State); err != nil {
		s.logger.Error("SetTransmitState failed", zap.Error(err))
		writeError(w, http.StatusInternalServerError, err.Error())
		return
	}

	s.logger.Info("transmit state changed", zap.String("state", state.State))
	writeJSON(w, http.StatusOK, map[string]string{"status": "ok"})
}

func (s *Server) handleGetMetrics(w http.ResponseWriter, r *http.Request) {
	var req otg.MetricsRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		writeError(w, http.StatusBadRequest, "invalid request body: "+err.Error())
		return
	}

	resp := s.controller.GetMetrics(req)
	writeJSON(w, http.StatusOK, resp)
}

func writeJSON(w http.ResponseWriter, code int, v interface{}) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(code)
	json.NewEncoder(w).Encode(v)
}

func writeError(w http.ResponseWriter, code int, msg string) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(code)
	json.NewEncoder(w).Encode(otg.Error{
		Code:   int32(code),
		Errors: []string{msg},
	})
}
