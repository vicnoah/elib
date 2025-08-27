package main

import (
	"crypto/tls"
	"crypto/x509"
	"os"

	"github.com/vicnoah/elib/pkg/middleware/auth"
	"github.com/gotomicro/ego/client/egrpc"
	stdgrpc "google.golang.org/grpc"
	"google.golang.org/grpc/credentials"
)

func main() {
	cert, err := tls.LoadX509KeyPair("client.pem", "client.key")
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
		ServerName:   "*.vectec.io",
		// 设置根证书
		ClientCAs: certPool,
	})

	key := &auth.Key{
		APPID:     "fsdfsf",
		APPSecret: "fdsfdsf",
	}

	egrpc.Load("").Build(
		egrpc.WithDialOption(
			stdgrpc.WithTransportCredentials(creds),
			stdgrpc.WithPerRPCCredentials(key),
		),
	)
}
