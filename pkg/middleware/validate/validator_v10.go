package validate

import (
	"reflect"
	"regexp"
	"strings"

	ecodev1 "github.com/vicnoah/elib/api/gen/go/ecode/v1"
	zh "github.com/go-playground/locales/zh"
	ut "github.com/go-playground/universal-translator"
	validv10 "github.com/go-playground/validator/v10"
	zhtrans "github.com/go-playground/validator/v10/translations/zh"
)

// ErrZHTranslatorNotFound 中文翻译未找到.
var ErrZHTranslatorNotFound = ecodev1.ErrorFailed().WithMessage("zh translator not found")

// OptionV10 is validate v10 option.
type OptionV10 func(*optionsV10)

type optionsV10 struct {
	validateTag string
	transTag    string
	regs        []AddonV10
}

// AddonV10 注册新验证规则结构
// 存在同一tag会覆盖
type AddonV10 struct {
	Tag                      string        // 标签名
	ValidFn                  validv10.Func // 验证函数
	CallValidationEvenIfNull []bool
	RegisterTransFn          validv10.RegisterTranslationsFunc
	TransFn                  validv10.TranslationFunc
}

// WithValidateTagV10 ...
func WithValidateTagV10(tag string) OptionV10 {
	return func(o *optionsV10) {
		o.validateTag = tag
	}
}

// WithTransTagV10 ...
func WithTransTagV10(tag string) OptionV10 {
	return func(o *optionsV10) {
		o.transTag = tag
	}
}

// WithAddonV10 ...
func WithAddonV10(addon ...AddonV10) OptionV10 {
	return func(o *optionsV10) {
		o.regs = append(o.regs, addon...)
	}
}

// 私有扩展方法

// withCNMobile 检查中国手机号
func withCNMobile() OptionV10 {
	tag := "mobile"
	return func(o *optionsV10) {
		o.regs = append(o.regs, AddonV10{
			Tag: tag,
			ValidFn: func(fl validv10.FieldLevel) bool {
				// 中国手机号
				ok, _ := regexp.MatchString(`^[1-9][1-9][0-9]{9}$`, fl.Field().String())

				return ok
			},
			CallValidationEvenIfNull: []bool{},
			RegisterTransFn: func(utl ut.Translator) error {
				return utl.Add(tag, "{0}不正确", false)
			},
			TransFn: func(utl ut.Translator, fe validv10.FieldError) string {
				t, er := utl.T(tag, fe.Field())
				if er != nil {
					return ""
				}

				return t
			},
		})
	}
}

// withIDCARD 检查中国身份证号
func withIDCARD() OptionV10 {
	tag := "idcard"
	return func(o *optionsV10) {
		o.regs = append(o.regs, AddonV10{
			Tag: tag,
			ValidFn: func(fl validv10.FieldLevel) bool {
				// 中国身份证号
				ok, _ := regexp.MatchString(`(^\d{15}$)|(^\d{18}$)|(^\d{17}(\d|X|x)$)`, fl.Field().String())

				return ok
			},
			CallValidationEvenIfNull: []bool{},
			RegisterTransFn: func(utl ut.Translator) error {
				return utl.Add(tag, "{0}不正确", false)
			},
			TransFn: func(utl ut.Translator, fe validv10.FieldError) string {
				t, er := utl.T(tag, fe.Field())
				if er != nil {
					return ""
				}

				return t
			},
		})
	}
}

// NewV10 创建validator v10对象
func NewV10(opts ...OptionV10) (*Validate, error) {
	op := optionsV10{
		validateTag: "validate",
		transTag:    "label",
	}

	opts = append(
		opts,
		withCNMobile(), // 手机号
		withIDCARD(),   // 身份证号
	)

	for _, o := range opts {
		o(&op)
	}

	v := &Validate{
		valid: validv10.New(),
	}
	v.valid.SetTagName(op.validateTag)

	// 注册一个函数，获取struct tag里自定义的label作为字段名
	v.valid.RegisterTagNameFunc(func(field reflect.StructField) string {
		label := field.Tag.Get(op.transTag)
		if label == "" {
			return field.Name
		}

		return label
	})

	langZH := zh.New()
	uni := ut.New(langZH, langZH)
	trans, ok := uni.GetTranslator("zh")
	if !ok {
		return nil, ErrZHTranslatorNotFound
	}

	for _, reg := range op.regs {
		if err := v.valid.RegisterValidation(reg.Tag, reg.ValidFn, reg.CallValidationEvenIfNull...); err != nil {
			return nil, err
		}
		if err := v.valid.RegisterTranslation(reg.Tag, trans, reg.RegisterTransFn, reg.TransFn); err != nil {
			return nil, err
		}
	}

	// 注册翻译器
	if err := zhtrans.RegisterDefaultTranslations(v.valid, trans); err != nil {
		return nil, ErrZHTranslatorNotFound
	}

	v.trans = trans

	return v, nil
}

// Validate 默认验证器.
type Validate struct {
	valid *validv10.Validate
	trans ut.Translator
}

// ValidateStruct 如果接收到的类型是一个结构体或指向结构体的指针，则执行验证。
//
// 此方法默认会将错误结果进行翻译
func (v *Validate) ValidateStruct(obj any) (err error) {
	err = v.validateStruct(obj)
	if err != nil {
		errs, ok := err.(validv10.ValidationErrors)
		if !ok {
			return
		}
		err = ecodev1.ErrorFailed().WithMessage("validator error" + v.translate(errs))
	}

	return
}

// ValidateStructWithoutTrans 如果接收到的类型是一个结构体或指向结构体的指针，则执行验证。
func (v *Validate) ValidateStructWithoutTrans(obj any) error {
	return v.validateStruct(obj)
}

// validateStruct 如果接收到的类型是一个结构体或指向结构体的指针，则执行验证。
func (v *Validate) validateStruct(obj any) error {
	if kindOfData(obj) == reflect.Struct {
		//如果传递不合规则的值，则返回InvalidValidationError，否则返回nil。
		///如果返回err != nil，可通过err.(validator.ValidationErrors)来访问错误数组。
		if err := v.valid.Struct(obj); err != nil {
			return err
		}
	}

	return nil
}

// translate 翻译验证错误.
func (v *Validate) translate(errs validv10.ValidationErrors) string {
	errList := make([]string, len(errs))
	for _, e := range errs {
		// can translate each error one at a time.
		errList = append(errList, e.Translate(v.trans))
	}

	return strings.Join(errList, "|")
}

func kindOfData(data any) reflect.Kind {
	value := reflect.ValueOf(data)
	valueType := value.Kind()

	if valueType == reflect.Ptr {
		valueType = value.Elem().Kind()
	}

	return valueType
}
