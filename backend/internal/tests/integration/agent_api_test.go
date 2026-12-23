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

func (test *AgentAPITestSuite) TestGetTransaction() {
	owner, stranger := test.newUser(), test.newUser()
	transactionID := test.newTransaction(test.newAccount(owner), "PADARIA", "12.34", "2026-11-02")
	path := fmt.Sprintf("/financial/transactions/%d", transactionID)

	found := test.as(owner, http.MethodGet, path, "")
	test.Require().Equal(http.StatusOK, found.Status)
	var transaction financial.Transaction
	test.Require().NoError(json.Unmarshal(found.Data, &transaction))
	test.Equal(transactionID, transaction.TransactionID)
	test.Equal("12.34", transaction.Amount.StringFixed(2))

	hidden := test.as(stranger, http.MethodGet, path, "")
	test.Equal(http.StatusNotFound, hidden.Status)
	test.Equal("NOT_FOUND", hidden.Code)
	test.Equal(http.StatusBadRequest, test.as(owner, http.MethodGet, "/financial/transactions/abc", "").Status)
}

func (test *AgentAPITestSuite) TestSearchTransactions() {
	owner, stranger := test.newUser(), test.newUser()
	first, second := test.newAccount(owner), test.newAccount(owner)
	category, tag := test.newCategory(owner, "Empresa", "expense"), test.newTag(owner, "Pago pela empresa")

	iof := test.newTransaction(first, "IOF de compra internacional", "570.00", "2026-11-04")
	market := test.newTransaction(first, "Mercado 100% Bom", "80.00", "2026-11-10")
	uber := test.newTransaction(second, "Uber", "20.55", "2026-11-30")
	test.newTransaction(test.newAccount(stranger), "Mercado alheio", "80.00", "2026-11-10")
	test.exec(`UPDATE transactions SET ofx_memo = 'Anthropic* Claude Sub', category_id = $2 WHERE transaction_id = $1`, iof, category)
	test.exec(`UPDATE transactions SET is_ignored = true WHERE transaction_id = $1`, uber)
	test.exec(`UPDATE transactions SET needs_review = true, amount = -80 WHERE transaction_id = $1`, market)
	test.exec(`INSERT INTO transaction_tags (transaction_id, tag_id) VALUES ($1, $2)`, iof, tag)

	cases := map[string][]int{
		"":                                      {uber, market, iof},
		"from=2026-11-04&to=2026-11-10":         {market, iof},
		"to=2026-11-04":                         {iof},
		"from=2026-11-30":                       {uber},
		"q=anthropic":                           {iof},
		"q=100%25":                              {market}, // % is literal, not a wildcard
		"q=_":                                   {},
		"min_amount=80&max_amount=570":          {market, iof}, // absolute value
		"max_amount=20.55":                      {uber},
		"is_ignored=true":                       {uber},
		"is_ignored=false":                      {market, iof},
		"needs_review=true":                     {market},
		fmt.Sprintf("account_id=%d", second):    {uber},
		fmt.Sprintf("category_id=%d", category): {iof},
		fmt.Sprintf("tag_id=%d", tag):           {iof},
		fmt.Sprintf("tag_id=%d&is_ignored=true", tag): {},
		"limit=1&offset=1": {market},
	}
	for query, expected := range cases {
		test.Equal(expected, test.transactionIDs(test.as(owner, http.MethodGet, "/financial/transactions?"+query, "")), query)
	}

	for _, query := range []string{
		"from=01/11/2026", "to=x", "category_id=x", "account_id=0", "tag_id=-1", "min_amount=x", "max_amount=-1",
		"is_ignored=talvez", "needs_review=2", "limit=0", "limit=1001", "offset=-1",
		"from=2026-11-10&to=2026-11-01", "min_amount=10&max_amount=5",
	} {
		result := test.as(owner, http.MethodGet, "/financial/transactions?"+query, "")
		test.Equal(http.StatusBadRequest, result.Status, query)
		test.Equal("INVALID_FORMAT", result.Code, query)
	}
}

type bulkResult struct {
	SuccessCount int `json:"success_count"`
	ErrorCount   int `json:"error_count"`
	Results      []struct {
		TransactionID int                    `json:"transaction_id"`
		Success       bool                   `json:"success"`
		Transaction   *financial.Transaction `json:"transaction"`
		Error         *struct {
			Code string `json:"code"`
		} `json:"error"`
	} `json:"results"`
}

func (test *AgentAPITestSuite) bulkUpdate(auth *AuthHelper, items string) bulkResult {
	response := test.as(auth, http.MethodPost, "/financial/transactions/bulk-update", `{"items":[`+items+`]}`)
	test.Require().Equal(http.StatusOK, response.Status, "%s %s", response.Code, response.Message)
	var result bulkResult
	test.Require().NoError(json.Unmarshal(response.Data, &result))
	return result
}

func (test *AgentAPITestSuite) TestBulkUpdate_AppliesValidItemsAndReportsTheOthers() {
	owner, stranger := test.newUser(), test.newUser()
	account := test.newAccount(owner)
	expense, income := test.newCategory(owner, "Mercado", "expense"), test.newCategory(owner, "Receita", "income")
	oldTag, newTag, strangerTag := test.newTag(owner, "Antiga"), test.newTag(owner, "Nova"), test.newTag(stranger, "Alheia")

	tagged := test.newTransaction(account, "MERCADO", "10.00", "2026-11-01")
	untouchedTags := test.newTransaction(account, "UBER", "20.00", "2026-11-02")
	mismatch := test.newTransaction(account, "LOJA", "30.00", "2026-11-03")
	badTag := test.newTransaction(account, "OUTRA", "40.00", "2026-11-04")
	closed := test.newTransaction(account, "FECHADA", "50.00", "2026-10-04")
	foreign := test.newTransaction(test.newAccount(stranger), "ALHEIA", "60.00", "2026-11-05")
	for _, id := range []int{tagged, untouchedTags} {
		test.exec(`INSERT INTO transaction_tags (transaction_id, tag_id) VALUES ($1, $2)`, id, oldTag)
	}
	test.exec(`INSERT INTO closed_months (organization_id, month, year) VALUES ($1, 10, 2026)`, owner.GetOrganizationID())

	result := test.bulkUpdate(owner, fmt.Sprintf(`
		{"transaction_id":%d,"category_id":%d,"needs_review":true,"notes":"feira","tag_ids":[%d]},
		{"transaction_id":%d,"is_ignored":true},
		{"transaction_id":%d,"category_id":%d},
		{"transaction_id":%d,"notes":"nao deve ficar","tag_ids":[%d]},
		{"transaction_id":%d,"category_id":999999},
		{"transaction_id":%d,"is_ignored":true},
		{"transaction_id":%d,"is_ignored":true}`,
		tagged, expense, newTag, untouchedTags, mismatch, income, badTag, strangerTag, mismatch, closed, foreign))

	test.Equal(2, result.SuccessCount)
	test.Equal(5, result.ErrorCount)
	codes := make([]string, len(result.Results))
	for i, item := range result.Results {
		if item.Error != nil {
			codes[i] = item.Error.Code
		}
		test.Equal(item.Error == nil, item.Success)
	}
	test.Equal([]string{"", "", "CATEGORY_TYPE_MISMATCH", "TAG_NOT_FOUND", "CATEGORY_NOT_FOUND", "MONTH_CLOSED", "NOT_FOUND"}, codes)

	updated := result.Results[0].Transaction
	test.Require().NotNil(updated)
	test.Equal(expense, *updated.CategoryID)
	test.True(updated.IsClassified)
	test.True(updated.NeedsReview)
	test.Equal("feira", *updated.Notes)
	test.Equal([]int{newTag}, test.tagIDs(owner, tagged))
	test.Equal([]int{oldTag}, test.tagIDs(owner, untouchedTags), "omitted tag_ids must keep the tags")

	// The failed item was rolled back completely, and the foreign transaction never changed.
	test.Empty(test.transactionIDs(test.as(stranger, http.MethodGet, "/financial/transactions?is_ignored=true", "")))
	var notes []string
	test.Require().NoError(test.DB.Query(context.Background(), &notes,
		`SELECT notes FROM transactions WHERE transaction_id = $1 AND notes IS NOT NULL`, badTag))
	test.Empty(notes)

	test.Equal(1, test.bulkUpdate(owner, fmt.Sprintf(`{"transaction_id":%d,"tag_ids":[]}`, tagged)).SuccessCount)
	test.Empty(test.tagIDs(owner, tagged))
}

func (test *AgentAPITestSuite) TestBulkUpdate_RejectsInvalidEnvelope() {
	auth := test.newUser()
	tooMany := strings.TrimSuffix(strings.Repeat(`{"transaction_id":1},`, 501), ",")
	for _, body := range []string{`{}`, `{"items":[]}`, `{`, `{"items":[{"transaction_id":1,"categoria":2}]}`, `{"items":[` + tooMany + `]}`} {
		result := test.as(auth, http.MethodPost, "/financial/transactions/bulk-update", body)
		test.Equal(http.StatusBadRequest, result.Status)
		test.Equal("INVALID_REQUEST_BODY", result.Code)
	}
}

// Regression: an untyped parameter made PostgreSQL reject every transaction insert.
func (test *AgentAPITestSuite) TestCreateTransaction_SetsClassificationFromCategory() {
	auth := test.newUser()
	path := fmt.Sprintf("/financial/accounts/%d/transactions", test.newAccount(auth))
	category := test.newCategory(auth, "Mercado", "expense")

	for categoryField, classified := range map[string]bool{"": false, fmt.Sprintf(`"category_id":%d,`, category): true} {
		result := test.as(auth, http.MethodPost, path,
			`{`+categoryField+`"description":"Feira","amount":10.5,"transaction_date":"2026-11-01","transaction_type":"debit"}`)
		test.Require().Equal(http.StatusOK, result.Status, "%s %s", result.Code, result.Message)
		var transaction financial.Transaction
		test.Require().NoError(json.Unmarshal(result.Data, &transaction))
		test.Equal(classified, transaction.IsClassified)
	}
}
