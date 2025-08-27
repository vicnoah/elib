package xflake

import (
	"time"

	"github.com/sony/sonyflake"
)

// SonyOption is sonyflake option.
type SonyOption func(*sonyOptions)

// sonyOptions is a sonyflake
type sonyOptions struct {
	settings sonyflake.Settings
}

// WithSonyflakeSettings ...
func WithSonyflakeSettings(settings sonyflake.Settings) SonyOption {
	return func(so *sonyOptions) {
		so.settings = settings
	}
}

// NewSonyflake ...
func NewSonyflake(opts ...SonyOption) *sonyflake.Sonyflake {
	o := &sonyOptions{
		settings: sonyflake.Settings{
			StartTime: time.Date(2022, 1, 1, 0, 0, 0, 0, time.Local),
			MachineID: func() (uint16, error) {
				return 1, nil
			},
			CheckMachineID: func(id uint16) bool {
				return true
			},
		},
	}
	for _, opt := range opts {
		opt(o)
	}

	return sonyflake.NewSonyflake(o.settings)
}
