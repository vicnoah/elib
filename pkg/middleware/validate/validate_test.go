package validate

import (
	"context"
	"errors"
	"testing"
)

func TestValidator(t *testing.T) {
	valid, err := NewV10()
	if err != nil {
		t.Error(err)

		return
	}

	handler := func(ctx context.Context, req interface{}) (reply interface{}, err error) {
		return "data", nil
	}

	type args struct {
		IDCARD string `validate:"omitempty,idcard" label:"身份证"`
		Phone  string `validate:"omitempty,mobile" label:"手机号"`
	}
	tests := []struct {
		name string
		opts []Option
		args args
		want error
	}{
		// TODO: Add test cases.
		{
			"v10",
			[]Option{WithV10(valid)},
			args{
				IDCARD: "",
			},
			nil,
		},
		{
			"validator interface",
			[]Option{},
			args{
				IDCARD: "",
			},
			nil,
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if _, got := Validator(tt.opts...)(handler)(context.Background(), &tt.args); !errors.Is(got, tt.want) {
				t.Errorf("Validator() = %v, want %v", got, tt.want)
			}
		})
	}
}
