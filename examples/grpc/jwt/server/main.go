package main

import (
	"github.com/vicnoah/elib/pkg/middleware/jwt"
	"github.com/vicnoah/elib/pkg/transport/grpc"
	jwtv4 "github.com/golang-jwt/jwt/v4"
	"github.com/gotomicro/ego/server/egrpc"
)

func main() {
	egrpc.Load("").Build(egrpc.WithUnaryInterceptor(
		grpc.Middleware(
			jwt.Server(func(token *jwtv4.Token) (interface{}, error) {
				return []byte("key"), nil
			}, jwt.WithValid(func(t *jwtv4.Token) error {
				return nil
			})),
		),
	),
		egrpc.WithStreamInterceptor(
			grpc.StreamMiddleware(
				jwt.ServerStream(func(token *jwtv4.Token) (interface{}, error) {
					return []byte("key"), nil
				}, jwt.WithValid(func(t *jwtv4.Token) error {
					return nil
				}),
				),
			),
		),
	)
}
