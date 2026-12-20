package stylepack

import (
	"github.com/campusos/CampusOS/internal/safehtml"
)

func (r *ValidationResult) finish() ValidationResult {
	r.Valid = len(r.Errors) == 0
	if !r.Valid {
		r.DeliveryStatus = DeliveryStatusInvalid
	} else if r.DeliveryStatus == "" {
		r.DeliveryStatus = DeliveryStatusValid
	}
	if r.Errors == nil {
		r.Errors = []string{}
	}
	if r.Warnings == nil {
		r.Warnings = []string{}
	}
	if r.Issues == nil {
		r.Issues = []ValidationIssue{}
	}
	return *r
}

func (r *ValidationResult) addError(message string) {
	r.Errors = append(r.Errors, message)
}

func (r *ValidationResult) addWarning(message string) {
	r.Warnings = append(r.Warnings, message)
}

func (r *ValidationResult) addDeliveryError(code, file, viewport, message string) {
	r.addError(message)
	r.Issues = append(r.Issues, ValidationIssue{Code: code, Message: message, File: file, Viewport: viewport})
}

func (r *ValidationResult) addDeliveryWarning(code, file, viewport, message string) {
	r.addWarning(message)
	r.Issues = append(r.Issues, ValidationIssue{Code: code, Message: message, File: file, Viewport: viewport})
}

func (r *ValidationResult) addSafeHTMLPrefixed(prefix string, result safehtml.ValidationResult) {
	for _, message := range result.Errors {
		r.addError(prefix + message)
	}
	for _, message := range result.Warnings {
		r.addWarning(prefix + message)
	}
}

func (r *ValidationResult) addPrefixed(prefix string, result ValidationResult) {
	for _, message := range result.Errors {
		r.addError(prefix + message)
	}
	for _, message := range result.Warnings {
		r.addWarning(prefix + message)
	}
}
