package grpc

import (
	"context"

	"github.com/vicnoah/elib/pkg/middleware"
	grpc_middleware "github.com/grpc-ecosystem/go-grpc-middleware"
	"google.golang.org/grpc"
)

type pathKey struct{}

// Middleware ...
func Middleware(m ...middleware.Middleware) grpc.UnaryServerInterceptor {
	return func(ctx context.Context, req interface{}, info *grpc.UnaryServerInfo, next grpc.UnaryHandler) (resp interface{}, err error) {
		return middleware.Chain(m...)(middleware.Handler(next))(NewContext(ctx, info.FullMethod), req)
	}
}

// StreamMiddleware ...
func StreamMiddleware(m ...middleware.StreamMiddleware) grpc.StreamServerInterceptor {
	return func(srv interface{}, stream grpc.ServerStream, info *grpc.StreamServerInfo, next grpc.StreamHandler) error {
		wrappedStream := grpc_middleware.WrapServerStream(stream)
		wrappedStream.WrappedContext = NewContext(stream.Context(), info.FullMethod)

		return middleware.StreamChain(m...)(middleware.StreamHandler(next))(srv, wrappedStream)
	}
}

// ClientMiddleware ...
func ClientMiddleware(m ...middleware.ClientMiddleware) grpc.UnaryClientInterceptor {
	return func(ctx context.Context, method string, req, reply interface{}, cc *grpc.ClientConn, next grpc.UnaryInvoker, opts ...grpc.CallOption) error {
		return middleware.ClientChain(m...)(middleware.ClientHandler(next))(ctx, method, req, reply, cc, opts...)
	}
}

// ClientStreamMiddleware ...
func ClientStreamMiddleware(m ...middleware.ClientStreamMiddleware) grpc.StreamClientInterceptor {
	return func(ctx context.Context, desc *grpc.StreamDesc, cc *grpc.ClientConn, method string, next grpc.Streamer, opts ...grpc.CallOption) (grpc.ClientStream, error) {
		return middleware.ClientStreamChain(m...)(middleware.ClientStreamHandler(next))(ctx, desc, cc, method, opts...)
	}
}

// NewContext put auth info into context
func NewContext(ctx context.Context, fullMethod string) context.Context {
	return context.WithValue(ctx, pathKey{}, fullMethod)
}

// FromContext extract auth info from context
func FromContext(ctx context.Context) (fullMethod string) {
	fullMethod, _ = ctx.Value(pathKey{}).(string)

	return
}
