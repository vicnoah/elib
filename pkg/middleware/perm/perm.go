package perm

import (
	"context"

	ecodev1 "github.com/vicnoah/elib/api/gen/go/ecode/v1"
	"github.com/vicnoah/elib/pkg/middleware"
	grpc_middleware "github.com/grpc-ecosystem/go-grpc-middleware"
	"google.golang.org/grpc"
)

// Option is permission option.
type Option func(*options)

// options is a permission middleware
type options struct{}

// CheckFunc 权限检查函数
type CheckFunc func(context.Context) (bool, error)

// Server is a server perm middleware. Check the permission and extract the info from ctx.
func Server(checkFunc CheckFunc, opts ...Option) middleware.Middleware {
	h := serverHandler(checkFunc, opts...)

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
func ServerStream(checkFunc CheckFunc, opts ...Option) middleware.StreamMiddleware {
	h := serverHandler(checkFunc, opts...)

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

// serverHandler ...
func serverHandler(checkFunc CheckFunc, opts ...Option) func(context.Context) (context.Context, error) {
	o := &options{}
	for _, opt := range opts {
		opt(o)
	}

	return func(ctx context.Context) (context.Context, error) {
		ok, err := checkFunc(ctx)
		if err != nil {
			return ctx, err
		}

		if !ok {
			err = ecodev1.ErrorAccessDenied().WithMessage("无权访问")

			return ctx, err
		}

		return ctx, nil
	}
}
