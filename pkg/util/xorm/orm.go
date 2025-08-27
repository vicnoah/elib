// Package xorm gorm相关扩展
package xorm

import (
	"time"

	"github.com/vicnoah/elib/pkg/util/xtime"
	"google.golang.org/protobuf/types/known/timestamppb"
	"gorm.io/gorm"
)

// Model gorm.Model的改进类型.
type Model struct {
	ID        uint64    `gorm:"primarykey;type:bigint(20) unsigned;not null;comment:id"`
	CreatedAt time.Time `gorm:"index"`
	UpdatedAt time.Time
	DeletedAt gorm.DeletedAt `gorm:"index"`
}

// CreatedAtToRPC 获取创建时间.
func (m *Model) CreatedAtToRPC() *timestamppb.Timestamp {
	return xtime.Time2Ts(m.CreatedAt)
}

// UpdatedAtToRPC 获取修改时间.
func (m *Model) UpdatedAtToRPC() *timestamppb.Timestamp {
	return xtime.Time2Ts(m.UpdatedAt)
}

// DeletedAtToRPC 获取删除时间.
func (m *Model) DeletedAtToRPC() *timestamppb.Timestamp {
	return xtime.Time2Ts(m.DeletedAt.Time)
}
