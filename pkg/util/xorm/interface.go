package xorm

// IDer 数据库模型id设置接口.
type IDer interface {
	SetID(id uint64)
}
