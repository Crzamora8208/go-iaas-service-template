package obs

import (
	"context"
	"time"

	"github.com/rs/zerolog"
	"google.golang.org/grpc"
	"google.golang.org/grpc/peer"
	"google.golang.org/grpc/status"
)

// UnaryServerInterceptor logs incoming unary requests and their responses/durations.
func UnaryServerInterceptor(base zerolog.Logger) grpc.UnaryServerInterceptor {
	return func(ctx context.Context, req interface{}, info *grpc.UnaryServerInfo, handler grpc.UnaryHandler) (interface{}, error) {
		if info.FullMethod == "/grpc.health.v1.Health/Check" {
			return handler(ctx, req)
		}

		start := time.Now()
		p, _ := peer.FromContext(ctx)
		logger := base.With().
			Str("grpc.method", info.FullMethod).
			Str("peer", peerAddr(p)).
			Logger()

		resp, err := handler(ctx, req)
		st := status.Convert(err)
		dur := time.Since(start)

		logger.Info().
			Dur("duration", dur).
			Int("grpc.code", int(st.Code())).
			Str("grpc.code_text", st.Code().String()).
			Msg("grpc_request")
		return resp, err
	}
}

func peerAddr(p *peer.Peer) string {
	if p == nil || p.Addr == nil {
		return ""
	}
	return p.Addr.String()
}
