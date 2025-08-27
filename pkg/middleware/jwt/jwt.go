package jwt

import (
	"context"
	"fmt"
	"strings"

	ecode "github.com/vicnoah/elib/api/gen/go/ecode/v1"
	"github.com/vicnoah/elib/pkg/constant"
	"github.com/vicnoah/elib/pkg/metadata"
	"github.com/vicnoah/elib/pkg/middleware"
	"github.com/golang-jwt/jwt/v4"
	grpc_middleware "github.com/grpc-ecosystem/go-grpc-middleware"
	"google.golang.org/grpc"
)

type authKey struct{}

const (

	// bearerWord the bearer key word for authorization
	bearerWord string = "Bearer"

	// bearerFormat authorization token format
	bearerFormat string = "Bearer %s"
)

var (
	ErrMissingJwtToken        = ecode.ErrorUnauthenticated().WithMessage("JWT token is missing")
	ErrMissingKeyFunc         = ecode.ErrorUnauthenticated().WithMessage("keyFunc is missing")
	ErrTokenInvalid           = ecode.ErrorUnauthenticated().WithMessage("Token is invalid")
	ErrTokenExpired           = ecode.ErrorUnauthenticated().WithMessage("JWT token has expired")
	ErrTokenParseFail         = ecode.ErrorUnauthenticated().WithMessage("Fail to parse JWT token ")
	ErrUnSupportSigningMethod = ecode.ErrorUnauthenticated().WithMessage("Wrong signing method")
	ErrWrongContext           = ecode.ErrorUnauthenticated().WithMessage("Wrong context for middleware")
	ErrNeedTokenProvider      = ecode.ErrorUnauthenticated().WithMessage("Token provider is missing")
	ErrSignToken              = ecode.ErrorUnauthenticated().WithMessage("Can not sign token.Is the key correct?")
	ErrGetKey                 = ecode.ErrorUnauthenticated().WithMessage("Can not get key while signing token")
)

// Option is jwt option.
type Option func(*options)

// Parser is a jwt parser
type options struct {
	signingMethod jwt.SigningMethod
	claims        func() jwt.Claims
	tokenHeader   map[string]interface{}
	validFn       func(*jwt.Token) error
	ignoreFn      func(context.Context) bool
}

// WithSigningMethod with signing method option.
func WithSigningMethod(method jwt.SigningMethod) Option {
	return func(o *options) {
		o.signingMethod = method
	}
}

// WithClaims with customer claim
// If you use it in Server, f needs to return a new jwt.Claims object each time to avoid concurrent write problems
// If you use it in Client, f only needs to return a single object to provide performance
func WithClaims(f func() jwt.Claims) Option {
	return func(o *options) {
		o.claims = f
	}
}

// WithTokenHeader withe customer tokenHeader for client side
func WithTokenHeader(header map[string]interface{}) Option {
	return func(o *options) {
		o.tokenHeader = header
	}
}

// WithIgnore 忽略认证,允许在验证前跳过jwt认证
func WithIgnore(fn func(context.Context) bool) Option {
	return func(o *options) {
		o.ignoreFn = fn
	}
}

// WithValid 自定义验证方法，当jwt确认无误后会交由此函数处理
func WithValid(fn func(*jwt.Token) error) Option {
	return func(o *options) {
		o.validFn = fn
	}
}

// Server is a server auth middleware. Check the token and extract the info from token.
func Server(keyFunc jwt.Keyfunc, opts ...Option) middleware.Middleware {
	h := serverHandler(keyFunc, opts...)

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
func ServerStream(keyFunc jwt.Keyfunc, opts ...Option) middleware.StreamMiddleware {
	h := serverHandler(keyFunc, opts...)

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
func serverHandler(keyFunc jwt.Keyfunc, opts ...Option) func(context.Context) (context.Context, error) {
	o := &options{
		signingMethod: jwt.SigningMethodHS256,
	}
	for _, opt := range opts {
		opt(o)
	}

	return func(ctx context.Context) (context.Context, error) {
		if o.ignoreFn != nil {
			if o.ignoreFn(ctx) {
				return ctx, nil
			}
		}
		value := metadata.ExtractIncoming(ctx).Get(constant.MDHeaderAuthorize)
		if value == "" {
			return nil, ErrMissingJwtToken
		}
		if keyFunc == nil {
			return nil, ErrMissingKeyFunc
		}
		auths := strings.SplitN(value, " ", 2)
		if len(auths) != 2 || !strings.EqualFold(auths[0], bearerWord) {
			return nil, ErrMissingJwtToken
		}
		jwtToken := auths[1]
		var (
			tokenInfo *jwt.Token
			err       error
		)
		if o.claims != nil {
			tokenInfo, err = jwt.ParseWithClaims(jwtToken, o.claims(), keyFunc)
		} else {
			tokenInfo, err = jwt.Parse(jwtToken, keyFunc)
		}
		if err != nil {
			ve, ok := err.(*jwt.ValidationError)
			if !ok {
				return nil, ecode.ErrorUnauthenticated().WithMessage(err.Error())
			}
			if ve.Errors&jwt.ValidationErrorMalformed != 0 {
				return nil, ErrTokenInvalid
			}
			if ve.Errors&(jwt.ValidationErrorExpired|jwt.ValidationErrorNotValidYet) != 0 {
				return nil, ErrTokenExpired
			}
			return nil, ErrTokenParseFail
		}
		if !tokenInfo.Valid {
			return nil, ErrTokenInvalid
		}
		if tokenInfo.Method != o.signingMethod {
			return nil, ErrUnSupportSigningMethod
		}
		if o.validFn != nil {
			if err = o.validFn(tokenInfo); err != nil {
				return nil, err
			}
		}

		return NewContext(ctx, tokenInfo.Claims), nil
	}
}

// Client is a client jwt middleware.
func Client(keyProvider jwt.Keyfunc, opts ...Option) middleware.ClientMiddleware {
	return func(handler middleware.ClientHandler) middleware.ClientHandler {
		h := clientHandler(keyProvider, opts...)
		return func(ctx context.Context, method string, req, reply interface{}, cc *grpc.ClientConn, opts ...grpc.CallOption) error {
			ctx, err := h(ctx)
			if err != nil {
				return err
			}

			return handler(ctx, method, req, reply, cc, opts...)
		}
	}
}

// ClientStream ...
func ClientStream(keyProvider jwt.Keyfunc, opts ...Option) middleware.ClientStreamMiddleware {
	return func(handler middleware.ClientStreamHandler) middleware.ClientStreamHandler {
		h := clientHandler(keyProvider, opts...)
		return func(ctx context.Context, desc *grpc.StreamDesc, cc *grpc.ClientConn, method string, nopts ...grpc.CallOption) (grpc.ClientStream, error) {
			ctx, err := h(ctx)
			if err != nil {
				return nil, err
			}

			return handler(ctx, desc, cc, method, nopts...)
		}
	}
}

// clientHandler ...
func clientHandler(keyProvider jwt.Keyfunc, opts ...Option) func(context.Context) (context.Context, error) {
	claims := jwt.RegisteredClaims{}
	o := &options{
		signingMethod: jwt.SigningMethodHS256,
		claims:        func() jwt.Claims { return claims },
	}
	for _, opt := range opts {
		opt(o)
	}

	return func(ctx context.Context) (nctx context.Context, err error) {
		if keyProvider == nil {
			return nil, ErrNeedTokenProvider
		}
		token := jwt.NewWithClaims(o.signingMethod, o.claims())
		if o.tokenHeader != nil {
			for k, v := range o.tokenHeader {
				token.Header[k] = v
			}
		}
		key, err := keyProvider(token)
		if err != nil {
			return nil, ErrGetKey
		}
		tokenStr, err := token.SignedString(key)
		if err != nil {
			return nil, ErrSignToken
		}

		nctx = metadata.ExtractOutgoing(ctx).Set(constant.MDHeaderAuthorize, fmt.Sprintf(bearerFormat, tokenStr)).ToOutgoing(ctx)

		return
	}
}

// NewContext put auth info into context
func NewContext(ctx context.Context, info jwt.Claims) context.Context {
	return context.WithValue(ctx, authKey{}, info)
}

// FromContext extract auth info from context
func FromContext(ctx context.Context) (token jwt.Claims, ok bool) {
	token, ok = ctx.Value(authKey{}).(jwt.Claims)
	return
}
