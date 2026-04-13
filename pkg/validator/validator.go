package validator

import (
	"errors"

	"regexp"
	"strings"

	v10 "github.com/go-playground/validator/v10"
)

func RegisterOnValidator(v *v10.Validate) {
	registerCustomValidators(v)
	registerAliases(v)
}

func registerAliases(v *v10.Validate) {
	v.RegisterAlias("safe_email", "email")
}

func registerCustomValidators(v *v10.Validate) {
	htmlTagRegex := regexp.MustCompile(`<[^>]+>`)
	v.RegisterValidation("no_html", func(fl v10.FieldLevel) bool {
		value := fl.Field().String()
		return !htmlTagRegex.MatchString(value)
	})

	alphanumspaceRegex := regexp.MustCompile(`^[a-zA-Z0-9\s]+$`)
	v.RegisterValidation("alphanumspace", func(fl v10.FieldLevel) bool {
		value := fl.Field().String()
		return alphanumspaceRegex.MatchString(value)
	})
}

func FieldErrors(err error) map[string]string {
	if err == nil {
		return nil
	}
	var verrs v10.ValidationErrors
	if !errors.As(err, &verrs) {
		return nil
	}
	out := make(map[string]string, len(verrs))
	for _, fe := range verrs {
		key := strings.ToLower(fe.StructField())
		if _, exists := out[key]; exists {
			continue
		}
		out[key] = validationMessage(fe)
	}
	return out
}

func validationMessage(fe v10.FieldError) string {
	switch strings.TrimSpace(fe.Tag()) {
	case "required":
		return "required"
	case "email", "safe_email":
		return "must be a valid email"
	case "alphanum", "alphanumspace", "alphaspace":
		return "invalid format"
	case "no_html":
		return "must not contain HTML"
	case "https_url", "safe_url":
		return "must be a valid HTTPS URL"
	case "numeric":
		return "must be numeric"
	case "min":
		return "is too short"
	case "max":
		return "is too long"
	default:
		return "is invalid"
	}
}
