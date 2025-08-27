package constant

const (
	// MDHeaderAuthorize 用户认证头
	MDHeaderAuthorize = "authorization"
	// MDHeaderAPPID token认证appid
	MDHeaderAPPID = "x-md-global-auth-appid"
	// MDHeaderAPPSecret token认证appsecret
	MDHeaderAPPSecret = "x-md-global-auth-appsecret" //nolint:gosec
)
