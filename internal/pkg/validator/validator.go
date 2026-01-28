package validator

import (
	"github.com/go-playground/validator/v10"
)

func SetupValidator() *validator.Validate {
	v := validator.New()

	// Register your custom validator here
	// https://pkg.go.dev/github.com/go-playground/validator/v10#hdr-Custom_Validation_Functions

	return v
}
