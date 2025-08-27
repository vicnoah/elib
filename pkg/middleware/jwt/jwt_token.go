package jwt

import (
	ecode "github.com/vicnoah/elib/api/gen/go/ecode/v1"
	"github.com/golang-jwt/jwt/v4"
)

// TokenOption is token option.
type TokenOption func(*tokenOptions)

// tokenOptions token配置
type tokenOptions struct {
	method jwt.SigningMethod
}

// WithTokenMethod token签名方法
func WithTokenMethod(method jwt.SigningMethod) func(*tokenOptions) {
	return func(t *tokenOptions) {
		t.method = method
	}
}

// NewToken 初始化jwt token对象
//
// 配置token签发的部分参数后返回一个token签发函数
//
// 默认采用HS256签名算法，如需更换算法可通过WithTokenMethod方法进行修改
//
// 示例1:
//
//	type MyClaims struct {
//		UID string `json:"uid"`
//		jwt.RegisteredClaims
//	}
//
//	var MySecret = []byte("12345678")
//
//	tf := NewToken()
//	token, err := tf(MySecret, MyClaims{
//	    UID: "12345678",
//	    RegisteredClaims: jwt.RegisteredClaims{
//	        ExpiresAt: jwt.NewNumericDate(time.Now().Add(3 * time.Hour * time.Duration(1))), // 过期时间3小时
//	        IssuedAt:  jwt.NewNumericDate(time.Now()),     // 签发时间
//	        NotBefore: jwt.NewNumericDate(time.Now()),     // 生效时间
//	    }})
//
// 更多示例请参考https://github.com/golang-jwt/jwt
func NewToken(opts ...TokenOption) func(interface{}, jwt.Claims) (string, error) {
	o := &tokenOptions{
		method: jwt.SigningMethodHS256,
	}
	for _, opt := range opts {
		opt(o)
	}

	return func(key interface{}, claims jwt.Claims) (string, error) {
		token := jwt.NewWithClaims(o.method, claims)
		signingString, err := token.SignedString(key)
		if err != nil {
			return "", err
		}

		return signingString, nil
	}
}

// ParseToken 解析token
func ParseToken(keyFunc jwt.Keyfunc, jwtToken string, opts ...Option) (jwt.Claims, error) {
	o := &options{
		signingMethod: jwt.SigningMethodHS256,
	}
	for _, opt := range opts {
		opt(o)
	}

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

	return tokenInfo.Claims, nil
}
