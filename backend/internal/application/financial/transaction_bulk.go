package financial

import (
	"context"

	"github.com/catrutech/celeiro/pkg/errors"
)

// BulkUpdateTransactionItem describes the changes to one transaction. Nil fields are left untouched.
type BulkUpdateTransactionItem struct {
	TransactionID int
	CategoryID    *int
	IsIgnored     *bool
	NeedsReview   *bool
	Notes         *string
	TagIDs        *[]int // replaces the current tags; an empty list removes them all
}

type BulkUpdateTransactionsInput struct {
	OrganizationID int
	Items          []BulkUpdateTransactionItem
}

// BulkUpdateTransactionResult holds either the updated transaction or the error of its item.
type BulkUpdateTransactionResult struct {
	TransactionID int
	Transaction   Transaction
	Err           error
}

// BulkUpdateTransactions applies each item in its own database transaction: an item is
// applied completely or not at all, and never prevents the others from being applied.
func (s *service) BulkUpdateTransactions(ctx context.Context, input BulkUpdateTransactionsInput) []BulkUpdateTransactionResult {
	results := make([]BulkUpdateTransactionResult, len(input.Items))
	for i, item := range input.Items {
		transaction, err := s.bulkUpdateTransaction(ctx, input.OrganizationID, item)
		results[i] = BulkUpdateTransactionResult{
			TransactionID: item.TransactionID,
			Transaction:   transaction,
			Err:           err,
		}
	}
	return results
}

func (s *service) bulkUpdateTransaction(ctx context.Context, organizationID int, item BulkUpdateTransactionItem) (Transaction, error) {
	var transaction Transaction
	var itemErr error
	txErr := s.db.Tx(ctx, func(ctx context.Context) error {
		transaction, itemErr = s.UpdateTransaction(ctx, UpdateTransactionInput{
			TransactionID:  item.TransactionID,
			OrganizationID: organizationID,
			CategoryID:     item.CategoryID,
			Notes:          item.Notes,
			IsIgnored:      item.IsIgnored,
			NeedsReview:    item.NeedsReview,
		})
		if itemErr != nil || item.TagIDs == nil {
			return itemErr
		}
		itemErr = s.SetTransactionTags(ctx, SetTransactionTagsInput{
			TransactionID:  item.TransactionID,
			OrganizationID: organizationID,
			TagIDs:         *item.TagIDs,
		})
		return itemErr
	})
	if itemErr != nil {
		return Transaction{}, itemErr
	}
	if txErr != nil {
		return Transaction{}, errors.Wrap(txErr, "failed to commit transaction update")
	}
	return transaction, nil
}
