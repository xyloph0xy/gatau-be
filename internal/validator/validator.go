package validator

import (
	"bytes"
	"fmt"
	"regexp"
	"strings"

	"github.com/go-playground/validator/v10"
)

func NewValidator() *Validator {
	return &Validator{Validator: validator.New()}
}

type Validator struct {
	Validator *validator.Validate
}

func (v Validator) Validate(i interface{}) (err error) {
	err = v.Validator.Struct(i)

	return
}

func ValidationErrors(err error) (message map[string]interface{}) {
	ve, ok := err.(validator.ValidationErrors)
	if !ok {
		return
	}

	message = make(map[string]interface{})

	for _, e := range ve {
		fieldName := convertToSnakeCase(e.Field())

		switch e.Tag() {
		case "datetime":
			message[fieldName] = fmt.Sprintf("Field %s must be date & time", convertToSpaceSeparated(e.Field()))
		case "email":
			message[fieldName] = "Input must be a valid email address"
		case "max":
			message[fieldName] = fmt.Sprintf("Field %s must be less than %s", convertToSpaceSeparated(e.Field()), e.Param())
		case "min":
			message[fieldName] = fmt.Sprintf("Field %s must be more than %s", convertToSpaceSeparated(e.Field()), e.Param())
		case "required":
			message[fieldName] = fmt.Sprintf("Field %s can not be empty!", convertToSpaceSeparated(e.Field()))
		case "oneof":
			message[fieldName] = fmt.Sprintf("Field %s must be one of [%s]", convertToSpaceSeparated(e.Field()), e.Param())
		default:
			message[fieldName] = fmt.Sprintf("Validation failed on field %s for tag %s", convertToSpaceSeparated(e.Field()), e.Tag())
		}
	}

	return
}

// converts a CamelCase string to snake_case.
func convertToSnakeCase(s string) string {
	// Add an underscore before a capital letter that is preceded by a lowercase letter.
	s = regexp.MustCompile("([a-z0-9])([A-Z])").ReplaceAllString(s, "${1}_${2}")

	// Add an underscore before a capital letter that is preceded by another capital letter
	// and followed by a lowercase letter.
	s = regexp.MustCompile("([A-Z])([A-Z][a-z])").ReplaceAllString(s, "${1}_${2}")

	return strings.ToLower(s)
}

// converts a CamelCase string to a space-separated string.
func convertToSpaceSeparated(s string) string {
	var buffer bytes.Buffer
	for i, r := range s {
		// Add a space before a capital letter, except for the first one.
		if i > 0 && r >= 'A' && r <= 'Z' {
			buffer.WriteRune(' ')
		}

		buffer.WriteRune(r)
	}

	return buffer.String()
}
