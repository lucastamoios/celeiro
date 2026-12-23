package errors

import pkgerrors "github.com/catrutech/celeiro/pkg/errors"

// Common error definitions
var (
	ErrEmailRequired                 = pkgerrors.New("email is required")
	ErrEmailFormatInvalid            = pkgerrors.New("email format is invalid")
	ErrCodeRequired                  = pkgerrors.New("code is required")
	ErrCodeFormatInvalid             = pkgerrors.New("code must be 4 digits")
	ErrInvalidJSONSyntax             = pkgerrors.New("invalid JSON syntax")
	ErrInvalidJSONType               = pkgerrors.New("invalid JSON type")
	ErrUnauthorized                  = pkgerrors.New("unauthorized")
	ErrMissingRequiredFields         = pkgerrors.New("missing required fields")
	ErrInvalidFormat                 = pkgerrors.New("invalid format")
	ErrInvalidSession                = pkgerrors.New("invalid session")
	ErrActivationFailed              = pkgerrors.New("activation failed")
	ErrInvalidCode                   = pkgerrors.New("invalid code")
	ErrInvalidRequestBody            = pkgerrors.New("invalid request body")
	ErrInvalidCredentials            = pkgerrors.New("invalid credentials")
	ErrEmailNotVerified              = pkgerrors.New("email not verified")
	ErrMonthClosed                   = pkgerrors.New("month is closed")
	ErrUserAlreadyExists             = pkgerrors.New("user already exists")
	ErrInviteNotFound                = pkgerrors.New("invite not found")
	ErrInviteExpired                 = pkgerrors.New("invite has expired")
	ErrInviteAlreadyAccepted         = pkgerrors.New("invite has already been accepted")
	ErrInvalidToken                  = pkgerrors.New("invalid or expired token")
	ErrRecaptchaFailed               = pkgerrors.New("recaptcha verification failed")
	ErrSavingsGoalNameExists         = pkgerrors.New("savings goal name already exists")
	ErrPatternRetroactiveUnsupported = pkgerrors.New("ignore patterns cannot be applied retroactively")

	// Transaction pattern draft errors
	ErrTransactionCategoryRequired    = pkgerrors.New("transaction has no category")
	ErrTransactionDescriptionRequired = pkgerrors.New("transaction has no usable description")

	// API token errors
	ErrAPITokenNotFound         = pkgerrors.New("API token not found")
	ErrAPITokenRouteForbidden   = pkgerrors.New("API tokens are only accepted on financial routes")
	ErrInsufficientScope        = pkgerrors.New("API token does not have the required scope")
	ErrOrganizationAccessDenied = pkgerrors.New("organization access denied")

	ErrTagNotFound          = pkgerrors.New("tag not found")
	ErrCategoryNotFound     = pkgerrors.New("category not found")
	ErrCategoryTypeMismatch = pkgerrors.New("category type does not match transaction type")

	// Planned entry errors
	ErrPlannedEntryNotFound = pkgerrors.New("planned entry not found")
)

func NewInvalidTimeFormatError(field string) error {
	return pkgerrors.Wrap(ErrInvalidFormat, "invalid %s format", field)
}

func NewErrActivationFailed(msg string) error {
	return pkgerrors.Wrap(ErrActivationFailed, "%s", msg)
}
