package reqres

import (
	"errors"
	"reflect"
	"strings"
	"sync"

	"github.com/gin-gonic/gin/binding"
	"github.com/go-playground/locales/zh"
	ut "github.com/go-playground/universal-translator"
	"github.com/go-playground/validator/v10"
	zhtrans "github.com/go-playground/validator/v10/translations/zh"

	"github.com/ilaziness/gokit/base/errcode"
)

var (
	trans     ut.Translator
	transOnce sync.Once
	transErr  error
)

// InitBindingTrans 给 gin 默认校验器注册中文翻译。
// 字段名优先使用 json、form、uri 标签。
func InitBindingTrans() error {
	transOnce.Do(func() {
		transErr = registerBindingTrans()
	})
	return transErr
}

func registerBindingTrans() error {
	v, ok := binding.Validator.Engine().(*validator.Validate)
	if !ok {
		return errors.New("gin validator engine is not *validator.Validate")
	}
	v.RegisterTagNameFunc(func(fld reflect.StructField) string {
		for _, key := range []string{"json", "form", "uri"} {
			name := strings.SplitN(fld.Tag.Get(key), ",", 2)[0]
			if name != "" && name != "-" {
				return name
			}
		}
		return fld.Name
	})

	zhLocale := zh.New()
	uni := ut.New(zhLocale, zhLocale)
	t, ok := uni.GetTranslator(zhLocale.Locale())
	if !ok {
		return errors.New("get zh translator failed")
	}
	if err := zhtrans.RegisterDefaultTranslations(v, t); err != nil {
		return err
	}
	trans = t
	return nil
}

// TranslateBindError 把 gin binding 校验错误翻译成中文，并转为请求错误码。
// 非校验错误原样返回。
func TranslateBindError(err error) error {
	if err == nil {
		return nil
	}
	if InitBindingTrans() != nil {
		return err
	}
	verrs, ok := errors.AsType[validator.ValidationErrors](err)
	if !ok {
		return err
	}
	msgs := make([]string, 0, len(verrs))
	for _, fe := range verrs {
		msgs = append(msgs, fe.Translate(trans))
	}
	return errcode.NewCode(errcode.ReqErr.Code, strings.Join(msgs, "，"))
}
