package recovery

import (
	"context"
	"fmt"
	"testing"

	ecodev1 "github.com/vicnoah/elib/api/gen/go/ecode/v1"
	grpc_middleware "github.com/grpc-ecosystem/go-grpc-middleware"
	"google.golang.org/grpc"
)

func TestOnce(t *testing.T) {
	defer func() {
		if recover() != nil {
			t.Error("fail")
		}
	}()

	next := func(ctx context.Context, req interface{}) (interface{}, error) {
		panic("panic reason")
	}
	_, e := Recovery()(next)(context.Background(), "panic")
	t.Logf("succ and reason is %v", e)
}

func TestNotPanic(t *testing.T) {
	next := func(ctx context.Context, req interface{}) (interface{}, error) {
		return req.(string) + "https://go-kratos.dev", nil
	}

	_, e := Recovery(WithHandler(func(ctx context.Context, req, err interface{}) error {
		return ecodev1.ErrorServerUnavailable().WithMessage(fmt.Sprintf("panic triggered: %v", err))
	}))(next)(context.Background(), "notPanic")
	if e != nil {
		t.Errorf("e isn't nil")
	}
}

func TestStream(t *testing.T) {
	defer func() {
		if recover() != nil {
			t.Error("fail")
		}
	}()

	next := func(srv interface{}, stream grpc.ServerStream) error {
		panic("panic reason")
	}
	e := StreamRecovery()(next)("panic", &grpc_middleware.WrappedServerStream{
		WrappedContext: context.Background(),
	})
	t.Logf("succ and reason is %v", e)
}

func TestStreamNotPanic(t *testing.T) {
	next := func(srv interface{}, stream grpc.ServerStream) error {
		return nil
	}

	e := StreamRecovery(WithHandler(func(ctx context.Context, req, err interface{}) error {
		return ecodev1.ErrorServerUnavailable().WithMessage(fmt.Sprintf("panic triggered: %v", err))
	}))(next)("not Panic", &grpc_middleware.WrappedServerStream{
		WrappedContext: context.Background(),
	})
	if e != nil {
		t.Errorf("e isn't nil")
	}
}
