package xorm

import (
	"fmt"
	"strings"

	"github.com/vicnoah/elib/pkg/util/xstring"
	"gorm.io/gorm"
)

// WithScopePaginate 创建符合gorm接口的分页scope函数.
func WithScopePaginate(opt PaginateOption) (funcs []func(db *gorm.DB) *gorm.DB) {
	funcs = make([]func(db *gorm.DB) *gorm.DB, 0)
	funcs = append(funcs, func(db *gorm.DB) *gorm.DB {
		return db.Order(fmt.Sprintf("%s %s", xstring.Camel2Case(opt.Sort), strings.ToUpper(opt.Order)))
	})
	// 不合法分页,重写为第一页
	if opt.Page <= 0 {
		opt.Page = 1
	}
	// 处理单页数量
	switch {
	case opt.Limit >= 50:
		opt.Limit = 50
	case opt.Limit <= 0:
		opt.Limit = 10
	}

	offset := (opt.Page - 1) * opt.Limit
	funcs = append(funcs, func(db *gorm.DB) *gorm.DB {
		return db.Offset(offset).Limit(opt.Limit)
	})

	return
}

// WithScopeBigPaginate 创建符合gorm接口的大分页scope函数
// 此函数允许最大单页5000条数据.
func WithScopeBigPaginate(opt PaginateOption) (funcs []func(db *gorm.DB) *gorm.DB) {
	funcs = make([]func(db *gorm.DB) *gorm.DB, 0)
	funcs = append(funcs, func(db *gorm.DB) *gorm.DB {
		return db.Order(fmt.Sprintf("%s %s", xstring.Camel2Case(opt.Sort), strings.ToUpper(opt.Order)))
	})
	// 不合法分页,重写为第一页
	if opt.Page <= 0 {
		opt.Page = 1
	}
	// 处理单页数量
	switch {
	case opt.Limit >= 5000:
		opt.Limit = 5000
	case opt.Limit <= 0:
		opt.Limit = 10
	}

	offset := (opt.Page - 1) * opt.Limit
	funcs = append(funcs, func(db *gorm.DB) *gorm.DB {
		return db.Offset(offset).Limit(opt.Limit)
	})

	return
}

// WithScopeStartPosPaginate 通过起始位置分页.
// 不支持页面跳转，仅支持按顺序加载
func WithScopeStartPosPaginate(opt StartPosPaginateOption) (funcs []func(db *gorm.DB) *gorm.DB) {
	funcs = make([]func(db *gorm.DB) *gorm.DB, 0)
	funcs = append(funcs, func(db *gorm.DB) *gorm.DB {
		return db.Order(fmt.Sprintf("%s %s", xstring.Camel2Case(opt.Sort), strings.ToUpper(opt.Order)))
	})
	// 处理单页数量
	switch {
	case opt.Limit >= 50:
		opt.Limit = 50
	case opt.Limit <= 0:
		opt.Limit = 10
	}

	funcs = append(funcs, func(db *gorm.DB) *gorm.DB {
		return db.Where("id > ?", opt.Start)
	})

	funcs = append(funcs, func(db *gorm.DB) *gorm.DB {
		return db.Limit(opt.Limit)
	})

	return
}

// WithCreatedAtDesc 时间降序排序
func WithCreatedAtDesc() func(*gorm.DB) *gorm.DB {
	return func(db *gorm.DB) *gorm.DB {
		return db.Order("created_at DESC")
	}
}

// WithCreatedAtAsc 时间升序排序
func WithCreatedAtAsc() func(*gorm.DB) *gorm.DB {
	return func(db *gorm.DB) *gorm.DB {
		return db.Order("created_at ASC")
	}
}
