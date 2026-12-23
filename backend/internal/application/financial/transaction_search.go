package financial

import (
	"context"
	"strings"
	"time"

	"github.com/catrutech/celeiro/pkg/errors"
	"github.com/shopspring/decimal"
)

// SearchTransactionsInput combines optional filters with AND. Nil means "do not filter".
type SearchTransactionsInput struct {
	OrganizationID int

	From        *time.Time // inclusive
	To          *time.Time // inclusive
	CategoryID  *int
	AccountID   *int
	TagID       *int
	Text        string           // description, original description or OFX memo, case-insensitive
	MinAmount   *decimal.Decimal // compared with the absolute amount
	MaxAmount   *decimal.Decimal // compared with the absolute amount
	IsIgnored   *bool
	NeedsReview *bool

	Limit  int
	Offset int
}

func (s *service) SearchTransactions(ctx context.Context, input SearchTransactionsInput) ([]Transaction, error) {
	models, err := s.Repository.SearchTransactions(ctx, searchTransactionsParams(input))
	if err != nil {
		return nil, errors.Wrap(err, "failed to search transactions")
	}
	return Transactions{}.FromModel(models), nil
}

type searchTransactionsParams SearchTransactionsInput

const searchTransactionsQuery = `
	-- financial.searchTransactionsQuery
	SELECT
		t.transaction_id,
		t.created_at,
		t.updated_at,
		t.account_id,
		t.category_id,
		t.description,
		t.original_description,
		t.amount,
		t.transaction_date,
		t.transaction_type,
		t.ofx_fitid,
		t.ofx_check_number,
		t.ofx_memo,
		t.raw_ofx_data,
		t.is_classified,
		t.classification_rule_id,
		t.is_ignored,
		t.needs_review,
		t.savings_goal_id,
		t.classified_by,
		t.suggested_category_id,
		t.suggested_description,
		t.suggestion_confidence,
		t.notes,
		t.tags
	FROM transactions t
	INNER JOIN accounts a ON a.account_id = t.account_id
	WHERE a.organization_id = $1
		AND ($2::date IS NULL OR t.transaction_date >= $2::date)
		AND ($3::date IS NULL OR t.transaction_date <= $3::date)
		AND ($4::int IS NULL OR t.category_id = $4::int)
		AND ($5::int IS NULL OR t.account_id = $5::int)
		AND ($6::int IS NULL OR EXISTS (
			SELECT 1 FROM transaction_tags tt
			WHERE tt.transaction_id = t.transaction_id AND tt.tag_id = $6::int
		))
		AND ($7::text = '' OR t.description ILIKE $7::text
			OR t.original_description ILIKE $7::text
			OR t.ofx_memo ILIKE $7::text)
		AND ($8::numeric IS NULL OR ABS(t.amount) >= $8::numeric)
		AND ($9::numeric IS NULL OR ABS(t.amount) <= $9::numeric)
		AND ($10::boolean IS NULL OR t.is_ignored = $10::boolean)
		AND ($11::boolean IS NULL OR t.needs_review = $11::boolean)
	ORDER BY t.transaction_date DESC, t.created_at DESC, t.transaction_id DESC
	LIMIT $12 OFFSET $13;
`

var likeEscaper = strings.NewReplacer(`\`, `\\`, `%`, `\%`, `_`, `\_`)

func (r *repository) SearchTransactions(ctx context.Context, params searchTransactionsParams) ([]TransactionModel, error) {
	textPattern := ""
	if params.Text != "" {
		textPattern = "%" + likeEscaper.Replace(params.Text) + "%"
	}

	var result []TransactionModel
	err := r.db.Query(ctx, &result, searchTransactionsQuery,
		params.OrganizationID, params.From, params.To, params.CategoryID, params.AccountID, params.TagID,
		textPattern, params.MinAmount, params.MaxAmount, params.IsIgnored, params.NeedsReview,
		params.Limit, params.Offset)
	if err != nil {
		return nil, err
	}
	return result, nil
}
