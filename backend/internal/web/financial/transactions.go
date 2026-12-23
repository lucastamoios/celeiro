package financial

import (
	"encoding/json"
	"net/http"
	"net/url"
	"strconv"
	"strings"
	"time"

	financialApp "github.com/catrutech/celeiro/internal/application/financial"
	"github.com/catrutech/celeiro/internal/errors"
	"github.com/catrutech/celeiro/internal/web/responses"
	pkgerrors "github.com/catrutech/celeiro/pkg/errors"

	"github.com/go-chi/chi/v5"
	"github.com/shopspring/decimal"
)

const (
	defaultSearchLimit = 100
	maxSearchLimit     = 1000
	maxBulkItems       = 500
)

func (h *Handler) GetTransaction(w http.ResponseWriter, r *http.Request) {
	_, organizationID, err := h.getSessionInfo(r)
	if err != nil {
		responses.NewError(w, errors.ErrUnauthorized)
		return
	}

	transactionID, err := strconv.Atoi(chi.URLParam(r, "id"))
	if err != nil {
		responses.NewError(w, invalidParameter("id"))
		return
	}

	transaction, err := h.app.FinancialService.GetTransactionByID(r.Context(), financialApp.GetTransactionByIDInput{
		TransactionID:  transactionID,
		OrganizationID: organizationID,
	})
	if err != nil {
		responses.NewError(w, err)
		return
	}

	responses.NewSuccess(transaction, w)
}

// SearchTransactions lists transactions across every account of the organization.
// Malformed filters are rejected instead of ignored: silently widening the result
// would let an API client act on transactions it did not ask for.
func (h *Handler) SearchTransactions(w http.ResponseWriter, r *http.Request) {
	_, organizationID, err := h.getSessionInfo(r)
	if err != nil {
		responses.NewError(w, errors.ErrUnauthorized)
		return
	}

	input, err := parseTransactionSearch(r.URL.Query())
	if err != nil {
		responses.NewError(w, err)
		return
	}
	input.OrganizationID = organizationID

	transactions, err := h.app.FinancialService.SearchTransactions(r.Context(), input)
	if err != nil {
		responses.NewError(w, err)
		return
	}

	responses.NewSuccess(transactions, w)
}

func parseTransactionSearch(values url.Values) (financialApp.SearchTransactionsInput, error) {
	query := queryParser{values: values}
	input := financialApp.SearchTransactionsInput{
		From:        optional(&query, "from", parseDate),
		To:          optional(&query, "to", parseDate),
		CategoryID:  optional(&query, "category_id", parsePositiveInt),
		AccountID:   optional(&query, "account_id", parsePositiveInt),
		TagID:       optional(&query, "tag_id", parsePositiveInt),
		Text:        strings.TrimSpace(values.Get("q")),
		MinAmount:   optional(&query, "min_amount", parseNonNegativeDecimal),
		MaxAmount:   optional(&query, "max_amount", parseNonNegativeDecimal),
		IsIgnored:   optional(&query, "is_ignored", strconv.ParseBool),
		NeedsReview: optional(&query, "needs_review", strconv.ParseBool),
		Limit:       defaultSearchLimit,
	}

	if limit := optional(&query, "limit", parsePositiveInt); limit != nil {
		if *limit > maxSearchLimit {
			query.fail("limit")
		}
		input.Limit = *limit
	}
	if offset := optional(&query, "offset", parseNonNegativeInt); offset != nil {
		input.Offset = *offset
	}
	if input.From != nil && input.To != nil && input.From.After(*input.To) {
		query.fail("from")
	}
	if input.MinAmount != nil && input.MaxAmount != nil && input.MinAmount.GreaterThan(*input.MaxAmount) {
		query.fail("min_amount")
	}

	return input, query.err
}

type bulkUpdateItemRequest struct {
	TransactionID int     `json:"transaction_id"`
	CategoryID    *int    `json:"category_id"`
	IsIgnored     *bool   `json:"is_ignored"`
	NeedsReview   *bool   `json:"needs_review"`
	Notes         *string `json:"notes"`
	TagIDs        *[]int  `json:"tag_ids"`
}

type bulkUpdateItemError struct {
	Code    string `json:"code"`
	Message string `json:"message"`
}

type bulkUpdateItemResponse struct {
	TransactionID int                       `json:"transaction_id"`
	Success       bool                      `json:"success"`
	Transaction   *financialApp.Transaction `json:"transaction,omitempty"`
	Error         *bulkUpdateItemError      `json:"error,omitempty"`
}

type bulkUpdateResponse struct {
	SuccessCount int                      `json:"success_count"`
	ErrorCount   int                      `json:"error_count"`
	Results      []bulkUpdateItemResponse `json:"results"`
}

// BulkUpdateTransactions responds 200 even when items fail: each result reports its own outcome.
func (h *Handler) BulkUpdateTransactions(w http.ResponseWriter, r *http.Request) {
	_, organizationID, err := h.getSessionInfo(r)
	if err != nil {
		responses.NewError(w, errors.ErrUnauthorized)
		return
	}

	var req struct {
		Items []bulkUpdateItemRequest `json:"items"`
	}
	decoder := json.NewDecoder(r.Body)
	decoder.DisallowUnknownFields() // a misspelled field would otherwise be reported as a successful no-op
	if err := decoder.Decode(&req); err != nil {
		responses.NewError(w, errors.ErrInvalidRequestBody)
		return
	}
	if len(req.Items) == 0 || len(req.Items) > maxBulkItems {
		responses.NewError(w, pkgerrors.Wrap(errors.ErrInvalidRequestBody, "items must have between 1 and %d entries", maxBulkItems))
		return
	}

	items := make([]financialApp.BulkUpdateTransactionItem, len(req.Items))
	for i, item := range req.Items {
		items[i] = financialApp.BulkUpdateTransactionItem(item)
	}

	response := bulkUpdateResponse{Results: make([]bulkUpdateItemResponse, len(items))}
	for i, result := range h.app.FinancialService.BulkUpdateTransactions(r.Context(), financialApp.BulkUpdateTransactionsInput{
		OrganizationID: organizationID,
		Items:          items,
	}) {
		item := bulkUpdateItemResponse{TransactionID: result.TransactionID}
		if result.Err != nil {
			code, message := responses.DescribeError(result.Err)
			item.Error = &bulkUpdateItemError{Code: code, Message: message}
			response.ErrorCount++
		} else {
			item.Success = true
			item.Transaction = &result.Transaction
			response.SuccessCount++
		}
		response.Results[i] = item
	}

	responses.NewSuccess(response, w)
}

// queryParser keeps the first invalid parameter found while reading a query string.
type queryParser struct {
	values url.Values
	err    error
}

func (q *queryParser) fail(name string) {
	if q.err == nil {
		q.err = invalidParameter(name)
	}
}

func optional[T any](query *queryParser, name string, parse func(string) (T, error)) *T {
	raw := query.values.Get(name)
	if raw == "" {
		return nil
	}
	value, err := parse(raw)
	if err != nil {
		query.fail(name)
		return nil
	}
	return &value
}

func invalidParameter(name string) error {
	return pkgerrors.Wrap(errors.ErrInvalidFormat, "invalid %s", name)
}

func parseDate(raw string) (time.Time, error) {
	return time.Parse(time.DateOnly, raw)
}

func parsePositiveInt(raw string) (int, error) {
	return parseIntFrom(raw, 1)
}

func parseNonNegativeInt(raw string) (int, error) {
	return parseIntFrom(raw, 0)
}

func parseIntFrom(raw string, minimum int64) (int, error) {
	value, err := strconv.ParseInt(raw, 10, 32)
	if err != nil {
		return 0, err
	}
	if value < minimum {
		return 0, errors.ErrInvalidFormat
	}
	return int(value), nil
}

func parseNonNegativeDecimal(raw string) (decimal.Decimal, error) {
	value, err := decimal.NewFromString(raw)
	if err != nil {
		return decimal.Decimal{}, err
	}
	if value.IsNegative() {
		return decimal.Decimal{}, errors.ErrInvalidFormat
	}
	return value, nil
}
