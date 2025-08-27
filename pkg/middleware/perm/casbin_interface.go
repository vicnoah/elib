package perm

import "github.com/casbin/casbin/v2"

// CasbinInterface 对官方casbin interface的封装
type CasbinInterface interface {
	casbin.IEnforcer
	AddRolesForUser(name string, roles []string, domain ...string) (bool, error)
}
