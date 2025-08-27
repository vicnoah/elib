package xtime

import (
	"time"

	"google.golang.org/protobuf/types/known/timestamppb"
)

// Ts2Time 转换*timestamp.Timestamp到time.Time
// 错误将被忽略，然后返回time.Time的零值.
func Ts2Time(ts *timestamppb.Timestamp) (tm time.Time) {
	if ts.IsValid() {
		tm = ts.AsTime()
	}

	return
}

// Time2Ts 转换time.Time到*timestamp.Timestamp 秒.
func Time2Ts(tm time.Time) (ts *timestamppb.Timestamp) {
	ts = timestamppb.New(tm)
	if ts.Seconds < 0 {
		ts.Seconds = 0
	}

	return
}
