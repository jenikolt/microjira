// handler.go builds the /api/v1 pipeline of A-7: the no-store cache header, the
// contract validator and the generated std-http router in front of the strict
// server (internal/apigen).
package httpapi

import (
	"context"
	"errors"
	"fmt"
	"log/slog"
	"net/http"
	"sync"

	"github.com/getkin/kin-openapi/openapi3filter"
	nethttpmiddleware "github.com/oapi-codegen/nethttp-middleware"

	"microjira/internal/apigen"
)

// baseURL is the one mount point of the API (A-7). The kin-openapi router
// matches the full path, so the generated mux carries no separate prefix.
const baseURL = "/api/v1"

// NewHandler wraps the strict server into the /api/v1 handler of the Instance,
// outermost layer first: no-store, validator, generated mux, strict handler.
// It fails only when the embedded spec cannot be loaded, which means a broken
// build.
func NewHandler(s *Server) (http.Handler, error) {
	spec, err := apigen.GetSwagger()
	if err != nil {
		return nil, fmt.Errorf("load embedded spec: %w", err)
	}

	registerFileBodyDecoders()

	validator := nethttpmiddleware.OapiRequestValidatorWithOptions(spec, &nethttpmiddleware.Options{
		Options: openapi3filter.Options{
			// The session middleware of 007 does the real check. Without a
			// no-op here every cookie-secured operation fails with
			// ErrAuthenticationServiceMissing (A-7).
			AuthenticationFunc: func(context.Context, *openapi3filter.AuthenticationInput) error {
				return nil
			},
			MultiError: true,
		},
		ErrorHandlerWithOpts:  validationErrorHandler,
		SilenceServersWarning: true,
	})

	strict := apigen.NewStrictHandlerWithOptions(s, nil, apigen.StrictHTTPServerOptions{
		RequestErrorHandlerFunc:  requestErrorHandler,
		ResponseErrorHandlerFunc: responseErrorHandler,
	})

	router := apigen.HandlerWithOptions(strict, apigen.StdHTTPServerOptions{
		BaseURL:          baseURL,
		ErrorHandlerFunc: paramErrorHandler,
	})

	// The upload route reads its own multipart body: the validator decodes a
	// part by the client Content-Type and answers 400 for an unregistered one
	// (AC-6 `unregistered_part_type`), while the contract says the client type
	// is ignored (api/openapi.yaml uploadAttachment). LimitUploadBody still
	// bounds the body in front of both branches.
	pipeline := http.NewServeMux()
	pipeline.Handle(baseURL+"/", validator(router))
	pipeline.Handle("POST "+baseURL+"/tasks/{taskId}/attachments", router)

	// The archive download lifts its write deadline here, inside the session
	// middleware of 007 and in front of noStore (P-21).
	return clearWriteDeadline(noStore(pipeline)), nil
}

// noStore sets Cache-Control: no-store before the next handler runs; a handler
// may overwrite it again (A-7; 017 does so for Attachments).
func noStore(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Cache-Control", "no-store")
		next.ServeHTTP(w, r)
	})
}

// validationErrorHandler turns the validator's verdict into one Problem (A-7):
// 404 for an unknown path or a method the path does not have, 400 for a request
// the contract rejects, 500 for anything else. A body the upload limit cut short
// is the 413 of A-12 even when the validator noticed it first.
func validationErrorHandler(_ context.Context, err error, w http.ResponseWriter, r *http.Request, opts nethttpmiddleware.ErrorHandlerOpts) {
	var tooLarge *http.MaxBytesError

	if errors.As(err, &tooLarge) {
		WriteProblem(w, r, NewError(http.StatusRequestEntityTooLarge, apigen.ErrorCodePayloadTooLarge))

		return
	}

	switch opts.StatusCode {
	case http.StatusNotFound:
		WriteProblem(w, r, NotFound())
	case http.StatusBadRequest:
		WriteProblem(w, r, problemFromValidation(err))
	default:
		slog.ErrorContext(r.Context(), "api validation", "method", r.Method, "path", r.URL.Path, "err", err)
		WriteProblem(w, r, NewError(http.StatusInternalServerError, apigen.ErrorCodeInternal))
	}
}

// requestErrorHandler answers a body the generated strict handler could not
// decode. The validator normally rejects such a request first, so no field
// codes are known here (A-7).
func requestErrorHandler(w http.ResponseWriter, r *http.Request, _ error) {
	WriteProblem(w, r, Validation(nil))
}

// responseErrorHandler answers the error a handler returned (A-7).
func responseErrorHandler(w http.ResponseWriter, r *http.Request, err error) {
	WriteProblem(w, r, err)
}

// paramErrorHandler answers the path and query binding errors of the generated
// mux. The validator normally rejects such a request first, so this is the
// second line of defence (A-7).
func paramErrorHandler(w http.ResponseWriter, r *http.Request, err error) {
	var (
		required      *apigen.RequiredParamError
		invalidFormat *apigen.InvalidParamFormatError
		unmarshaling  *apigen.UnmarshalingParamError
		tooMany       *apigen.TooManyValuesForParamError
	)

	var (
		name string
		code apigen.FieldCode
	)

	switch {
	case errors.As(err, &required):
		name, code = required.ParamName, apigen.FieldCodeRequired
	case errors.As(err, &invalidFormat):
		name, code = invalidFormat.ParamName, apigen.FieldCodeInvalidFormat
	case errors.As(err, &unmarshaling):
		name, code = unmarshaling.ParamName, apigen.FieldCodeInvalidFormat
	case errors.As(err, &tooMany):
		name, code = tooMany.ParamName, apigen.FieldCodeInvalidFormat
	default:
		WriteProblem(w, r, Validation(nil))

		return
	}

	WriteProblem(w, r, Validation(map[string]apigen.FieldCode{name: code}))
}

// fileBodyDecodersOnce guards the one-time registration of the A-12 body types.
var fileBodyDecodersOnce sync.Once

// registerFileBodyDecoders tells the validator how to read an image upload
// (A-7, A-12). Without it the multipart part is not decoded, and the request is
// rejected with 400 before the handler can answer 415.
func registerFileBodyDecoders() {
	fileBodyDecodersOnce.Do(func() {
		for _, contentType := range []string{
			"image/png",
			"image/jpeg",
			"image/gif",
			"image/webp",
			"application/octet-stream",
		} {
			openapi3filter.RegisterBodyDecoder(contentType, openapi3filter.FileBodyDecoder)
		}
	})
}
