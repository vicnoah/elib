package validate

import (
	"context"

	ecodev1 "github.com/vicnoah/elib/api/gen/go/ecode/v1"
	"github.com/vicnoah/elib/pkg/middleware"
)

type validator interface {
	Validate() error
}

// Option is validate option.
type Option func(*options)

type options struct {
	valid *Validate
}

// Validate ...
func (o *options) Validate(req interface{}) error {
	if o.valid != nil {
		return o.valid.ValidateStruct(req)
	}

	if v, ok := req.(validator); ok {
		if err := v.Validate(); err != nil {
			return ecodev1.ErrorFailed().WithMessage(err.Error())
		}
		return nil
	}

	return nil
}

// WithV10 ...
func WithV10(v *Validate) Option {
	return func(ov *options) {
		ov.valid = v
	}
}

// Validator is a validator middleware.
func Validator(opts ...Option) middleware.Middleware {
	op := options{}

	for _, o := range opts {
		o(&op)
	}

	return func(handler middleware.Handler) middleware.Handler {
		return func(ctx context.Context, req interface{}) (reply interface{}, err error) {
			if err = op.Validate(req); err != nil {
				return nil, err
			}

			return handler(ctx, req)
		}
	}
}
