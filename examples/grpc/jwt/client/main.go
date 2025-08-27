package main

import (
	"github.com/vicnoah/elib/pkg/middleware/jwt"
	"github.com/vicnoah/elib/pkg/transport/grpc"
	jwtv4 "github.com/golang-jwt/jwt/v4"
	"github.com/gotomicro/ego/client/egrpc"
	stdgrpc "google.golang.org/grpc"
)

func main() {
	egrpc.Load("").Build(
		egrpc.WithDialOption(
			stdgrpc.WithChainUnaryInterceptor(
				grpc.ClientMiddleware(
					jwt.Client(func(token *jwtv4.Token) (interface{}, error) {
						return []byte("key"), nil
					}),
				),
			),
			stdgrpc.WithChainStreamInterceptor(
				grpc.ClientStreamMiddleware(
					jwt.ClientStream(func(token *jwtv4.Token) (interface{}, error) {
						return []byte("key"), nil
					}),
				),
			),
		),
	)
}
