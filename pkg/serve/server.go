package serve

import (
	"context"
	"fmt"
	"net"
	"net/http"
	"sync"

	"github.com/takehaya/xdperf/pkg/otg"
	"go.uber.org/zap"
	"google.golang.org/grpc"
)

type Server struct {
	controller *otg.Controller
	logger     *zap.Logger
	httpServer *http.Server
	grpcServer *grpc.Server
	restPort   int
	grpcPort   int
}

type ServerConfig struct {
	RestPort int
	GrpcPort int
	Logger   *zap.Logger
}

func NewServer(cfg ServerConfig) *Server {
	logger := cfg.Logger
	if logger == nil {
		logger, _ = zap.NewProduction()
	}
	controller := otg.NewController(logger)

	s := &Server{
		controller: controller,
		logger:     logger,
		restPort:   cfg.RestPort,
		grpcPort:   cfg.GrpcPort,
	}
	return s
}

func (s *Server) Start(ctx context.Context) error {
	var wg sync.WaitGroup
	errCh := make(chan error, 2)

	wg.Add(1)
	go func() {
		defer wg.Done()
		if err := s.startREST(ctx); err != nil && err != http.ErrServerClosed {
			errCh <- fmt.Errorf("REST server: %w", err)
		}
	}()

	wg.Add(1)
	go func() {
		defer wg.Done()
		if err := s.startGRPC(ctx); err != nil {
			errCh <- fmt.Errorf("gRPC server: %w", err)
		}
	}()

	select {
	case err := <-errCh:
		return err
	case <-ctx.Done():
		s.Stop()
		wg.Wait()
		return nil
	}
}

func (s *Server) Stop() {
	if s.httpServer != nil {
		s.httpServer.Shutdown(context.Background())
	}
	if s.grpcServer != nil {
		s.grpcServer.GracefulStop()
	}
}

func (s *Server) startREST(ctx context.Context) error {
	mux := http.NewServeMux()
	mux.HandleFunc("POST /config", s.handleSetConfig)
	mux.HandleFunc("POST /control/transmit", s.handleSetTransmitState)
	mux.HandleFunc("POST /monitor/metrics", s.handleGetMetrics)

	s.httpServer = &http.Server{
		Addr:    fmt.Sprintf(":%d", s.restPort),
		Handler: mux,
	}

	s.logger.Info("starting REST server", zap.Int("port", s.restPort))
	return s.httpServer.ListenAndServe()
}

func (s *Server) startGRPC(ctx context.Context) error {
	lis, err := net.Listen("tcp", fmt.Sprintf(":%d", s.grpcPort))
	if err != nil {
		return fmt.Errorf("failed to listen: %w", err)
	}

	s.grpcServer = grpc.NewServer()
	RegisterOtgServer(s.grpcServer, &grpcHandler{controller: s.controller})

	s.logger.Info("starting gRPC server", zap.Int("port", s.grpcPort))

	go func() {
		<-ctx.Done()
		s.grpcServer.GracefulStop()
	}()

	return s.grpcServer.Serve(lis)
}
