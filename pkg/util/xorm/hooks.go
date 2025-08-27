package xorm

import (
	ecodev1 "github.com/vicnoah/elib/api/gen/go/ecode/v1"
	"github.com/vicnoah/elib/pkg/util/xflake"
	"github.com/gotomicro/ego/core/elog"
)

// IDSetter ...
type IDSetter interface {
	Set(IDer) error
}

// IDGen ...
type IDGen struct {
	g xflake.Geter
}

// Set ...
func (i *IDGen) Set(in IDer) (err error) {
	id, err := i.g.Get()
	if err != nil {
		elog.Error("获取id错误", elog.FieldErr(err))

		return
	}
	if id == 0 {
		err = ecodev1.ErrorId()

		return
	}
	in.SetID(id)

	return
}

// NewIDGen ...
func NewIDGen(g xflake.Geter) IDSetter {
	return &IDGen{
		g: g,
	}
}
