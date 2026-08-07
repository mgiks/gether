package validate

import (
	"errors"
	"fmt"
	"reflect"
	"strings"
	"sync"
	"unicode"

	"github.com/go-playground/validator/v10"
)

var (
	v    *validator.Validate
	once sync.Once
)

type ValidationErr struct {
	Field string `json:"field"`
	Msg   string `json:"message"`
}

func Struct(s any) []ValidationErr {
	once.Do(func() {
		v = validator.New(validator.WithRequiredStructEnabled(), validator.WithTagNameFuncBlankOmit())
		v.RegisterValidation("haslowercase", validateHasLowerCase)
		v.RegisterValidation("hasuppercase", validateHasUpperCase)
		v.RegisterValidation("hasdigit", validateHasDigit)
		v.RegisterValidation("hasspecialchar", validateHasSpecialChar)
		v.RegisterTagNameFunc(func(field reflect.StructField) string {
			name := strings.SplitN(field.Tag.Get("json"), ",", 2)[0]
			if name == "-" {
				return ""
			}
			return name
		})
	})

	err := v.Struct(s)
	if err == nil {
		return nil
	}

	errs := []ValidationErr{}

	var ve validator.ValidationErrors
	if errors.As(err, &ve) {
		for _, e := range ve {
			errs = append(errs, ValidationErr{
				Field: e.Field(),
				Msg:   msgForTag(e),
			})
		}
	} else {
		errs = append(errs, ValidationErr{Msg: err.Error()})
	}

	return errs
}

func msgForTag(fe validator.FieldError) string {
	switch fe.Tag() {
	case "required":
		return "field is required"
	case "email":
		return "invalid email"
	case "printascii":
		return "field must use only printable ASCII"
	case "max":
		return fmt.Sprintf("field is too long (max=%v)", fe.Param())
	case "min":
		return fmt.Sprintf("field is too short (min=%v)", fe.Param())
	case "haslowercase":
		return "must contain at least one lower case character"
	case "hasuppercase":
		return "must contain at least one upper case character"
	case "hasdigit":
		return "must contain at least one digit"
	case "hasspecialchar":
		return `must contain at least one special character(!"#$%&'()*+,-./:;<=>?@[\]^_{|}~` + "`)"
	}

	return fe.Error()
}

func validateHasLowerCase(fl validator.FieldLevel) bool {
	for _, c := range fl.Field().String() {
		if unicode.IsLower(c) {
			return true
		}
	}
	return false
}

func validateHasUpperCase(fl validator.FieldLevel) bool {
	for _, c := range fl.Field().String() {
		if unicode.IsUpper(c) {
			return true
		}
	}
	return false
}

func validateHasDigit(fl validator.FieldLevel) bool {
	for _, c := range fl.Field().String() {
		if unicode.IsDigit(c) {
			return true
		}
	}
	return false
}

func validateHasSpecialChar(fl validator.FieldLevel) bool {
	for _, c := range fl.Field().String() {
		if isSpecialChar(c) {
			fmt.Println(c)
			return true
		}
	}
	return false
}

// All characters from https://owasp.org/www-community/password-special-characters, except for space:
// !"#$%&'()*+,-./:;<=>?@[\]^_{|}~`
func isSpecialChar(r rune) bool {
	return 0x0021 <= r && r <= 0x002F || 0x003A <= r && r <= 0x0040 || 0x005B <= r && r <= 0x0060 || 0x007B <= r && r <= 0x007E
}
