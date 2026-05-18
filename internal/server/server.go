package server

import (
	"context"
	"crypto/tls"
	"fmt"
	"net"

	"github.com/maheshbhat/grpc-service/internal/config"
	"github.com/maheshbhat/grpc-service/internal/interceptors"
	"go.uber.org/zap"
	"google.golang.org/grpc"
	"google.golang.org/grpc/credentials"
	"google.golang.org/grpc/health"
	"google.golang.org/grpc/health/grpc_health_v1"
	"google.golang.org/grpc/keepalive"
	"google.golang.org/grpc/reflection"
)

type GRPCServer struct {
	grpcServer *grpc.Server
	listener   net.Listener
	logger     *zap.Logger
	config     *config.Server
}

func New(cfg *config.Server, logger *zap.Logger, register func(*grpc.Server), tlsConfigProvider func() (*tls.Config, error)) (*GRPCServer, error) {
	listener, err := net.Listen("tcp", fmt.Sprintf("%s:%d", cfg.Host, cfg.Port))
	if err != nil {
		return nil, fmt.Errorf("create listener: %w", err)
	}

	serverOpts := []grpc.ServerOption{
		grpc.KeepaliveParams(keepalive.ServerParameters{
			MaxConnectionAge: cfg.MaxConnAge,
		}),
		grpc.UnaryInterceptor(
			interceptors.UnaryRequestID(),
		),
		grpc.ChainUnaryInterceptor(
			interceptors.UnaryRecovery(logger),
			interceptors.UnaryLogging(logger),
		),
		grpc.StreamInterceptor(
			interceptors.StreamRecovery(logger),
		),
		grpc.ChainStreamInterceptor(
			interceptors.StreamLogging(logger),
		),
	}

	if tlsConfigProvider != nil {
		tlsConfig, err := tlsConfigProvider()
		if err != nil {
			return nil, fmt.Errorf("load tls config: %w", err)
		}
		serverOpts = append(serverOpts, grpc.Creds(credentials.NewTLS(tlsConfig)))
	}

	grpcServer := grpc.NewServer(serverOpts...)

	healthServer := health.NewServer()
	grpc_health_v1.RegisterHealthServer(grpcServer, healthServer)
	healthServer.SetServingStatus("", grpc_health_v1.HealthCheckResponse_SERVING)

	register(grpcServer)
	reflection.Register(grpcServer)

	return &GRPCServer{
		grpcServer: grpcServer,
		listener:   listener,
		logger:     logger,
		config:     cfg,
	}, nil
}

func (s *GRPCServer) Start() error {
	s.logger.Info("starting gRPC server",
		zap.String("address", s.listener.Addr().String()),
	)
	if err := s.grpcServer.Serve(s.listener); err != nil {
		return fmt.Errorf("serve: %w", err)
	}
	return nil
}

func (s *GRPCServer) Stop(ctx context.Context) error {
	done := make(chan struct{})
	go func() {
		s.grpcServer.GracefulStop()
		close(done)
	}()

	select {
	case <-done:
		s.logger.Info("gRPC server stopped gracefully")
	case <-ctx.Done():
		s.logger.Warn("force stopping gRPC server")
		s.grpcServer.Stop()
		return ctx.Err()
	}
	return nil
}

func (s *GRPCServer) Address() string {
	return s.listener.Addr().String()
}
