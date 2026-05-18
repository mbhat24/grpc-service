package main

import (
	"context"
	"crypto/tls"
	"fmt"
	"os"
	"os/signal"
	"syscall"
	"time"

	userv1 "github.com/maheshbhat/grpc-service/api/gen/v1"
	"github.com/maheshbhat/grpc-service/internal/config"
	"github.com/maheshbhat/grpc-service/internal/logger"
	"github.com/maheshbhat/grpc-service/internal/server"
	"github.com/maheshbhat/grpc-service/internal/service"
	tlsutil "github.com/maheshbhat/grpc-service/pkg/tls"
	"go.uber.org/zap"
	"google.golang.org/grpc"
)

func main() {
	configPath := os.Getenv("CONFIG_PATH")
	if configPath == "" {
		configPath = "config.yaml"
	}

	cfg, err := config.Load(configPath)
	if err != nil {
		fmt.Fprintf(os.Stderr, "load config: %v\n", err)
		os.Exit(1)
	}

	log, err := logger.New(cfg.Log.Level, cfg.Log.Format)
	if err != nil {
		fmt.Fprintf(os.Stderr, "create logger: %v\n", err)
		os.Exit(1)
	}
	defer log.Sync()

	var tlsProvider func() (*tls.Config, error)
	if cfg.Server.EnableTLS {
		if cfg.Server.EnableMTLS {
			tlsProvider = func() (*tls.Config, error) {
				return tlsutil.LoadServerMTLS(cfg.Server.TLSCert, cfg.Server.TLSKey, cfg.Server.TLSClientCA)
			}
		} else {
			tlsProvider = func() (*tls.Config, error) {
				return tlsutil.LoadServerCredentials(cfg.Server.TLSCert, cfg.Server.TLSKey)
			}
		}
	}

	userStore := service.NewUserStore()

	srv, err := server.New(&cfg.Server, log.Logger, func(gs *grpc.Server) {
		userv1.RegisterUserServiceServer(gs, userStore)
	}, tlsProvider)
	if err != nil {
		log.Error("create server", zap.Error(err))
		os.Exit(1)
	}

	go func() {
		if err := srv.Start(); err != nil {
			log.Error("server error", zap.Error(err))
		}
	}()

	sig := make(chan os.Signal, 1)
	signal.Notify(sig, os.Interrupt, syscall.SIGTERM)
	<-sig

	log.Info("shutting down server...")
	ctx, cancel := context.WithTimeout(context.Background(), 15*time.Second)
	defer cancel()
	if err := srv.Stop(ctx); err != nil {
		log.Error("server shutdown", zap.Error(err))
	}
}
