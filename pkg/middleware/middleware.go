package middleware

import (
	"google.golang.org/grpc"
)

// Handler defines the handler invoked by Middleware.
type Handler grpc.UnaryHandler

// Middleware is gRPC transport middleware.
type Middleware func(Handler) Handler

// Chain returns a Middleware that specifies the chained handler for endpoint.
func Chain(m ...Middleware) Middleware {
	return func(next Handler) Handler {
		for i := len(m) - 1; i >= 0; i-- {
			next = m[i](next)
		}
		return next
	}
}

// StreamHandler ...
type StreamHandler grpc.StreamHandler

// StreamMiddleware ...
type StreamMiddleware func(StreamHandler) StreamHandler

// StreamChain ...
func StreamChain(m ...StreamMiddleware) StreamMiddleware {
	return func(next StreamHandler) StreamHandler {
		for i := len(m) - 1; i >= 0; i-- {
			next = m[i](next)
		}
		return next
	}
}

// ClientHandler ...
type ClientHandler grpc.UnaryInvoker

// ClientMiddleware ...
type ClientMiddleware func(ClientHandler) ClientHandler

// ClientChain ...
func ClientChain(m ...ClientMiddleware) ClientMiddleware {
	return func(next ClientHandler) ClientHandler {
		for i := len(m) - 1; i >= 0; i-- {
			next = m[i](next)
		}
		return next
	}
}

// ClientStreamHandler ...
type ClientStreamHandler grpc.Streamer

// ClientStreamMiddleware ...
type ClientStreamMiddleware func(ClientStreamHandler) ClientStreamHandler

// ClientStreamChain ...
func ClientStreamChain(m ...ClientStreamMiddleware) ClientStreamMiddleware {
	return func(next ClientStreamHandler) ClientStreamHandler {
		for i := len(m) - 1; i >= 0; i-- {
			next = m[i](next)
		}
		return next
	}
}
