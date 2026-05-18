package client

import (
	"context"
	"crypto/tls"
	"fmt"
	"time"

	"github.com/maheshbhat/grpc-service/internal/config"
	"github.com/maheshbhat/grpc-service/internal/interceptors"
	"go.uber.org/zap"
	"google.golang.org/grpc"
	"google.golang.org/grpc/credentials"
	"google.golang.org/grpc/credentials/insecure"
	"google.golang.org/grpc/keepalive"
)

func NewConnection(cfg *config.Client, logger *zap.Logger, tlsConfigProvider func() (*tls.Config, error)) (*grpc.ClientConn, error) {
	var creds credentials.TransportCredentials
	if tlsConfigProvider != nil {
		tlsConfig, err := tlsConfigProvider()
		if err != nil {
			return nil, fmt.Errorf("load tls config: %w", err)
		}
		creds = credentials.NewTLS(tlsConfig)
	} else {
		creds = insecure.NewCredentials()
	}

	opts := []grpc.DialOption{
		grpc.WithTransportCredentials(creds),
		grpc.WithKeepaliveParams(keepalive.ClientParameters{
			Time:                10 * time.Second,
			Timeout:             3 * time.Second,
			PermitWithoutStream: true,
		}),
		grpc.WithUnaryInterceptor(
			interceptors.UnaryClientRequestID(),
		),
		grpc.WithDefaultServiceConfig(`{"loadBalancingPolicy":"round_robin"}`),
	}

	ctx, cancel := context.WithTimeout(context.Background(), cfg.Timeout)
	defer cancel()

	conn, err := grpc.DialContext(ctx, cfg.Target, opts...)
	if err != nil {
		return nil, fmt.Errorf("dial %s: %w", cfg.Target, err)
	}

	logger.Info("gRPC client connected", zap.String("target", cfg.Target))
	return conn, nil
}
