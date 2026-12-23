package accounts

import (
	"context"
	"crypto/rand"
	"crypto/sha256"
	"database/sql"
	"encoding/base64"
	"encoding/hex"
	"slices"
	"strings"
	"time"
	"unicode/utf8"

	"github.com/catrutech/celeiro/internal/errors"
	pkgerrors "github.com/catrutech/celeiro/pkg/errors"
	"github.com/lib/pq"
)

// APITokenPrefix distinguishes API tokens from session tokens.
const APITokenPrefix = "celeiro_pat_"

const (
	apiTokenRandomBytes   = 32
	apiTokenNameMaxLength = 100
)

type APITokenScope string

const (
	APITokenScopeFinancialRead  APITokenScope = "financial:read"
	APITokenScopeFinancialWrite APITokenScope = "financial:write"
)

func (s APITokenScope) IsValid() bool {
	return s == APITokenScopeFinancialRead || s == APITokenScopeFinancialWrite
}

type AccountsAPITokens interface {
	CreateAPIToken(ctx context.Context, input CreateAPITokenInput) (CreateAPITokenOutput, error)
	GetAPITokens(ctx context.Context, input GetAPITokensInput) ([]APIToken, error)
	RevokeAPIToken(ctx context.Context, input RevokeAPITokenInput) error
	AuthenticateAPIToken(ctx context.Context, input AuthenticateAPITokenInput) (APITokenAuthentication, error)
}

// APIToken never carries the secret, which is only returned when the token is created.
type APIToken struct {
	APITokenID     int
	UserID         int
	OrganizationID int
	Name           string
	Scopes         []APITokenScope
	CreatedAt      time.Time
	LastUsedAt     *time.Time
}

func (t APIToken) FromModel(model *APITokenModel) APIToken {
	scopes := make([]APITokenScope, len(model.Scopes))
	for i, scope := range model.Scopes {
		scopes[i] = APITokenScope(scope)
	}
	return APIToken{
		APITokenID:     model.APITokenID,
		UserID:         model.UserID,
		OrganizationID: model.OrganizationID,
		Name:           model.Name,
		Scopes:         scopes,
		CreatedAt:      model.CreatedAt,
		LastUsedAt:     model.LastUsedAt,
	}
}

func (t APIToken) HasScope(scope APITokenScope) bool {
	return slices.Contains(t.Scopes, scope)
}

// CreateAPIToken

type CreateAPITokenInput struct {
	UserID         int
	OrganizationID int
	Name           string
	Scopes         []APITokenScope
}

type CreateAPITokenOutput struct {
	APIToken APIToken
	Token    string // plain secret; not recoverable afterwards
}

func (s *service) CreateAPIToken(ctx context.Context, input CreateAPITokenInput) (CreateAPITokenOutput, error) {
	name := strings.TrimSpace(input.Name)
	if name == "" || len(input.Scopes) == 0 {
		return CreateAPITokenOutput{}, errors.ErrMissingRequiredFields
	}
	if utf8.RuneCountInString(name) > apiTokenNameMaxLength {
		return CreateAPITokenOutput{}, pkgerrors.Wrap(errors.ErrInvalidFormat, "invalid name")
	}
	var scopes []string
	for _, scope := range input.Scopes {
		if !scope.IsValid() {
			return CreateAPITokenOutput{}, pkgerrors.Wrap(errors.ErrInvalidFormat, "invalid scope %q", scope)
		}
		if !slices.Contains(scopes, string(scope)) {
			scopes = append(scopes, string(scope))
		}
	}

	// The session may be older than a membership change, so check the database.
	if _, err := s.organizationOfMember(ctx, input.UserID, input.OrganizationID); err != nil {
		return CreateAPITokenOutput{}, err
	}

	secret := make([]byte, apiTokenRandomBytes)
	if _, err := rand.Read(secret); err != nil {
		return CreateAPITokenOutput{}, pkgerrors.Wrap(err, "failed to generate API token")
	}
	token := APITokenPrefix + base64.RawURLEncoding.EncodeToString(secret)

	model, err := s.Repository.InsertAPIToken(ctx, insertAPITokenParams{
		UserID:         input.UserID,
		OrganizationID: input.OrganizationID,
		Name:           name,
		TokenHash:      hashAPIToken(token),
		Scopes:         scopes,
	})
	if err != nil {
		return CreateAPITokenOutput{}, pkgerrors.Wrap(err, "failed to create API token")
	}

	return CreateAPITokenOutput{APIToken: APIToken{}.FromModel(&model), Token: token}, nil
}

// GetAPITokens

type GetAPITokensInput struct {
	UserID int
}

// GetAPITokens lists the active tokens of the user in every organization.
func (s *service) GetAPITokens(ctx context.Context, input GetAPITokensInput) ([]APIToken, error) {
	models, err := s.Repository.FetchAPITokens(ctx, fetchAPITokensParams(input))
	if err != nil {
		return nil, pkgerrors.Wrap(err, "failed to fetch API tokens")
	}
	tokens := make([]APIToken, len(models))
	for i := range models {
		tokens[i] = APIToken{}.FromModel(&models[i])
	}
	return tokens, nil
}

// RevokeAPIToken

type RevokeAPITokenInput struct {
	APITokenID int
	UserID     int
}

func (s *service) RevokeAPIToken(ctx context.Context, input RevokeAPITokenInput) error {
	err := s.Repository.RevokeAPIToken(ctx, revokeAPITokenParams(input))
	if pkgerrors.Is(err, sql.ErrNoRows) {
		return errors.ErrAPITokenNotFound
	}
	return pkgerrors.Wrap(err, "failed to revoke API token")
}

// AuthenticateAPIToken

type AuthenticateAPITokenInput struct {
	Token string
}

// APITokenAuthentication carries a session restricted to the organization of the token.
type APITokenAuthentication struct {
	APIToken APIToken
	Session  Session
}

// AuthenticateAPIToken returns ErrUnauthorized when the token is unknown or revoked,
// or when its user no longer belongs to the organization.
func (s *service) AuthenticateAPIToken(ctx context.Context, input AuthenticateAPITokenInput) (APITokenAuthentication, error) {
	model, err := s.Repository.FetchAPITokenByHash(ctx, fetchAPITokenByHashParams{TokenHash: hashAPIToken(input.Token)})
	if pkgerrors.Is(err, sql.ErrNoRows) {
		return APITokenAuthentication{}, errors.ErrUnauthorized
	}
	if err != nil {
		return APITokenAuthentication{}, pkgerrors.Wrap(err, "failed to fetch API token")
	}

	organization, err := s.organizationOfMember(ctx, model.UserID, model.OrganizationID)
	if pkgerrors.Is(err, errors.ErrOrganizationAccessDenied) {
		return APITokenAuthentication{}, errors.ErrUnauthorized
	}
	if err != nil {
		return APITokenAuthentication{}, err
	}
	user, err := s.Repository.FetchUserByID(ctx, getUserByIDParams{UserID: model.UserID})
	if err != nil {
		return APITokenAuthentication{}, pkgerrors.Wrap(err, "failed to fetch API token user")
	}

	if err := s.Repository.TouchAPIToken(ctx, touchAPITokenParams{APITokenID: model.APITokenID}); err != nil {
		// Usage tracking must not take the API down.
		s.logger.Error(ctx, "failed to record API token usage", "api_token_id", model.APITokenID, "error", err)
	}

	return APITokenAuthentication{
		APIToken: APIToken{}.FromModel(&model),
		Session: Session{
			Info: SessionInfo{}.FromUserAndOrganizations(user, []OrganizationWithPermissions{organization}),
		},
	}, nil
}

func (s *service) organizationOfMember(ctx context.Context, userID, organizationID int) (OrganizationWithPermissions, error) {
	models, err := s.Repository.FetchOrganizationsByUser(ctx, getOrganizationByUsersParams{UserID: userID})
	if err != nil {
		return OrganizationWithPermissions{}, pkgerrors.Wrap(err, "failed to fetch user organizations")
	}
	for _, model := range models {
		if model.OrganizationID == organizationID {
			return OrganizationWithPermissions{}.FromModel(model), nil
		}
	}
	return OrganizationWithPermissions{}, errors.ErrOrganizationAccessDenied
}

// hashAPIToken uses plain SHA-256: the token has 256 random bits, so a slow
// password hash would add cost to every request without adding protection.
func hashAPIToken(token string) string {
	sum := sha256.Sum256([]byte(token))
	return hex.EncodeToString(sum[:])
}

// Repository

type APITokenModel struct {
	APITokenID     int            `db:"api_token_id"`
	CreatedAt      time.Time      `db:"created_at"`
	UserID         int            `db:"user_id"`
	OrganizationID int            `db:"organization_id"`
	Name           string         `db:"name"`
	Scopes         pq.StringArray `db:"scopes"`
	LastUsedAt     *time.Time     `db:"last_used_at"`
}

type insertAPITokenParams struct {
	UserID         int
	OrganizationID int
	Name           string
	TokenHash      string
	Scopes         []string
}

const insertAPITokenQuery = `
	-- accounts.insertAPITokenQuery
	INSERT INTO api_tokens (user_id, organization_id, name, token_hash, scopes)
	VALUES ($1, $2, $3, $4, $5::text[])
	RETURNING api_token_id, created_at, user_id, organization_id, name, scopes, last_used_at;
`

func (r *repository) InsertAPIToken(ctx context.Context, params insertAPITokenParams) (APITokenModel, error) {
	var result APITokenModel
	err := r.db.Query(ctx, &result, insertAPITokenQuery,
		params.UserID, params.OrganizationID, params.Name, params.TokenHash, pq.StringArray(params.Scopes))
	return result, err
}

type fetchAPITokensParams struct {
	UserID int
}

const fetchAPITokensQuery = `
	-- accounts.fetchAPITokensQuery
	SELECT api_token_id, created_at, user_id, organization_id, name, scopes, last_used_at
	FROM api_tokens
	WHERE user_id = $1 AND revoked_at IS NULL
	ORDER BY created_at DESC, api_token_id DESC;
`

func (r *repository) FetchAPITokens(ctx context.Context, params fetchAPITokensParams) ([]APITokenModel, error) {
	var result []APITokenModel
	err := r.db.Query(ctx, &result, fetchAPITokensQuery, params.UserID)
	return result, err
}

type fetchAPITokenByHashParams struct {
	TokenHash string
}

const fetchAPITokenByHashQuery = `
	-- accounts.fetchAPITokenByHashQuery
	SELECT api_token_id, created_at, user_id, organization_id, name, scopes, last_used_at
	FROM api_tokens
	WHERE token_hash = $1 AND revoked_at IS NULL;
`

func (r *repository) FetchAPITokenByHash(ctx context.Context, params fetchAPITokenByHashParams) (APITokenModel, error) {
	var result APITokenModel
	err := r.db.Query(ctx, &result, fetchAPITokenByHashQuery, params.TokenHash)
	return result, err
}

type touchAPITokenParams struct {
	APITokenID int
}

// The one-minute threshold avoids a write per request during bursts.
const touchAPITokenQuery = `
	-- accounts.touchAPITokenQuery
	UPDATE api_tokens
	SET last_used_at = NOW() AT TIME ZONE 'UTC'
	WHERE api_token_id = $1
		AND (last_used_at IS NULL OR last_used_at < (NOW() AT TIME ZONE 'UTC') - INTERVAL '1 minute');
`

func (r *repository) TouchAPIToken(ctx context.Context, params touchAPITokenParams) error {
	return r.db.Run(ctx, touchAPITokenQuery, params.APITokenID)
}

type revokeAPITokenParams struct {
	APITokenID int
	UserID     int
}

const revokeAPITokenQuery = `
	-- accounts.revokeAPITokenQuery
	UPDATE api_tokens
	SET revoked_at = NOW() AT TIME ZONE 'UTC'
	WHERE api_token_id = $1 AND user_id = $2 AND revoked_at IS NULL
	RETURNING api_token_id;
`

func (r *repository) RevokeAPIToken(ctx context.Context, params revokeAPITokenParams) error {
	var revokedID int
	return r.db.Query(ctx, &revokedID, revokeAPITokenQuery, params.APITokenID, params.UserID)
}
