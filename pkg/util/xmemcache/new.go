package xmemcache

import (
	"runtime/debug"

	"github.com/coocood/freecache"
)

// Option is auth option.
type Option func(*options)

// Parser is a auth parser
type options struct {
	gcPercent int
}

func WithGcPercent(percent int) Option {
	return func(o *options) {
		o.gcPercent = percent
	}
}

// New 新建内存缓存实例
//
// cacheSize 单位字节 如100M 100*1024*1024
func New(cacheSize int, opts ...Option) *freecache.Cache {
	o := &options{}
	for _, opt := range opts {
		opt(o)
	}

	cc := freecache.NewCache(cacheSize)

	if o.gcPercent != 0 {
		debug.SetGCPercent(o.gcPercent)
	}

	return cc
}
