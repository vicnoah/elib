package validate

import (
	"testing"
)

func TestValidate_ValidateStruct(t *testing.T) {
	type fields struct {
		Validate *Validate
	}
	v, err := NewV10()
	if err != nil {
		t.Error(err)

		return
	}

	type args struct {
		IDCARD string `validate:"omitempty,idcard" label:"身份证"`
		Phone  string `validate:"omitempty,mobile" label:"手机号"`
	}
	tests := []struct {
		name    string
		fields  fields
		args    args
		wantErr bool
	}{
		// TODO: Add test cases.
		{
			"idcard is false",
			fields{
				Validate: v,
			},
			args{
				IDCARD: "43324",
			},
			true,
		},
		{
			"idcard is true",
			fields{
				Validate: v,
			},
			args{
				IDCARD: "510922199001010001",
			},
			false,
		},
		{
			"idcard is empty",
			fields{
				Validate: v,
			},
			args{
				IDCARD: "",
			},
			false,
		},
		{
			"phone is false",
			fields{
				Validate: v,
			},
			args{
				Phone: "13000000001",
			},
			false,
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			v := tt.fields.Validate
			if err := v.ValidateStruct(tt.args); (err != nil) != tt.wantErr {
				t.Errorf("Validate.ValidateStruct() error = %v, wantErr %v", err, tt.wantErr)
			}
		})
	}
}
