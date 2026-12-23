package integration

import (
	"context"
	"encoding/json"
	"fmt"
	"net/http"
	"net/http/httptest"
	"strconv"
	"strings"
	"testing"

	"github.com/catrutech/celeiro/internal/application"
	"github.com/catrutech/celeiro/internal/application/financial"
	"github.com/catrutech/celeiro/internal/web"
	celeiroOtel "github.com/catrutech/celeiro/pkg/otel"
	"github.com/stretchr/testify/suite"
)

// AgentAPITestSuite exercises the agent-facing endpoints through the real
// router, middleware and database.
type AgentAPITestSuite struct {
	BaseTestSuite
	router http.Handler
	seq    int
}

func TestAgentAPITestSuite(t *testing.T) {
	suite.Run(t, new(AgentAPITestSuite))
}

func (test *AgentAPITestSuite) SetupSuite() {
	test.SetupBaseSuite()
	financialService := financial.New(financial.NewRepository(test.DB), test.System, test.Logger, test.DB, nil)
	test.App = &application.Application{
		AccountsService:  test.App.AccountsService,
		FinancialService: financialService,
	}
	otelProvider, err := celeiroOtel.InitProvider(context.Background(), &test.Config)
	test.Require().NoError(err)
	test.router = web.NewRouter(test.App, test.Logger, &test.Config, otelProvider)
}

type apiResult struct {
	Status  int             `json:"status"`
	Code    string          `json:"code"`
	Message string          `json:"message"`
	Data    json.RawMessage `json:"data"`
}

// call performs a request. organizationID 0 omits X-Active-Organization.
func (test *AgentAPITestSuite) call(token string, organizationID int, method, path, body string) apiResult {
	req := httptest.NewRequest(method, path, strings.NewReader(body))
	req.Header.Set("Authorization", "Bearer "+token)
	if organizationID != 0 {
		req.Header.Set("X-Active-Organization", strconv.Itoa(organizationID))
	}
	recorder := httptest.NewRecorder()
	test.router.ServeHTTP(recorder, req)

	var result apiResult
	_ = json.Unmarshal(recorder.Body.Bytes(), &result) // middleware rejections are plain text
	result.Status = recorder.Code
	return result
}

func (test *AgentAPITestSuite) as(auth *AuthHelper, method, path, body string) apiResult {
	return test.call(auth.GetSessionToken(), auth.GetOrganizationID(), method, path, body)
}

func (test *AgentAPITestSuite) newUser() *AuthHelper {
	test.seq++
	return test.CreateUserAndAuthenticate(
		fmt.Sprintf("agent-api-%d@example.com", test.seq), "Agent API User", fmt.Sprintf("Agent API Org %d", test.seq))
}

func (test *AgentAPITestSuite) insertID(query string, args ...any) int {
	var id int
	test.Require().NoError(test.DB.Query(context.Background(), &id, query, args...))
	return id
}

func (test *AgentAPITestSuite) newAccount(auth *AuthHelper) int {
	return test.insertID(`INSERT INTO accounts (user_id, organization_id, name, account_type, bank_name)
		VALUES ($1, $2, 'Conta', 'checking', 'Banco') RETURNING account_id`, auth.GetUserID(), auth.GetOrganizationID())
}

func (test *AgentAPITestSuite) newCategory(auth *AuthHelper, name, categoryType string) int {
	return test.insertID(`INSERT INTO categories (user_id, organization_id, name, icon, category_type)
		VALUES ($1, $2, $3, 'x', $4) RETURNING category_id`, auth.GetUserID(), auth.GetOrganizationID(), name, categoryType)
}

func (test *AgentAPITestSuite) newTag(auth *AuthHelper, name string) int {
	return test.insertID(`INSERT INTO tags (user_id, organization_id, name)
		VALUES ($1, $2, $3) RETURNING tag_id`, auth.GetUserID(), auth.GetOrganizationID(), name)
}

func (test *AgentAPITestSuite) newTransaction(accountID int, description, amount, date string) int {
	return test.insertID(`INSERT INTO transactions (account_id, description, original_description, amount, transaction_date, transaction_type)
		VALUES ($1, $2::text, $2::text, $3, $4, 'debit') RETURNING transaction_id`, accountID, description, amount, date)
}

func (test *AgentAPITestSuite) exec(query string, args ...any) {
	test.Require().NoError(test.DB.Run(context.Background(), query, args...))
}

func (test *AgentAPITestSuite) transactionIDs(result apiResult) []int {
	test.Require().Equal(http.StatusOK, result.Status, "%s %s", result.Code, result.Message)
	var transactions []financial.Transaction
	test.Require().NoError(json.Unmarshal(result.Data, &transactions))
	ids := make([]int, len(transactions))
	for i, transaction := range transactions {
		ids[i] = transaction.TransactionID
	}
	return ids
}

func (test *AgentAPITestSuite) tagIDs(auth *AuthHelper, transactionID int) []int {
	result := test.as(auth, http.MethodGet, fmt.Sprintf("/financial/transactions/%d/tags", transactionID), "")
	test.Require().Equal(http.StatusOK, result.Status)
	var tags []financial.Tag
	if len(result.Data) > 0 {
		test.Require().NoError(json.Unmarshal(result.Data, &tags))
	}
	ids := make([]int, len(tags))
	for i, tag := range tags {
		ids[i] = tag.TagID
	}
	return ids
}

// Regression: transaction tag routes ignored the active organization, so any
// session could read or replace the tags of another organization's transaction.
func (test *AgentAPITestSuite) TestTransactionTags_AreOrganizationScoped() {
	owner, stranger := test.newUser(), test.newUser()
	transactionID := test.newTransaction(test.newAccount(owner), "MERCADO", "10.00", "2026-11-01")
	ownTag, strangerTag := test.newTag(owner, "Casa"), test.newTag(stranger, "Alheia")
	path := fmt.Sprintf("/financial/transactions/%d/tags", transactionID)

	test.Equal(http.StatusOK, test.as(owner, http.MethodPut, path, fmt.Sprintf(`{"tag_ids":[%d]}`, ownTag)).Status)

	test.Equal(http.StatusNotFound, test.as(stranger, http.MethodGet, path, "").Status)
	test.Equal(http.StatusNotFound, test.as(stranger, http.MethodPut, path, `{"tag_ids":[]}`).Status)

	foreign := test.as(owner, http.MethodPut, path, fmt.Sprintf(`{"tag_ids":[%d]}`, strangerTag))
	test.Equal(http.StatusNotFound, foreign.Status)
	test.Equal("TAG_NOT_FOUND", foreign.Code)

	test.Equal([]int{ownTag}, test.tagIDs(owner, transactionID))
}

func (test *AgentAPITestSuite) TestInvalidRequestBody_ReturnsDocumented400() {
	auth := test.newUser()
	result := test.as(auth, http.MethodPost, "/financial/tags", `{`)
	test.Equal(http.StatusBadRequest, result.Status)
	test.Equal("INVALID_REQUEST_BODY", result.Code)
}
