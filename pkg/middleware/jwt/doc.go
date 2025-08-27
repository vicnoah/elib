// Package jwt grpc jwt中间件
//
// 采用Bearer token形式,由于我们将它用于grpc所以server端是从grpc incoming metadata中读取，header采用小写也就是authorization
// 另外此中间件会自动进行jwt的相关校验，并将用户自定义数据放入metadata中，可随时使用jwt.FromContext读取信息
// 更加详细的用法也可参考 https://go-kratos.dev/docs/component/middleware/auth/
// 参考资料 https://developer.mozilla.org/zh-CN/docs/Web/HTTP/Authentication https://datatracker.ietf.org/doc/html/rfc6750
//
// Bearer验证：
// Bearer验证也属于HTTP协议标准验证，它随着OAuth协议而流行
// Bearer验证中的凭证称为BEARER_TOKEN，或者是access_token，它的颁发和验证完全由我们自己的应用程序来控制，而不依赖于系统和Web服务器，Bearer验证的标准请求方式如下：
//
// Authorization: Bearer [BEARER_TOKEN]
//
// Bearer认证的核心便是BEARER_TOKEN，而最流行的Token编码方式便是：JSON WEB TOKEN。
// Json web token (JWT), 特别适用于分布式站点的单点登录（SSO）场景。JWT的声明一般被用来在身份提供者和服务提供者间传递被认证的用户身份信息，以便于从资源服务器获取资源，也可以增加一些额外的其它业务逻辑所必须的声明信息，该token也可直接被用于认证，也可被加密。
package jwt
