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
		start := time.Now()
		p, _ := peer.FromContext(ctx)
		logger := base.With().
			Str("grpc.method", info.FullMethod).
			Str("peer", peerAddr(p)).
			Logger()

		requestLogger := logger
		ctx = WithLogger(ctx, requestLogger)

		requestLogger.Debug().Interface("request", req).Msg("grpc_request_start")

		resp, err := handler(ctx, req)
		st := status.Convert(err)
		dur := time.Since(start)

		requestLogger.Info().
			Dur("duration", dur).
			Int("grpc.code", int(st.Code())).
			Str("grpc.code_text", st.Code().String()).
			Msg("grpc_request")

		requestLogger.Debug().Interface("response", resp).Err(err).Msg("grpc_request_end")
		return resp, err
	}
}

func peerAddr(p *peer.Peer) string {
	if p == nil || p.Addr == nil {
		return ""
	}
	return p.Addr.String()
}
