// validation.go is the only place that maps a request-validator error to the
// field codes of A-7 (D5); later tasks never re-implement it.
package httpapi

import (
	"errors"
	"strings"

	"github.com/getkin/kin-openapi/openapi3"
	"github.com/getkin/kin-openapi/openapi3filter"

	"microjira/internal/apigen"
)

// SchemaField values of kin-openapi that the D5 table names.
const (
	schemaFieldRequired         = "required"
	schemaFieldMinLength        = "minLength"
	schemaFieldMaxLength        = "maxLength"
	schemaFieldMinItems         = "minItems"
	schemaFieldMaxItems         = "maxItems"
	schemaFieldMinimum          = "minimum"
	schemaFieldMaximum          = "maximum"
	schemaFieldExclusiveMinimum = "exclusiveMinimum"
	schemaFieldExclusiveMaximum = "exclusiveMaximum"
)

// problemFromValidation maps the error tree of the request validator to one 400
// validation_failed Problem. A request the contract rejects without naming a
// field — a missing or malformed body, a wrong media type, a root-level schema
// error — carries no `errors` member.
func problemFromValidation(err error) *Error {
	fields := make(map[string]apigen.FieldCode)

	// With MultiError the validator reports every bad parameter and the bad
	// body of one request in one openapi3.MultiError.
	var multi openapi3.MultiError

	if errors.As(err, &multi) {
		for _, item := range multi {
			addRequestError(item, fields)
		}
	} else {
		addRequestError(err, fields)
	}

	if len(fields) == 0 {
		return Validation(nil)
	}

	return Validation(fields)
}

// addRequestError maps the error the validator reports for one parameter or for
// the body of one request.
func addRequestError(err error, fields map[string]apigen.FieldCode) {
	var reqErr *openapi3filter.RequestError

	if !errors.As(err, &reqErr) {
		return
	}

	if reqErr.Parameter == nil {
		addBodyFields(reqErr.Err, fields)

		return
	}

	addParameterField(reqErr, fields)
}

// addParameterField maps one bad query, path, header or cookie parameter. A
// parameter is a scalar, so one field code describes it.
func addParameterField(reqErr *openapi3filter.RequestError, fields map[string]apigen.FieldCode) {
	name := reqErr.Parameter.Name

	if errors.Is(reqErr.Err, openapi3filter.ErrInvalidRequired) ||
		errors.Is(reqErr.Err, openapi3filter.ErrInvalidEmptyValue) {
		setField(fields, name, apigen.FieldCodeRequired)

		return
	}

	var schemaErr *openapi3.SchemaError

	if errors.As(reqErr.Err, &schemaErr) {
		setField(fields, name, schemaFieldCode(schemaErr))

		return
	}

	// Anything else is a parse error: `?limit=abc` and `2026-13-01` land here.
	setField(fields, name, apigen.FieldCodeInvalidFormat)
}

// addBodyFields walks the schema errors of one request body and names every bad
// field by its JSON pointer. A body the validator could not even parse, or one
// that fails at its root, names no field.
func addBodyFields(err error, fields map[string]apigen.FieldCode) {
	var multi openapi3.MultiError

	if errors.As(err, &multi) {
		for _, item := range multi {
			addBodyFields(item, fields)
		}

		return
	}

	var schemaErr *openapi3.SchemaError

	if !errors.As(err, &schemaErr) {
		return
	}

	pointer := schemaErr.JSONPointer()
	if len(pointer) == 0 {
		return
	}

	setField(fields, strings.Join(pointer, "."), schemaFieldCode(schemaErr))
}

// schemaFieldCode maps one openapi3.SchemaError to the field code of A-7.
func schemaFieldCode(schemaErr *openapi3.SchemaError) apigen.FieldCode {
	switch schemaErr.SchemaField {
	case schemaFieldRequired:
		return apigen.FieldCodeRequired
	case schemaFieldMaxLength, schemaFieldMaxItems:
		return apigen.FieldCodeTooLong
	case schemaFieldMinLength:
		// Every minLength of the contract is 1, so an empty value is a missing
		// one; anything else is a range problem.
		if value, ok := schemaErr.Value.(string); ok && value == "" {
			return apigen.FieldCodeRequired
		}

		return apigen.FieldCodeOutOfRange
	case schemaFieldMinimum, schemaFieldMaximum,
		schemaFieldExclusiveMinimum, schemaFieldExclusiveMaximum, schemaFieldMinItems:
		return apigen.FieldCodeOutOfRange
	default:
		// pattern, format, enum, type, nullable and every later keyword.
		return apigen.FieldCodeInvalidFormat
	}
}

// setField keeps the first code of a field: with MultiError the validator may
// report several reasons for the same one.
func setField(fields map[string]apigen.FieldCode, name string, code apigen.FieldCode) {
	if _, ok := fields[name]; !ok {
		fields[name] = code
	}
}
