package xorm

import (
	"errors"

	ecodev1 "github.com/vicnoah/elib/api/gen/go/ecode/v1"
	"github.com/gotomicro/ego/core/eerrors"
	"github.com/gotomicro/ego/core/elog"
	"gorm.io/gorm"
)

// ErrHandleDefer err处理钩子函数.
func ErrHandleDefer(err *error) {
	if *err == nil {
		return
	}
	se := new(eerrors.EgoError)
	if errors.As(*err, &se) {
		return
	}
	if errors.Is(*err, gorm.ErrRecordNotFound) {
		*err = ecodev1.ErrorDbRecordNotFound()
		return
	}
	elog.Error("查询执行错误", elog.FieldErr(*err))
	*err = ecodev1.ErrorDbExec()
}

// IsErrRecordNotFound 判断错误是否是数据未找到.
func IsErrRecordNotFound(err error) bool {
	return errors.Is(err, gorm.ErrRecordNotFound)
}
