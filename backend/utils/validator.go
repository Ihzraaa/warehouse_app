package utils

import (
	"encoding/json"
	"net/http"

	"github.com/go-playground/validator/v10"
)

var validate *validator.Validate

func init() {
	validate = validator.New()
}

// ValidateStruct validates a struct using validator tags
func ValidateStruct(s interface{}) error {
	return validate.Struct(s)
}

// ValidateAndRespond validates a struct and responds with error if validation fails
func ValidateAndRespond(w http.ResponseWriter, s interface{}) bool {
	if err := ValidateStruct(s); err != nil {
		validationErrors := make(map[string]string)
		
		for _, err := range err.(validator.ValidationErrors) {
			field := err.Field()
			tag := err.Tag()
			
			switch tag {
			case "required":
				validationErrors[field] = field + " is required"
			case "email":
				validationErrors[field] = field + " must be a valid email"
			case "min":
				validationErrors[field] = field + " must be at least " + err.Param() + " characters"
			case "max":
				validationErrors[field] = field + " must be at most " + err.Param() + " characters"
			case "gt":
				validationErrors[field] = field + " must be greater than " + err.Param()
			case "gte":
				validationErrors[field] = field + " must be greater than or equal to " + err.Param()
			default:
				validationErrors[field] = field + " is invalid"
			}
		}

		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(http.StatusBadRequest)
		json.NewEncoder(w).Encode(map[string]interface{}{
			"status":  "error",
			"message": "Validation failed",
			"errors":  validationErrors,
		})
		return false
	}
	return true
}
