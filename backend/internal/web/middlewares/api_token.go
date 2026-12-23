package middlewares

import (
	"net/http"
	"strings"

	"github.com/catrutech/celeiro/internal/application/accounts"
	"github.com/catrutech/celeiro/internal/errors"
	"github.com/catrutech/celeiro/internal/web/responses"
)

// apiTokenRoutes is the only part of the API that accepts API tokens. Account,
// organization and token management stay restricted to user sessions, so a leaked
// token cannot be used to obtain further access.
const apiTokenRoutes = "/financial/"

func isAPIToken(credential string) bool {
	return strings.HasPrefix(credential, accounts.APITokenPrefix)
}

// authenticateAPIToken returns the request bound to the token's user and organization.
// When it returns false, the response has already been written.
func (m *middleware) authenticateAPIToken(w http.ResponseWriter, r *http.Request, token string) (*http.Request, bool) {
	if !strings.HasPrefix(r.URL.Path, apiTokenRoutes) {
		responses.NewError(w, errors.ErrAPITokenRouteForbidden)
		return nil, false
	}

	authentication, err := m.app.AccountsService.AuthenticateAPIToken(r.Context(), accounts.AuthenticateAPITokenInput{Token: token})
	if err != nil {
		responses.NewError(w, err)
		return nil, false
	}

	apiToken := authentication.APIToken
	if r.Header.Get("X-Active-Organization") != "" && m.extractActiveOrganization(r) != apiToken.OrganizationID {
		responses.NewError(w, errors.ErrOrganizationAccessDenied)
		return nil, false
	}
	if !apiToken.HasScope(requiredScope(r.Method)) {
		responses.NewError(w, errors.ErrInsufficientScope)
		return nil, false
	}

	ctx := m.app.AccountsService.SetSessionToContext(r.Context(), authentication.Session)
	ctx = m.app.AccountsService.SetActiveOrganizationToContext(ctx, apiToken.OrganizationID)
	return r.WithContext(ctx), true
}

func requiredScope(method string) accounts.APITokenScope {
	if method == http.MethodGet || method == http.MethodHead {
		return accounts.APITokenScopeFinancialRead
	}
	return accounts.APITokenScopeFinancialWrite
}
