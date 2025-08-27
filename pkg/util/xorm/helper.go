package xorm

import "gorm.io/gorm"

// 相关帮助函数

// Commit 事务提交函数,会自动判断错误,有错误则自动提交.
func Commit(tx *gorm.DB, err *error) {
	if *err != nil {
		// if *err != nil && *err != gorm.ErrRecordNotFound { 事务提交时,查询步骤出错也应当正常错误看待
		er := tx.Rollback().Error
		if er != nil {
			*err = er
		}
	} else {
		er := tx.Commit().Error
		if er != nil {
			*err = er
		}
	}
}
