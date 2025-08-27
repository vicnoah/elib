package main

import (
	"context"
	"crypto/tls"
	"crypto/x509"
	"os"

	"github.com/vicnoah/elib/pkg/middleware/auth"
	"github.com/vicnoah/elib/pkg/transport/grpc"
	"github.com/gotomicro/ego/server/egrpc"
	stdgrpc "google.golang.org/grpc"
	"google.golang.org/grpc/credentials"
)

func main() {
	cert, err := tls.LoadX509KeyPair("server.pem", "server.key")
	if err != nil {
		panic(err)
	}
	certPool := x509.NewCertPool()
	ca, err := os.ReadFile("ca.crt")
	if err != nil {
		panic(err)
	}

	certPool.AppendCertsFromPEM(ca)
	//nolint:gosec
	creds := credentials.NewTLS(&tls.Config{
		// 设置证书链，允许包含一个及多个
		Certificates: []tls.Certificate{cert},
		// 要求必须校验客户端证书
		ClientAuth: tls.RequireAndVerifyClientCert,
		// 设置根证书
		ClientCAs: certPool,
	})

	egrpc.Load("").Build(
		egrpc.WithServerOption(
			stdgrpc.Creds(creds),
		),
		egrpc.WithUnaryInterceptor(
			grpc.Middleware(
				auth.Server(func(ctx context.Context, appid, appsecret string) (bool, error) {
					return true, nil
				}),
			),
		),
		egrpc.WithStreamInterceptor(
			grpc.StreamMiddleware(
				auth.ServerStream(func(ctx context.Context, appid, appsecret string) (bool, error) {
					return true, nil
				}),
			),
		),
	)
}
