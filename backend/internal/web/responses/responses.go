package responses

import (
	"encoding/json"
	"github.com/catrutech/celeiro/pkg/logging"
	"net/http"
	"reflect"
	"strings"

	"github.com/catrutech/celeiro/internal/errors"
	database "github.com/catrutech/celeiro/pkg/database/persistent"
	pkgerrors "github.com/catrutech/celeiro/pkg/errors"
)

type APIResponse[T any] struct {
	Message string `json:"message,omitempty"`
	Code    string `json:"code,omitempty"`
	Status  int    `json:"status"`
	Error   error  `json:"-"`
	Data    T      `json:"data,omitempty"`
}

// ErrorMapping defines how errors map to HTTP responses
type ErrorMapping struct {
	Status int
	Code   string
}

// errorMappings maps specific error values to their HTTP responses
var errorMappings = map[error]ErrorMapping{
	errors.ErrEmailRequired:                  {Status: http.StatusBadRequest, Code: "EMAIL_REQUIRED"},
	errors.ErrEmailFormatInvalid:             {Status: http.StatusBadRequest, Code: "EMAIL_FORMAT_INVALID"},
	errors.ErrCodeRequired:                   {Status: http.StatusBadRequest, Code: "CODE_REQUIRED"},
	errors.ErrCodeFormatInvalid:              {Status: http.StatusBadRequest, Code: "CODE_FORMAT_INVALID"},
	errors.ErrInvalidRequestBody:             {Status: http.StatusBadRequest, Code: "INVALID_REQUEST_BODY"},
	errors.ErrInvalidJSONSyntax:              {Status: http.StatusBadRequest, Code: "INVALID_JSON_SYNTAX"},
	errors.ErrInvalidJSONType:                {Status: http.StatusBadRequest, Code: "INVALID_JSON_TYPE"},
	errors.ErrUnauthorized:                   {Status: http.StatusUnauthorized, Code: "UNAUTHORIZED"},
	errors.ErrMissingRequiredFields:          {Status: http.StatusBadRequest, Code: "MISSING_REQUIRED_FIELDS"},
	errors.ErrInvalidFormat:                  {Status: http.StatusBadRequest, Code: "INVALID_FORMAT"},
	errors.ErrInvalidSession:                 {Status: http.StatusUnauthorized, Code: "INVALID_SESSION"},
	errors.ErrEmailNotVerified:               {Status: http.StatusForbidden, Code: "EMAIL_NOT_VERIFIED"},
	errors.ErrMonthClosed:                    {Status: http.StatusConflict, Code: "MONTH_CLOSED"},
	errors.ErrActivationFailed:               {Status: http.StatusUnauthorized, Code: "ACTIVATION_FAILED"},
	errors.ErrInvalidCode:                    {Status: http.StatusUnauthorized, Code: "INVALID_CODE"},
	errors.ErrRecaptchaFailed:                {Status: http.StatusBadRequest, Code: "RECAPTCHA_FAILED"},
	errors.ErrSavingsGoalNameExists:          {Status: http.StatusConflict, Code: "SAVINGS_GOAL_NAME_EXISTS"},
	errors.ErrPatternRetroactiveUnsupported:  {Status: http.StatusBadRequest, Code: "PATTERN_RETROACTIVE_UNSUPPORTED"},
	errors.ErrTransactionCategoryRequired:    {Status: http.StatusBadRequest, Code: "TRANSACTION_CATEGORY_REQUIRED"},
	errors.ErrTransactionDescriptionRequired: {Status: http.StatusBadRequest, Code: "TRANSACTION_DESCRIPTION_REQUIRED"},
	errors.ErrAPITokenNotFound:               {Status: http.StatusNotFound, Code: "API_TOKEN_NOT_FOUND"},
	errors.ErrAPITokenRouteForbidden:         {Status: http.StatusForbidden, Code: "API_TOKEN_ROUTE_FORBIDDEN"},
	errors.ErrInsufficientScope:              {Status: http.StatusForbidden, Code: "INSUFFICIENT_SCOPE"},
	errors.ErrOrganizationAccessDenied:       {Status: http.StatusForbidden, Code: "ORGANIZATION_ACCESS_DENIED"},
	errors.ErrTagNotFound:                    {Status: http.StatusNotFound, Code: "TAG_NOT_FOUND"},
	errors.ErrCategoryNotFound:               {Status: http.StatusNotFound, Code: "CATEGORY_NOT_FOUND"},
	errors.ErrCategoryTypeMismatch:           {Status: http.StatusBadRequest, Code: "CATEGORY_TYPE_MISMATCH"},
	errors.ErrPlannedEntryNotFound:           {Status: http.StatusNotFound, Code: "PLANNED_ENTRY_NOT_FOUND"},
}

func NewSuccess[T any](data T, w http.ResponseWriter, status ...int) {
	statusCode := http.StatusOK
	if len(status) > 0 {
		statusCode = status[0]
	}

	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(statusCode)

	jsonData, err := json.Marshal(APIResponse[any]{
		Status: statusCode,
		Data:   presentData(data),
	})
	if err != nil {
		panic(pkgerrors.Wrap(err, "failed to marshal response"))
	}
	w.Write(jsonData)
}

// presentData keeps empty collections in the envelope ("data": []), as the OpenAPI
// contract requires. Only nil values are omitted.
func presentData(data any) any {
	value := reflect.ValueOf(data)
	switch value.Kind() {
	case reflect.Slice, reflect.Map, reflect.Pointer:
		if value.IsNil() {
			return nil
		}
	}
	return data
}

func NewError(w http.ResponseWriter, err error) {
	apiErr := newAPIError(err)

	// This error will be logged in the middleware
	if rw, ok := w.(*logging.ResponseWriter); ok {
		var e *pkgerrors.BaseError
		if pkgerrors.As(err, &e) {
			rw.SetError(e)
		} else {
			rw.SetError(pkgerrors.Wrap(err, "error raised by handler").(*pkgerrors.BaseError))
		}
	}

	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(apiErr.Status)
	if jsonErr := json.NewEncoder(w).Encode(apiErr); jsonErr != nil {
		panic(pkgerrors.Wrap(jsonErr, "failed to encode error response"))
	}
}

// DescribeError returns the public code and message of an error, for responses that
// report failures per item instead of failing the whole request.
func DescribeError(err error) (code, message string) {
	apiErr := newAPIError(err)
	return apiErr.Code, apiErr.Message
}

func newAPIError(err error) APIResponse[any] {
	// Check direct error mapping first
	if mapping, exists := errorMappings[err]; exists {
		return APIResponse[any]{
			Message: err.Error(),
			Status:  mapping.Status,
			Code:    mapping.Code,
			Error:   err,
		}
	}

	// Check for wrapped errors using errors.Is
	for baseErr, mapping := range errorMappings {
		if pkgerrors.Is(err, baseErr) {
			return APIResponse[any]{
				Message: err.Error(),
				Status:  mapping.Status,
				Code:    mapping.Code,
				Error:   err,
			}
		}
	}

	// Check for JSON errors using errors.As (no reflection!)
	var syntaxErr *json.SyntaxError
	if pkgerrors.As(err, &syntaxErr) {
		return APIResponse[any]{
			Message: errors.ErrInvalidJSONSyntax.Error(),
			Status:  http.StatusBadRequest,
			Code:    "INVALID_JSON_SYNTAX",
			Error:   err,
		}
	}

	var typeErr *json.UnmarshalTypeError
	if pkgerrors.As(err, &typeErr) {
		return APIResponse[any]{
			Message: errors.ErrInvalidJSONType.Error(),
			Status:  http.StatusBadRequest,
			Code:    "INVALID_JSON_TYPE",
			Error:   err,
		}
	}

	var databaseErr *database.PgDetailedError
	if pkgerrors.As(err, &databaseErr) && databaseErr.Code == "NO_ROWS" && strings.Contains(databaseErr.Query, "financial.") {
		return APIResponse[any]{
			Message: "Resource not found",
			Status:  http.StatusNotFound,
			Code:    "NOT_FOUND",
			Error:   err,
		}
	}
	if pkgerrors.As(err, &databaseErr) && databaseErr.Code == "P0001" && databaseErr.Message == errors.ErrMonthClosed.Error() {
		mapping := errorMappings[errors.ErrMonthClosed]
		return APIResponse[any]{
			Message: errors.ErrMonthClosed.Error(),
			Status:  mapping.Status,
			Code:    mapping.Code,
			Error:   err,
		}
	}

	// Default to internal server error
	return APIResponse[any]{
		Message: "An unexpected error occurred",
		Status:  http.StatusInternalServerError,
		Code:    "INTERNAL_SERVER_ERROR",
		Error:   err,
	}
}
