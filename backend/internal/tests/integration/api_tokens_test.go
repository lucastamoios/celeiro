package integration

import (
	"context"
	"encoding/json"
	"fmt"
	"net/http"
	"strings"
	"time"
)

type apiTokenBody struct {
	APITokenID     int        `json:"api_token_id"`
	OrganizationID int        `json:"organization_id"`
	Name           string     `json:"name"`
	Scopes         []string   `json:"scopes"`
	LastUsedAt     *time.Time `json:"last_used_at"`
	Token          string     `json:"token"`
}

func (test *AgentAPITestSuite) createAPIToken(auth *AuthHelper, scopes string) apiTokenBody {
	result := test.as(auth, http.MethodPost, "/accounts/api-tokens", `{"name":" Muse ","scopes":[`+scopes+`]}`)
	test.Require().Equal(http.StatusOK, result.Status, "%s %s", result.Code, result.Message)
	var token apiTokenBody
	test.Require().NoError(json.Unmarshal(result.Data, &token))
	return token
}

func (test *AgentAPITestSuite) listAPITokens(auth *AuthHelper) (tokens []apiTokenBody, raw string) {
	result := test.as(auth, http.MethodGet, "/accounts/api-tokens", "")
	test.Require().Equal(http.StatusOK, result.Status)
	test.Require().NoError(json.Unmarshal(result.Data, &tokens))
	return tokens, string(result.Data)
}

func (test *AgentAPITestSuite) TestAPIToken_Lifecycle() {
	owner, stranger := test.newUser(), test.newUser()
	created := test.createAPIToken(owner, `"financial:read","financial:write","financial:read"`)

	test.Equal("Muse", created.Name)
	test.Equal(owner.GetOrganizationID(), created.OrganizationID)
	test.Equal([]string{"financial:read", "financial:write"}, created.Scopes)
	test.True(strings.HasPrefix(created.Token, "celeiro_pat_"))

	var stored string
	test.Require().NoError(test.DB.Query(context.Background(), &stored,
		`SELECT row_to_json(t)::text FROM api_tokens t WHERE api_token_id = $1`, created.APITokenID))
	test.NotContains(stored, created.Token)

	tokens, raw := test.listAPITokens(owner)
	test.Require().Len(tokens, 1)
	test.Nil(tokens[0].LastUsedAt)
	test.NotContains(raw, `"token"`)
	strangerTokens, _ := test.listAPITokens(stranger)
	test.Empty(strangerTokens)

	test.Equal(http.StatusOK, test.call(created.Token, owner.GetOrganizationID(), http.MethodGet, "/financial/transactions", "").Status)
	test.Equal(http.StatusOK, test.call(created.Token, owner.GetOrganizationID(), http.MethodPost, "/financial/tags", `{"name":"Via token"}`).Status)
	tokens, _ = test.listAPITokens(owner)
	test.Require().NotNil(tokens[0].LastUsedAt)
	test.WithinDuration(time.Now().UTC(), *tokens[0].LastUsedAt, time.Minute)

	path := fmt.Sprintf("/accounts/api-tokens/%d", created.APITokenID)
	denied := test.as(stranger, http.MethodDelete, path, "")
	test.Equal(http.StatusNotFound, denied.Status)
	test.Equal("API_TOKEN_NOT_FOUND", denied.Code)

	test.Equal(http.StatusOK, test.as(owner, http.MethodDelete, path, "").Status)
	test.Equal(http.StatusNotFound, test.as(owner, http.MethodDelete, path, "").Status)
	test.Equal(http.StatusUnauthorized, test.call(created.Token, owner.GetOrganizationID(), http.MethodGet, "/financial/transactions", "").Status)
	tokens, _ = test.listAPITokens(owner)
	test.Empty(tokens)
}

func (test *AgentAPITestSuite) TestAPIToken_EnforcesScopes() {
	auth := test.newUser()
	organizationID := auth.GetOrganizationID()
	readOnly := test.createAPIToken(auth, `"financial:read"`).Token
	writeOnly := test.createAPIToken(auth, `"financial:write"`).Token

	test.Equal(http.StatusOK, test.call(readOnly, organizationID, http.MethodGet, "/financial/tags", "").Status)
	test.Equal(http.StatusOK, test.call(writeOnly, organizationID, http.MethodPost, "/financial/tags", `{"name":"Escrita"}`).Status)

	writes := map[string]string{
		http.MethodPost:   "/financial/transactions/bulk-update",
		http.MethodPut:    "/financial/transactions/1/tags",
		http.MethodPatch:  "/financial/tags/1",
		http.MethodDelete: "/financial/tags/1",
	}
	for method, path := range writes {
		result := test.call(readOnly, organizationID, method, path, "{}")
		test.Equal(http.StatusForbidden, result.Status, method)
		test.Equal("INSUFFICIENT_SCOPE", result.Code, method)
	}
	test.Equal("INSUFFICIENT_SCOPE", test.call(writeOnly, organizationID, http.MethodGet, "/financial/tags", "").Code)
}

func (test *AgentAPITestSuite) TestAPIToken_IsBoundToItsOrganization() {
	owner, other := test.newUser(), test.newUser()
	// The user also belongs to a second organization, which the token must not reach.
	test.exec(`INSERT INTO user_organizations (user_id, organization_id, user_role) VALUES ($1, $2, 'admin')`,
		owner.GetUserID(), other.GetOrganizationID())
	token := test.createAPIToken(owner, `"financial:read"`).Token
	own := test.newTransaction(test.newAccount(owner), "PROPRIA", "1.00", "2026-11-01")
	foreign := test.newTransaction(test.newAccount(other), "ALHEIA", "1.00", "2026-11-01")

	test.Equal([]int{own}, test.transactionIDs(test.call(token, 0, http.MethodGet, "/financial/transactions", "")))
	denied := test.call(token, other.GetOrganizationID(), http.MethodGet, "/financial/transactions", "")
	test.Equal(http.StatusForbidden, denied.Status)
	test.Equal("ORGANIZATION_ACCESS_DENIED", denied.Code)
	test.Equal(http.StatusNotFound,
		test.call(token, owner.GetOrganizationID(), http.MethodGet, fmt.Sprintf("/financial/transactions/%d", foreign), "").Status)

	// Leaving the organization disables the token.
	result := test.as(owner, http.MethodPost, "/accounts/api-tokens",
		fmt.Sprintf(`{"name":"Outra","scopes":["financial:read"],"organization_id":%d}`, other.GetOrganizationID()))
	test.Require().Equal(http.StatusOK, result.Status, "%s %s", result.Code, result.Message)
	var second apiTokenBody
	test.Require().NoError(json.Unmarshal(result.Data, &second))
	test.Equal([]int{foreign}, test.transactionIDs(test.call(second.Token, 0, http.MethodGet, "/financial/transactions", "")))
	test.exec(`DELETE FROM user_organizations WHERE user_id = $1 AND organization_id = $2`, owner.GetUserID(), other.GetOrganizationID())
	test.Equal(http.StatusUnauthorized, test.call(second.Token, 0, http.MethodGet, "/financial/transactions", "").Status)
}

func (test *AgentAPITestSuite) TestAPIToken_IsRejectedOutsideFinancialRoutes() {
	auth := test.newUser()
	created := test.createAPIToken(auth, `"financial:read","financial:write"`)
	for _, route := range [][2]string{
		{http.MethodGet, "/accounts/me/"},
		{http.MethodGet, "/accounts/api-tokens"},
		{http.MethodPost, "/accounts/api-tokens"},
		{http.MethodDelete, fmt.Sprintf("/accounts/api-tokens/%d", created.APITokenID)},
		{http.MethodPost, "/accounts/password/"},
		{http.MethodGet, fmt.Sprintf("/organizations/%d/members", auth.GetOrganizationID())},
		{http.MethodGet, "/backoffice/users"},
	} {
		result := test.call(created.Token, auth.GetOrganizationID(), route[0], route[1], `{"name":"x","scopes":["financial:read"]}`)
		test.Equal(http.StatusForbidden, result.Status, route)
		test.Equal("API_TOKEN_ROUTE_FORBIDDEN", result.Code, route)
	}
	test.Equal(http.StatusUnauthorized, test.call("celeiro_pat_desconhecido", 0, http.MethodGet, "/financial/tags", "").Status)
}

func (test *AgentAPITestSuite) TestCreateAPIToken_ValidatesInput() {
	auth, other := test.newUser(), test.newUser()
	for body, code := range map[string]string{
		`{"scopes":["financial:read"]}`:                                           "MISSING_REQUIRED_FIELDS",
		`{"name":"Muse","scopes":[]}`:                                             "MISSING_REQUIRED_FIELDS",
		`{"name":"Muse","scopes":["admin"]}`:                                      "INVALID_FORMAT",
		`{"name":"` + strings.Repeat("a", 101) + `","scopes":["financial:read"]}`: "INVALID_FORMAT",
		fmt.Sprintf(`{"name":"M","scopes":["financial:read"],"organization_id":%d}`, other.GetOrganizationID()): "ORGANIZATION_ACCESS_DENIED",
	} {
		test.Equal(code, test.as(auth, http.MethodPost, "/accounts/api-tokens", body).Code, body)
	}
}
