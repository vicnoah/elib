package perm

import (
	casbin "github.com/casbin/casbin/v2"
	"github.com/casbin/casbin/v2/model"
	"github.com/casbin/casbin/v2/persist"
	gormadapter "github.com/casbin/gorm-adapter/v3"
	"gorm.io/gorm"
)

const (
	// casbin rbac model配置文件
	// 定义admin为超级管理员
	defaultCasbinPolicy = `
[request_definition]
r = sub, obj, act
[policy_definition]
p = sub, obj, act
[role_definition]
g = _, _
[policy_effect]
e = some(where (p.eft == allow))
[matchers]
m = g(r.sub, p.sub) == true \
	&& keyMatch2(r.obj, p.obj) == true \
	&& regexMatch(r.act, p.act) == true \
	|| r.sub == "admin" \`
)

// Casbin is a struct that wraps the Casbin enforcer and the database connection.
type Casbin struct {
	enforcer CasbinInterface
}

// CasbinOption is permission option.
type CasbinOption func(*casbinOptions)

// casbinOptions is a struct that holds optional parameters for the Casbin struct.
type casbinOptions struct {
	enableDistributed    bool                 // 是否启用分布式策略
	enableCached         bool                 // 是否启用缓存策略
	enableAutoLoadPolicy bool                 // 是否打开自动加载策略
	modelString          string               // 策略字符串
	modelPath            string               // 策略文件path
	gormAdapter          *gormadapter.Adapter // gorm适配器
	casbinOptions        []interface{}        // casbin初始化Option
	// 分布式相关配置
	distributedDispather persist.Dispatcher // 分布式协调器
}

// WithCasbinDisableAutoLoadPolicy 关闭自动加载策略
func WithCasbinDisableAutoLoadPolicy() CasbinOption {
	return func(co *casbinOptions) {
		co.enableAutoLoadPolicy = false
	}
}

// WithCasbinModelString 指定casbin策略
//
// 自定义casbin策略配置，此方法优先级最高
// 当不指定时将使用默认策略
func WithCasbinModelString(modelStr string) CasbinOption {
	return func(co *casbinOptions) {
		co.modelString = modelStr
	}
}

// WithCasbinModelPath 指定casbin策略文件
//
// 自定义casbin策略配置文件，此方法优先级低于WithCasbinModelString
// 当不指定时将使用默认策略
func WithCasbinModelPath(path string) CasbinOption {
	return func(co *casbinOptions) {
		co.modelPath = path
	}
}

// WithCasbinGormAdapter 使用gorm适配器
func WithCasbinGormAdapter(db *gorm.DB) CasbinOption {
	a, err := gormadapter.NewAdapterByDB(db)
	if err != nil {
		panic(err)
	}

	return func(co *casbinOptions) {
		co.gormAdapter = a
	}
}

// WithCasbinDistributed 启用分布式策略
//
// 如果dispather需要退出则需dispather自己管理
// 此库不管理退出
func WithCasbinDistributed(dispatcher persist.Dispatcher) CasbinOption {
	return func(co *casbinOptions) {
		co.enableDistributed = true
		co.distributedDispather = dispatcher
	}
}

// WithCasbinCached 启用缓存模式
func WithCasbinCached() CasbinOption {
	return func(co *casbinOptions) {
		co.enableCached = true
	}
}

// WithCasbinOptions 使用casbin原生初始化方法
// NewEnforcer creates an enforcer via file or DB.

// File:

// e := NewCasbin(WithCasbinOptions("path/to/basic_model.conf", "path/to/basic_policy.csv"))
func WithCasbinOptions(params ...interface{}) CasbinOption {
	return func(co *casbinOptions) {
		co.casbinOptions = params
	}
}

// NewCasbin returns a new Casbin struct.
func NewCasbin(opts ...CasbinOption) (*Casbin, error) {
	// Create the Casbin options slice.
	options := &casbinOptions{
		enableAutoLoadPolicy: true,
	}
	for _, opt := range opts {
		opt(options)
	}

	var (
		err error
		md  model.Model
	)
	if options.modelString != "" || options.modelPath == "" {
		// 通过字符串策略加载
		if options.modelString == "" {
			options.modelString = defaultCasbinPolicy
		}
		md, err = model.NewModelFromString(options.modelString)
	} else {
		// 通过model文件加载
		md, err = model.NewModelFromFile(options.modelPath)
	}
	if err != nil {
		return nil, err
	}

	var e CasbinInterface

	// 分布式
	if options.enableDistributed {
		var ie *casbin.DistributedEnforcer
		ie, err = casbin.NewDistributedEnforcer(md)
		if err != nil {
			return nil, err
		}
		ie.SetDispatcher(options.distributedDispather)

		e = ie
	}

	// 缓存策略
	if options.enableCached {
		var ie *casbin.CachedEnforcer
		ie, err = casbin.NewCachedEnforcer(md)
		if err != nil {
			return nil, err
		}

		e = ie
	}

	if err != nil {
		return nil, err
	}

	if e == nil {
		// 默认策略
		if options.gormAdapter != nil {
			e, err = casbin.NewEnforcer(md, options.gormAdapter)
		} else {
			var casbinOptions []interface{}
			casbinOptions = append(casbinOptions, options.casbinOptions...)
			e, err = casbin.NewEnforcer(casbinOptions...)
		}
	}

	if err != nil {
		return nil, err
	}

	c := &Casbin{e}

	if options.enableAutoLoadPolicy {
		if err = c.enforcer.LoadPolicy(); err != nil {
			return nil, err
		}
	}

	return c, nil
}

// Enforcer 获得原始casbin方法
func (c *Casbin) Enforcer() CasbinInterface {
	return c.enforcer
}

// AddPermission 添加一个权限
func (c *Casbin) AddPermission(subject, object, action string) error {
	_, err := c.enforcer.AddPolicy(subject, object, action)

	return err
}

// AddPermissions 添加多个权限
// 权限格式, [[sub, obj, act]].
//
//	// 策略列表
//	policies := [][]string{
//		{"alice", "data1", "read"},
//		{"bob", "data2", "write"},
//		{"chris", "data3", "read"},
//		{"chris", "data3", "write"},
//	}
//
//	c.AddPermissions(policies)
func (c *Casbin) AddPermissions(rules [][]string) error {
	_, err := c.enforcer.AddPolicies(rules)

	return err
}

// DeletePermission 删除权限
func (c *Casbin) DeletePermission(subject, object, action string) error {
	_, err := c.enforcer.RemovePolicy(subject, object, action)

	return err
}

// DeletePermissionsForUser 删除用户或角色所有权限
//
//	name := "admin" // 用户名
//
//	c.DeletePermissionsForUser(name)
func (c *Casbin) DeletePermissionsForUser(name string) error {
	_, err := c.enforcer.DeletePermissionsForUser(name)

	return err
}

// UpdatePermissionsForUser 修改用户或角色权限
//
// 注意在此函数中不能一次修改多个用户或角色的权限
//
// 也就是说rules列表中的规则应该是同一个用户或角色的
//
//	// 策略列表
//	policies := [][]string{
//		{"admin", "data1", "read"},
//		{"admin", "data2", "write"},
//	}
//
//	c.UpdatePermissionsForUser("admin", policies)
func (c *Casbin) UpdatePermissionsForUser(name string, rules [][]string) (err error) {
	err = c.DeletePermissionsForUser(name)
	if err != nil {
		return
	}

	return c.AddPermissions(rules)
}

// AddRolesForUser 添加用户角色
//
//	name := "admin" // 用户名
//	roles := []string{"admin", "superuser"} // 角色列表
//
//	c.AddRolesForUser(name, roles)
func (c *Casbin) AddRolesForUser(name string, roles []string, domain ...string) (err error) {
	_, err = c.enforcer.AddRolesForUser(name, roles, domain...)

	return
}

// DeleteRole 删除角色
//
//	name := "superuser" // 角色名称
//
//	c.DeleteRole(name)
func (c *Casbin) DeleteRole(name string) (err error) {
	_, err = c.enforcer.DeleteRole(name)

	return
}

// DeleteRolesForUser 删除用户所有角色
//
//	name := "admin" // 用户名
//
//	c.DeleteRolesForUser(name)
func (c *Casbin) DeleteRolesForUser(name string, domain ...string) (err error) {
	_, err = c.enforcer.DeleteRolesForUser(name, domain...)

	return
}

// UpdateRolesForUser 修改用户角色
//
//	name := "admin" // 用户名
//	roles := []string{"user"} // 修改后的角色列表
//
//	c.UpdateRolesForUser(name, roles)
func (c *Casbin) UpdateRolesForUser(name string, roles []string, domain ...string) (err error) {
	err = c.DeleteRolesForUser(name, domain...)
	if err != nil {
		return
	}

	return c.AddRolesForUser(name, roles, domain...)
}

// AddRoleInheritance adds a role inheritance rule to the storage.
func (c *Casbin) AddRoleInheritance(role, inheritedRole string) error {
	_, err := c.enforcer.AddGroupingPolicy(role, inheritedRole)

	return err
}

// DeleteRoleInheritance removes a role inheritance rule from the storage.
func (c *Casbin) DeleteRoleInheritance(role, inheritedRole string) error {
	_, err := c.enforcer.RemoveGroupingPolicy(role, inheritedRole)

	return err
}

// GetPermissions gets all the permission rules in the policy.
func (c *Casbin) GetPermissions() [][]string {
	return c.enforcer.GetPolicy()
}

// GetNamedPermissions gets all the permission rules in the named policy.
func (c *Casbin) GetNamedPermissions(ptype string) [][]string {
	return c.enforcer.GetNamedPolicy(ptype)
}

// GetRoleInheritances gets all the role inheritance rules in the policy.
func (c *Casbin) GetRoleInheritances() [][]string {
	return c.enforcer.GetGroupingPolicy()
}

// HasPermission determines whether a permission rule exists.
func (c *Casbin) HasPermission(subject, object, action string) bool {
	return c.enforcer.HasPolicy(subject, object, action)
}

// Check 检查用户权限
//
//	sub := "admin"
//	obj := "user"
//	act := "delete"
//
//	c.Check(sub, obj, act)
func (c *Casbin) Check(rvals ...interface{}) (bool, error) {
	return c.enforcer.Enforce(rvals...)
}
