package interceptors

import (
	"context"
	"fmt"
	"time"

	"go.uber.org/zap"
	"google.golang.org/grpc"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/metadata"
	"google.golang.org/grpc/peer"
	"google.golang.org/grpc/status"
)

func UnaryLogging(logger *zap.Logger) grpc.UnaryServerInterceptor {
	return func(ctx context.Context, req any, info *grpc.UnaryServerInfo, handler grpc.UnaryHandler) (any, error) {
		start := time.Now()
		m, ok := metadata.FromIncomingContext(ctx)
		var requestID string
		if ok {
			if v := m.Get("x-request-id"); len(v) > 0 {
				requestID = v[0]
			}
		}

		var clientAddr string
		if p, ok := peer.FromContext(ctx); ok {
			clientAddr = p.Addr.String()
		}

		logger.Info("unary request started",
			zap.String("method", info.FullMethod),
			zap.String("client", clientAddr),
			zap.String("request_id", requestID),
		)

		resp, err := handler(ctx, req)

		duration := time.Since(start)
		code := codes.OK
		if st, ok := status.FromError(err); ok {
			code = st.Code()
		}

		if err != nil {
			logger.Error("unary request failed",
				zap.String("method", info.FullMethod),
				zap.String("client", clientAddr),
				zap.String("request_id", requestID),
				zap.Duration("duration", duration),
				zap.String("code", code.String()),
				zap.Error(err),
			)
		} else {
			logger.Info("unary request completed",
				zap.String("method", info.FullMethod),
				zap.String("client", clientAddr),
				zap.String("request_id", requestID),
				zap.Duration("duration", duration),
				zap.String("code", code.String()),
			)
		}

		return resp, err
	}
}

func StreamLogging(logger *zap.Logger) grpc.StreamServerInterceptor {
	return func(srv any, ss grpc.ServerStream, info *grpc.StreamServerInfo, handler grpc.StreamHandler) error {
		start := time.Now()
		ctx := ss.Context()
		m, ok := metadata.FromIncomingContext(ctx)
		var requestID string
		if ok {
			if v := m.Get("x-request-id"); len(v) > 0 {
				requestID = v[0]
			}
		}

		var clientAddr string
		if p, ok := peer.FromContext(ctx); ok {
			clientAddr = p.Addr.String()
		}

		logger.Info("stream request started",
			zap.String("method", info.FullMethod),
			zap.String("client", clientAddr),
			zap.String("request_id", requestID),
		)

		err := handler(srv, ss)

		duration := time.Since(start)
		code := codes.OK
		if st, ok := status.FromError(err); ok {
			code = st.Code()
		}

		if err != nil {
			logger.Error("stream request failed",
				zap.String("method", info.FullMethod),
				zap.String("client", clientAddr),
				zap.String("request_id", requestID),
				zap.Duration("duration", duration),
				zap.String("code", code.String()),
				zap.Error(err),
			)
		} else {
			logger.Info("stream request completed",
				zap.String("method", info.FullMethod),
				zap.String("client", clientAddr),
				zap.String("request_id", requestID),
				zap.Duration("duration", duration),
				zap.String("code", code.String()),
			)
		}

		return err
	}
}

func UnaryRecovery(logger *zap.Logger) grpc.UnaryServerInterceptor {
	return func(ctx context.Context, req any, info *grpc.UnaryServerInfo, handler grpc.UnaryHandler) (any, error) {
		defer func() {
			if r := recover(); r != nil {
				logger.Error("panic recovered",
					zap.String("method", info.FullMethod),
					zap.Any("panic", r),
				)
				err := status.Errorf(codes.Internal, "internal server error: %v", r)
				_ = err
			}
		}()
		return handler(ctx, req)
	}
}

func StreamRecovery(logger *zap.Logger) grpc.StreamServerInterceptor {
	return func(srv any, ss grpc.ServerStream, info *grpc.StreamServerInfo, handler grpc.StreamHandler) error {
		defer func() {
			if r := recover(); r != nil {
				logger.Error("panic recovered",
					zap.String("method", info.FullMethod),
					zap.Any("panic", r),
				)
			}
		}()
		return handler(srv, ss)
	}
}

func UnaryAuth(validator func(ctx context.Context, token string) error) grpc.UnaryServerInterceptor {
	return func(ctx context.Context, req any, info *grpc.UnaryServerInfo, handler grpc.UnaryHandler) (any, error) {
		md, ok := metadata.FromIncomingContext(ctx)
		if !ok {
			return nil, status.Error(codes.Unauthenticated, "missing metadata")
		}
		auth := md.Get("authorization")
		if len(auth) == 0 {
			return nil, status.Error(codes.Unauthenticated, "missing authorization header")
		}
		token := auth[0]
		if len(token) > 7 && token[:7] == "Bearer " {
			token = token[7:]
		}
		if err := validator(ctx, token); err != nil {
			return nil, status.Errorf(codes.Unauthenticated, "invalid token: %v", err)
		}
		return handler(ctx, req)
	}
}

func UnaryRequestID() grpc.UnaryServerInterceptor {
	return func(ctx context.Context, req any, info *grpc.UnaryServerInfo, handler grpc.UnaryHandler) (any, error) {
		md, ok := metadata.FromIncomingContext(ctx)
		if ok {
			if v := md.Get("x-request-id"); len(v) == 0 || v[0] == "" {
				id := fmt.Sprintf("req-%d", time.Now().UnixNano())
				md = md.Copy()
				md.Set("x-request-id", id)
				ctx = metadata.NewIncomingContext(ctx, md)
			}
		}
		return handler(ctx, req)
	}
}

func UnaryClientRequestID() grpc.UnaryClientInterceptor {
	return func(ctx context.Context, method string, req, reply any, cc *grpc.ClientConn, invoker grpc.UnaryInvoker, opts ...grpc.CallOption) error {
		md, ok := metadata.FromOutgoingContext(ctx)
		if !ok {
			md = metadata.New(nil)
		}
		if v := md.Get("x-request-id"); len(v) == 0 || v[0] == "" {
			id := fmt.Sprintf("req-%d", time.Now().UnixNano())
			md = md.Copy()
			md.Set("x-request-id", id)
			ctx = metadata.NewOutgoingContext(ctx, md)
		}
		return invoker(ctx, method, req, reply, cc, opts...)
	}
}
