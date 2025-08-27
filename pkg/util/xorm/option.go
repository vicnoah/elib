package xorm

// PaginateOption 排序接口参数.
type PaginateOption struct {
	Page  int    // 页码,值>=1
	Limit int    // 单页数量,值>=1,<=5000
	Sort  string // 排序字段,如name(姓名)
	Order string // 排序方式,值为desc(降序)及asc(升序)
}

// StartPosPaginateOption 通过起始点分页接口参数.
type StartPosPaginateOption struct {
	Start uint64 // 起始值
	Limit int    // 单页数量,值>=1,<=50
	Sort  string // 排序字段,如name(姓名)
	Order string // 排序方式,值为desc(降序)及asc(升序)
}
