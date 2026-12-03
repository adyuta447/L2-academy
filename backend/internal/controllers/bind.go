package controllers

import (
	"encoding/json"
	"errors"
	"io"
	"net/http"
	"reflect"
	"strings"
	"sync"

	"github.com/gin-gonic/gin"
	"github.com/gin-gonic/gin/binding"
	"github.com/go-playground/validator/v10"
	"github.com/l2-academy/backend/internal/jsend"
)

// registerJSONNames makes validator errors name fields after their json tag.
// It must run before the first validation, hence the Once in every bind call.
var registerJSONNames = sync.OnceFunc(func() {
	v, ok := binding.Validator.Engine().(*validator.Validate)
	if !ok {
		return
	}

	v.RegisterTagNameFunc(func(f reflect.StructField) string {
		name, _, _ := strings.Cut(f.Tag.Get("json"), ",")
		if name == "-" {
			return ""
		}

		return name
	})
})

// bindJSON binds and validates the body into dst. On failure it writes the
// 400/413/422 reply and returns false. An empty body is validated as an empty
// object, so required fields are reported as 422 rather than as broken JSON.
func bindJSON(c *gin.Context, dst any) bool {
	registerJSONNames()

	err := c.ShouldBindJSON(dst)
	if errors.Is(err, io.EOF) {
		err = binding.Validator.ValidateStruct(dst)
	}

	return replyBindError(c, err)
}

// bindOptionalJSON is bindJSON for endpoints whose body may be omitted entirely.
func bindOptionalJSON(c *gin.Context, dst any) bool {
	registerJSONNames()

	err := c.ShouldBindJSON(dst)
	if errors.Is(err, io.EOF) {
		return true
	}

	return replyBindError(c, err)
}

func replyBindError(c *gin.Context, err error) bool {
	if err == nil {
		return true
	}

	var (
		tooLarge   *http.MaxBytesError
		syntaxErr  *json.SyntaxError
		typeErr    *json.UnmarshalTypeError
		validation validator.ValidationErrors
	)

	switch {
	case errors.As(err, &tooLarge):
		jsend.FailMessage(c, http.StatusRequestEntityTooLarge, "The request body is too large.")
	case errors.As(err, &validation):
		jsend.Fail(c, http.StatusUnprocessableEntity, translateValidation(validation))
	case errors.As(err, &typeErr):
		// shortcut: Go's jsonv2-backed encoding/json (1.27) leaves Field empty when a custom
		// Unmarshaler (flex*) fails, so the key falls back to "body"; drop once go.mod targets it.
		field := typeErr.Field
		if field == "" {
			field = "body"
		}
		jsend.Fail(c, http.StatusUnprocessableEntity, gin.H{field: typeMessage(field, typeErr.Type)})
	case errors.As(err, &syntaxErr), errors.Is(err, io.ErrUnexpectedEOF):
		jsend.FailMessage(c, http.StatusBadRequest, "The request body is not valid JSON.")
	default:
		// Anything else is still a body the client got wrong; keep internals out of the reply.
		jsend.FailMessage(c, http.StatusBadRequest, "The request body is not valid JSON.")
	}

	return false
}

func typeMessage(field string, t reflect.Type) string {
	name := humanName(field)

	switch {
	case t == nil:
		return "The " + name + " field is invalid."
	case t.Kind() == reflect.String:
		return "The " + name + " field must be a string."
	case t.Kind() == reflect.Bool:
		return "The " + name + " field must be true or false."
	case t.Kind() >= reflect.Int && t.Kind() <= reflect.Float64:
		return "The " + name + " field must be a number."
	default:
		return "The " + name + " field has an invalid type."
	}
}

// humanName turns "password_confirmation" or "answers.0.question_id" into words.
func humanName(field string) string {
	if i := strings.LastIndex(field, "."); i >= 0 {
		field = field[i+1:]
	}

	return strings.ReplaceAll(field, "_", " ")
}

// translateValidation maps each failing field (first error wins) to a Laravel-style message.
func translateValidation(errs validator.ValidationErrors) map[string]string {
	out := make(map[string]string, len(errs))

	for _, fe := range errs {
		key := fieldKey(fe.Namespace())
		if _, seen := out[key]; !seen {
			out[key] = validationMessage(fe, humanName(key))
		}
	}

	return out
}

// fieldKey converts "Req.answers[0].question_id" to "answers.0.question_id".
func fieldKey(namespace string) string {
	_, path, _ := strings.Cut(namespace, ".")
	path = strings.NewReplacer("[", ".", "]", "").Replace(path)

	return path
}

func validationMessage(fe validator.FieldError, name string) string {
	unit := ""
	switch fe.Kind() {
	case reflect.String:
		unit = " characters"
	case reflect.Slice, reflect.Array, reflect.Map:
		unit = " items"
	}

	switch fe.Tag() {
	case "required":
		return "The " + name + " field is required."
	case "email":
		return "The " + name + " must be a valid email address."
	case "min":
		return "The " + name + " must be at least " + fe.Param() + unit + "."
	case "max":
		return "The " + name + " may not be greater than " + fe.Param() + unit + "."
	case "len":
		return "The " + name + " must be " + fe.Param() + unit + "."
	case "gte":
		return "The " + name + " must be greater than or equal to " + fe.Param() + unit + "."
	case "lte":
		return "The " + name + " must be less than or equal to " + fe.Param() + unit + "."
	case "oneof":
		return "The selected " + name + " is invalid."
	case "eqfield":
		return "The " + name + " does not match."
	case "url":
		return "The " + name + " must be a valid URL."
	case "numeric":
		return "The " + name + " must be a number."
	case "datetime":
		return "The " + name + " is not a valid date."
	default:
		return "The " + name + " is invalid."
	}
}
