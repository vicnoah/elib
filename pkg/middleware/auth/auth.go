package auth

import (
	"context"

	ecodev1 "github.com/vicnoah/elib/api/gen/go/ecode/v1"
	"github.com/vicnoah/elib/pkg/constant"
	"github.com/vicnoah/elib/pkg/metadata"
	"github.com/vicnoah/elib/pkg/middleware"
	grpc_middleware "github.com/grpc-ecosystem/go-grpc-middleware"
	"google.golang.org/grpc"
)

// Option is auth option.
type Option func(*options)

// Parser is a auth parser
type options struct{}

// Server is a server auth middleware.
func Server(checkFn CheckFunc, opts ...Option) middleware.Middleware {
	h := serverHandler(checkFn, opts...)

	return func(handler middleware.Handler) middleware.Handler {
		return func(ctx context.Context, req interface{}) (interface{}, error) {
			ctx, err := h(ctx)
			if err != nil {
				return nil, err
			}

			return handler(ctx, req)
		}
	}
}

// ServerStream ...
func ServerStream(checkFn CheckFunc, opts ...Option) middleware.StreamMiddleware {
	h := serverHandler(checkFn, opts...)

	return func(sh middleware.StreamHandler) middleware.StreamHandler {
		return func(srv interface{}, stream grpc.ServerStream) error {
			wrappedStream := grpc_middleware.WrapServerStream(stream)
			ctx, err := h(stream.Context())
			if err != nil {
				return err
			}
			wrappedStream.WrappedContext = ctx

			return sh(srv, wrappedStream)
		}
	}
}

// CheckFunc ...
type CheckFunc func(ctx context.Context, appid, appsecret string) (bool, error)

// serverHandler ...
func serverHandler(checkFn CheckFunc, opts ...Option) func(context.Context) (context.Context, error) {
	o := &options{}
	for _, opt := range opts {
		opt(o)
	}

	return func(ctx context.Context) (context.Context, error) {
		md := metadata.ExtractIncoming(ctx)
		appid := md.Get(constant.MDHeaderAPPID)
		appsecret := md.Get(constant.MDHeaderAPPSecret)

		if appid == "" && appsecret == "" {
			return nil, ecodev1.ErrorFailed().WithMessage("token无效")
		}

		ok, err := checkFn(ctx, appid, appsecret)
		if err != nil {
			return nil, err
		}

		if !ok {
			return nil, ecodev1.ErrorFailed().WithMessage("token无效")
		}

		return ctx, nil
	}
}
