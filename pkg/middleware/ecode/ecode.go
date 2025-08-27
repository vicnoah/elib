package ecode

import (
	"context"
	"errors"

	ecodev1 "github.com/vicnoah/elib/api/gen/go/ecode/v1"
	"github.com/vicnoah/elib/pkg/middleware"
	"github.com/duke-git/lancet/v2/validator"
	"github.com/gotomicro/ego-component/eredis"
	"github.com/gotomicro/ego/core/eerrors"
	"github.com/gotomicro/ego/core/elog"
	"google.golang.org/grpc"
	"gorm.io/gorm"
)

var ErrUnknownRequest = ecodev1.ErrorFailed().WithMessage("unknown request error")

type HandlerFunc func(ctx context.Context, rerr error) error

type Option func(*options)

type options struct {
	handler HandlerFunc
}

// WithHandler sets the error handler function for the middleware.
func WithHandler(h HandlerFunc) Option {
	return func(o *options) {
		o.handler = h
	}
}

// Ecode returns a middleware that handles errors and converts them to ecodev1.ErrorFailed.
func Ecode(opts ...Option) middleware.Middleware {
	op := options{
		handler: func(ctx context.Context, rerr error) error {
			return handleEcode(ctx, rerr)
		},
	}
	for _, o := range opts {
		o(&op)
	}

	return func(next middleware.Handler) middleware.Handler {
		return func(ctx context.Context, req interface{}) (reply interface{}, err error) {
			defer func() {
				if err != nil {
					err = op.handler(ctx, err)
				}
			}()

			return next(ctx, req)
		}
	}
}

// StreamEcode returns a stream middleware that handles errors and converts them to ecodev1.ErrorFailed.
func StreamEcode(opts ...Option) middleware.StreamMiddleware {
	op := options{
		handler: func(ctx context.Context, rerr error) error {
			return handleEcode(ctx, rerr)
		},
	}
	for _, o := range opts {
		o(&op)
	}

	return func(next middleware.StreamHandler) middleware.StreamHandler {
		return func(srv interface{}, stream grpc.ServerStream) (err error) {
			defer func() {
				if err != nil {
					err = op.handler(stream.Context(), err)
				}
			}()

			return next(srv, stream)
		}
	}
}

// handleEcode is the error handling function that converts errors to ecodev1.ErrorFailed.
func handleEcode(ctx context.Context, err error) error {
	if se := new(eerrors.EgoError); errors.As(err, &se) {
		// ego error
		return err
	}

	if errors.Is(err, eredis.ErrNotObtained) || errors.Is(err, eredis.ErrLockNotHeld) {
		// 抢锁失败
		return ecodev1.ErrorFailed().WithMessage("操作频繁,请稍后再试")
	}

	if errors.Is(err, gorm.ErrRecordNotFound) {
		// 空数据
		return ecodev1.ErrorFailed().WithMessage("数据为空")
	}

	if validator.ContainChinese(err.Error()) {
		// 普通错误,一般含有部分提示信息
		return ecodev1.ErrorFailed().WithMessage(err.Error())
	}

	elog.Error("发生错误", elog.FieldErr(err))
	return ecodev1.ErrorFailed().WithMessage("内部错误")
}
