package accounts

import (
	"encoding/json"
	"net/http"
	"strconv"
	"time"

	"github.com/catrutech/celeiro/internal/application/accounts"
	"github.com/catrutech/celeiro/internal/errors"
	"github.com/catrutech/celeiro/internal/web/responses"
	"github.com/go-chi/chi/v5"
)

type APITokensHandler interface {
	CreateAPIToken(w http.ResponseWriter, r *http.Request)
	ListAPITokens(w http.ResponseWriter, r *http.Request)
	RevokeAPIToken(w http.ResponseWriter, r *http.Request)
}

type APITokenResponse struct {
	APITokenID     int                      `json:"api_token_id"`
	OrganizationID int                      `json:"organization_id"`
	Name           string                   `json:"name"`
	Scopes         []accounts.APITokenScope `json:"scopes"`
	CreatedAt      time.Time                `json:"created_at"`
	LastUsedAt     *time.Time               `json:"last_used_at"`
}

func (a APITokenResponse) FromDTO(token *accounts.APIToken) APITokenResponse {
	return APITokenResponse{
		APITokenID:     token.APITokenID,
		OrganizationID: token.OrganizationID,
		Name:           token.Name,
		Scopes:         token.Scopes,
		CreatedAt:      token.CreatedAt,
		LastUsedAt:     token.LastUsedAt,
	}
}

type CreatedAPITokenResponse struct {
	APITokenResponse
	Token string `json:"token"`
}

type CreateAPITokenRequest struct {
	Name           string                   `json:"name"`
	Scopes         []accounts.APITokenScope `json:"scopes"`
	OrganizationID int                      `json:"organization_id"` // defaults to the active organization
}

func (h *handler) CreateAPIToken(w http.ResponseWriter, r *http.Request) {
	var req CreateAPITokenRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		responses.NewError(w, errors.ErrInvalidRequestBody)
		return
	}

	session, err := h.accountsService.GetSessionFromContext(r.Context())
	if err != nil {
		responses.NewError(w, errors.ErrUnauthorized)
		return
	}
	if req.OrganizationID == 0 {
		req.OrganizationID, err = h.accountsService.GetActiveOrganizationFromContext(r.Context())
		if err != nil {
			responses.NewError(w, errors.ErrUnauthorized)
			return
		}
	}

	created, err := h.accountsService.CreateAPIToken(r.Context(), accounts.CreateAPITokenInput{
		UserID:         session.Info.User.ID,
		OrganizationID: req.OrganizationID,
		Name:           req.Name,
		Scopes:         req.Scopes,
	})
	if err != nil {
		responses.NewError(w, err)
		return
	}

	responses.NewSuccess(CreatedAPITokenResponse{
		APITokenResponse: APITokenResponse{}.FromDTO(&created.APIToken),
		Token:            created.Token,
	}, w)
}

func (h *handler) ListAPITokens(w http.ResponseWriter, r *http.Request) {
	session, err := h.accountsService.GetSessionFromContext(r.Context())
	if err != nil {
		responses.NewError(w, errors.ErrUnauthorized)
		return
	}

	tokens, err := h.accountsService.GetAPITokens(r.Context(), accounts.GetAPITokensInput{UserID: session.Info.User.ID})
	if err != nil {
		responses.NewError(w, err)
		return
	}

	tokenResponses := make([]APITokenResponse, len(tokens))
	for i := range tokens {
		tokenResponses[i] = APITokenResponse{}.FromDTO(&tokens[i])
	}
	responses.NewSuccess(tokenResponses, w)
}

func (h *handler) RevokeAPIToken(w http.ResponseWriter, r *http.Request) {
	tokenID, err := strconv.Atoi(chi.URLParam(r, "id"))
	if err != nil {
		responses.NewError(w, errors.ErrInvalidFormat)
		return
	}

	session, err := h.accountsService.GetSessionFromContext(r.Context())
	if err != nil {
		responses.NewError(w, errors.ErrUnauthorized)
		return
	}

	err = h.accountsService.RevokeAPIToken(r.Context(), accounts.RevokeAPITokenInput{
		APITokenID: tokenID,
		UserID:     session.Info.User.ID,
	})
	if err != nil {
		responses.NewError(w, err)
		return
	}

	responses.NewSuccess(map[string]string{"message": "API token revoked"}, w)
}
