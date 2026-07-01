package serve

import (
	"context"
	"encoding/json"

	"github.com/takehaya/xdperf/pkg/otg"
	pb "github.com/takehaya/xdperf/pkg/serve/otgproto"
	"google.golang.org/grpc"
)

func RegisterOtgServer(s *grpc.Server, handler *grpcHandler) {
	pb.RegisterOpenapiServer(s, handler)
}

type grpcHandler struct {
	pb.UnimplementedOpenapiServer
	controller *otg.Controller
}

func (h *grpcHandler) SetConfig(ctx context.Context, req *pb.SetConfigRequest) (*pb.SetConfigResponse, error) {
	var cfg otg.Config
	if err := json.Unmarshal([]byte(req.ConfigJson), &cfg); err != nil {
		return &pb.SetConfigResponse{
			StatusCode:   400,
			ResponseJson: errorJSON(err.Error()),
		}, nil
	}

	if err := h.controller.SetConfig(cfg); err != nil {
		return &pb.SetConfigResponse{
			StatusCode:   400,
			ResponseJson: errorJSON(err.Error()),
		}, nil
	}

	respJSON, _ := json.Marshal(cfg)
	return &pb.SetConfigResponse{
		StatusCode:   200,
		ResponseJson: string(respJSON),
	}, nil
}

func (h *grpcHandler) SetTransmitState(ctx context.Context, req *pb.SetTransmitStateRequest) (*pb.SetTransmitStateResponse, error) {
	if err := h.controller.SetTransmitState(req.State); err != nil {
		return &pb.SetTransmitStateResponse{
			StatusCode:   500,
			ErrorMessage: err.Error(),
		}, nil
	}

	return &pb.SetTransmitStateResponse{
		StatusCode: 200,
	}, nil
}

func (h *grpcHandler) GetMetrics(ctx context.Context, req *pb.GetMetricsRequest) (*pb.GetMetricsResponse, error) {
	var metricsReq otg.MetricsRequest
	if err := json.Unmarshal([]byte(req.RequestJson), &metricsReq); err != nil {
		return &pb.GetMetricsResponse{
			StatusCode:   400,
			ResponseJson: errorJSON(err.Error()),
		}, nil
	}

	resp := h.controller.GetMetrics(metricsReq)
	respJSON, _ := json.Marshal(resp)
	return &pb.GetMetricsResponse{
		StatusCode:   200,
		ResponseJson: string(respJSON),
	}, nil
}

func errorJSON(msg string) string {
	e := otg.Error{Code: 400, Errors: []string{msg}}
	b, _ := json.Marshal(e)
	return string(b)
}
