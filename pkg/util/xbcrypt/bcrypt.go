package xbcrypt

import (
	"golang.org/x/crypto/bcrypt"
)

// HashAndSalt 加密密码
func HashAndSalt(pwd string) (hashPwd string, err error) {
	hash, err := bcrypt.GenerateFromPassword([]byte(pwd), bcrypt.MinCost)
	hashPwd = string(hash)

	return
}

// HashAndSaltWithCost 自定义cost的bcrypt加密
func HashAndSaltWithCost(pwd string, cost int) (hashPwd string, err error) {
	hash, err := bcrypt.GenerateFromPassword([]byte(pwd), cost)
	hashPwd = string(hash)

	return
}

// Compare 验证密码
// 成功返回true 失败返回false
func Compare(hashedPwd string, plainPwd string) bool {
	return bcrypt.CompareHashAndPassword([]byte(hashedPwd), []byte(plainPwd)) == nil
}
