package recovery

import (
	"context"
	"runtime"

	ecodev1 "github.com/vicnoah/elib/api/gen/go/ecode/v1"
	"github.com/vicnoah/elib/pkg/middleware"
	"github.com/gotomicro/ego/core/elog"
	"google.golang.org/grpc"
)

// ErrUnknownRequest is unknown request error.
var ErrUnknownRequest = ecodev1.ErrorFailed().WithMessage("unknown request error")

// HandlerFunc is recovery handler func.
type HandlerFunc func(ctx context.Context, req, err interface{}) error

// Option is recovery option.
type Option func(*options)

type options struct {
	handler HandlerFunc
}

// WithHandler with recovery handler.
func WithHandler(h HandlerFunc) Option {
	return func(o *options) {
		o.handler = h
	}
}

// Recovery is a server middleware that recovers from any panics.
func Recovery(opts ...Option) middleware.Middleware {
	op := options{
		handler: func(ctx context.Context, req, err interface{}) error {
			return ErrUnknownRequest
		},
	}
	for _, o := range opts {
		o(&op)
	}

	return func(next middleware.Handler) middleware.Handler {
		return func(ctx context.Context, req interface{}) (reply interface{}, err error) {
			defer func() {
				if rerr := recover(); rerr != nil {
					buf := make([]byte, 64<<10) //nolint:gomnd
					n := runtime.Stack(buf, false)
					buf = buf[:n]
					elog.Errorf("%v: %+v\n%s\n", rerr, req, buf)

					err = op.handler(ctx, req, rerr)
				}
			}()

			return next(ctx, req)
		}
	}
}

// StreamRecovery ...
func StreamRecovery(opts ...Option) middleware.StreamMiddleware {
	op := options{
		handler: func(ctx context.Context, req, err interface{}) error {
			return ErrUnknownRequest
		},
	}
	for _, o := range opts {
		o(&op)
	}

	return func(next middleware.StreamHandler) middleware.StreamHandler {
		return func(srv interface{}, stream grpc.ServerStream) (err error) {
			defer func() {
				if rerr := recover(); rerr != nil {
					buf := make([]byte, 64<<10) //nolint:gomnd
					n := runtime.Stack(buf, false)
					buf = buf[:n]
					elog.Errorf("%v: %+v\n%s\n", rerr, srv, buf)

					err = op.handler(stream.Context(), srv, rerr)
				}
			}()

			return next(srv, stream)
		}
	}
}
