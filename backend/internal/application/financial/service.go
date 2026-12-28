package financial

import (
	"context"
	"database/sql"
	"fmt"
	"slices"
	"sort"
	"strings"
	"time"

	internalerrors "github.com/catrutech/celeiro/internal/errors"
	database "github.com/catrutech/celeiro/pkg/database/persistent"
	"github.com/catrutech/celeiro/pkg/errors"
	"github.com/catrutech/celeiro/pkg/logging"
	"github.com/catrutech/celeiro/pkg/metrics"
	"github.com/catrutech/celeiro/pkg/system"
	"github.com/shopspring/decimal"
)

// Amazon sync matching tolerances
const (
	// AmazonAmountTolerancePercent is the maximum percentage difference allowed between
	// Amazon order amount and transaction amount for matching (2% tolerance for rounding)
	AmazonAmountTolerancePercent = 0.02

	// AmazonDateToleranceDays is the maximum number of days difference allowed between
	// Amazon order date and transaction date (±5 days for credit card processing delays)
	AmazonDateToleranceDays = 5
)

type Service interface {
	// Categories
	GetCategories(ctx context.Context, params GetCategoriesInput) ([]Category, error)
	GetCategoryByID(ctx context.Context, params GetCategoryByIDInput) (Category, error)
	CreateCategory(ctx context.Context, params CreateCategoryInput) (Category, error)
	UpdateCategory(ctx context.Context, params UpdateCategoryInput) (Category, error)
	DeleteCategory(ctx context.Context, params DeleteCategoryInput) error

	// Accounts
	GetAccounts(ctx context.Context, params GetAccountsInput) ([]Account, error)
	GetAccountByID(ctx context.Context, params GetAccountByIDInput) (Account, error)
	CreateAccount(ctx context.Context, params CreateAccountInput) (Account, error)
	UpdateAccount(ctx context.Context, params UpdateAccountInput) (Account, error)
	DeleteAccount(ctx context.Context, params DeleteAccountInput) error

	// Transactions
	GetTransactions(ctx context.Context, params GetTransactionsInput) ([]Transaction, error)
	GetUncategorizedTransactions(ctx context.Context, params GetUncategorizedTransactionsInput) ([]Transaction, error)
	SearchTransactions(ctx context.Context, input SearchTransactionsInput) ([]Transaction, error)
	GetTransactionByID(ctx context.Context, params GetTransactionByIDInput) (Transaction, error)
	CreateTransaction(ctx context.Context, params CreateTransactionInput) (Transaction, error)
	ImportTransactionsFromOFX(ctx context.Context, params ImportOFXInput) (ImportOFXOutput, error)
	UpdateTransaction(ctx context.Context, params UpdateTransactionInput) (Transaction, error)
	BulkUpdateTransactions(ctx context.Context, input BulkUpdateTransactionsInput) []BulkUpdateTransactionResult
	DeleteTransaction(ctx context.Context, params DeleteTransactionInput) error

	// Budget Pacing
	GetControllableCategoryPacing(ctx context.Context, input GetControllableCategoryPacingInput) (*ControllableCategoryPacing, error)

	// Classification Rules
	GetClassificationRules(ctx context.Context, params GetClassificationRulesInput) ([]ClassificationRule, error)
	GetClassificationRuleByID(ctx context.Context, params GetClassificationRuleByIDInput) (ClassificationRule, error)
	CreateClassificationRule(ctx context.Context, params CreateClassificationRuleInput) (ClassificationRule, error)
	UpdateClassificationRule(ctx context.Context, params UpdateClassificationRuleInput) (ClassificationRule, error)
	DeleteClassificationRule(ctx context.Context, params DeleteClassificationRuleInput) error

	// Category Budgets
	GetCategoryBudgets(ctx context.Context, params GetCategoryBudgetsInput) ([]CategoryBudget, error)
	GetCategoryBudgetByID(ctx context.Context, params GetCategoryBudgetByIDInput) (CategoryBudget, error)
	CreateCategoryBudget(ctx context.Context, params CreateCategoryBudgetInput) (CategoryBudget, error)
	UpdateCategoryBudget(ctx context.Context, params UpdateCategoryBudgetInput) (CategoryBudget, error)
	DeleteCategoryBudget(ctx context.Context, params DeleteCategoryBudgetInput) error
	ConsolidateCategoryBudget(ctx context.Context, params ConsolidateCategoryBudgetInput) (MonthlySnapshot, error)
	CopyCategoryBudgetsFromMonth(ctx context.Context, params CopyCategoryBudgetsInput) ([]CategoryBudget, error)
	CloseMonth(ctx context.Context, params CloseMonthInput) (CloseMonthResult, error)

	// Planned Entries
	GetPlannedEntries(ctx context.Context, params GetPlannedEntriesInput) ([]PlannedEntry, error)
	GetPlannedEntryByID(ctx context.Context, params GetPlannedEntryByIDInput) (PlannedEntry, error)
	CreatePlannedEntry(ctx context.Context, params CreatePlannedEntryInput) (PlannedEntry, error)
	UpdatePlannedEntry(ctx context.Context, params UpdatePlannedEntryInput) (PlannedEntry, error)
	DeletePlannedEntry(ctx context.Context, params DeletePlannedEntryInput) error
	GenerateMonthlyInstances(ctx context.Context, params GenerateMonthlyInstancesInput) ([]PlannedEntry, error)

	// Planned Entry Statuses (Entrada Planejada)
	GetPlannedEntriesForMonth(ctx context.Context, params GetPlannedEntriesForMonthInput) ([]PlannedEntryWithStatus, error)
	MatchPlannedEntryToTransaction(ctx context.Context, params MatchPlannedEntryInput) (PlannedEntryStatus, error)
	UnmatchPlannedEntry(ctx context.Context, params UnmatchPlannedEntryInput) error
	DismissPlannedEntry(ctx context.Context, params DismissPlannedEntryInput) (PlannedEntryStatus, error)
	UndismissPlannedEntry(ctx context.Context, params UndismissPlannedEntryInput) (PlannedEntryStatus, error)
	GetPlannedEntryForTransaction(ctx context.Context, params GetPlannedEntryForTransactionInput) (*PlannedEntryWithStatus, error)

	// Monthly Snapshots
	GetMonthlySnapshots(ctx context.Context, params GetMonthlySnapshotsInput) ([]MonthlySnapshot, error)
	GetMonthlySnapshotByID(ctx context.Context, params GetMonthlySnapshotByIDInput) (MonthlySnapshot, error)

	// Income Planning
	GetIncomePlanning(ctx context.Context, input GetIncomePlanningInput) (*IncomePlanningReport, error)

	// Patterns
	CreatePattern(ctx context.Context, input CreatePatternInput) (Pattern, error)
	GetPatterns(ctx context.Context, input GetPatternsInput) ([]Pattern, error)
	GetPatternByID(ctx context.Context, input GetPatternByIDInput) (Pattern, error)
	UpdatePattern(ctx context.Context, input UpdatePatternInput) (Pattern, error)
	DeletePattern(ctx context.Context, input DeletePatternInput) error
	ApplyPatternRetroactivelySync(ctx context.Context, input ApplyPatternRetroactivelyInput) (ApplyPatternRetroactivelyOutput, error)
	ApplyPatternsToTransaction(ctx context.Context, input ApplyPatternsToTransactionInput) (bool, error)

	// Savings Goals
	GetSavingsGoals(ctx context.Context, input GetSavingsGoalsInput) ([]SavingsGoal, error)
	GetSavingsGoalByID(ctx context.Context, input GetSavingsGoalByIDInput) (SavingsGoal, error)
	GetSavingsGoalProgress(ctx context.Context, input GetSavingsGoalProgressInput) (SavingsGoalProgress, error)
	CreateSavingsGoal(ctx context.Context, input CreateSavingsGoalInput) (SavingsGoal, error)
	UpdateSavingsGoal(ctx context.Context, input UpdateSavingsGoalInput) (SavingsGoal, error)
	DeleteSavingsGoal(ctx context.Context, input DeleteSavingsGoalInput) error
	CompleteSavingsGoal(ctx context.Context, input CompleteSavingsGoalInput) (SavingsGoal, error)
	ReopenSavingsGoal(ctx context.Context, input ReopenSavingsGoalInput) (SavingsGoal, error)
	GetGoalSummary(ctx context.Context, input GetGoalSummaryInput) (SavingsGoalDetail, error)
	AddContribution(ctx context.Context, input AddContributionInput) (SavingsGoalProgress, error)

	// Amazon Sync
	SyncAmazonOrders(ctx context.Context, params SyncAmazonOrdersInput) (*SyncAmazonOrdersResult, error)

	// Tags
	GetTags(ctx context.Context, input GetTagsInput) ([]Tag, error)
	GetTagSpending(ctx context.Context, input GetTagSpendingInput) ([]TagSpending, error)
	GetTagByID(ctx context.Context, input GetTagByIDInput) (Tag, error)
	CreateTag(ctx context.Context, input CreateTagInput) (Tag, error)
	UpdateTag(ctx context.Context, input UpdateTagInput) (Tag, error)
	DeleteTag(ctx context.Context, input DeleteTagInput) error

	// Transaction Tags
	GetTransactionTags(ctx context.Context, input GetTransactionTagsInput) ([]Tag, error)
	SetTransactionTags(ctx context.Context, input SetTransactionTagsInput) error

	// Planned Entry Tags
	GetPlannedEntryTags(ctx context.Context, input GetPlannedEntryTagsInput) ([]Tag, error)
	SetPlannedEntryTags(ctx context.Context, input SetPlannedEntryTagsInput) error

	// Similarity Classification
	SuggestCategoryForTransaction(ctx context.Context, input SuggestCategoryInput) (SuggestCategoryOutput, error)
	GetTransactionsNeedingReview(ctx context.Context, input GetTransactionsNeedingReviewInput) ([]Transaction, error)
}

type service struct {
	Repository Repository
	system     *system.System
	logger     logging.Logger
	db         database.Database
	metrics    *metrics.Metrics
}

func New(
	repo Repository,
	system *system.System,
	logger logging.Logger,
	db database.Database,
	metrics *metrics.Metrics,
) Service {
	return &service{
		Repository: repo,
		system:     system,
		logger:     logger,
		db:         db,
		metrics:    metrics,
	}
}

// ============================================================================
// Categories
// ============================================================================

type GetCategoriesInput struct {
	OrganizationID int
	IncludeSystem  bool
}

func (s *service) GetCategories(ctx context.Context, params GetCategoriesInput) ([]Category, error) {
	models, err := s.Repository.FetchCategories(ctx, fetchCategoriesParams{
		OrganizationID: &params.OrganizationID,
		IncludeSystem:  params.IncludeSystem,
	})
	if err != nil {
		return nil, errors.Wrap(err, "failed to fetch categories")
	}

	return Categories{}.FromModel(models), nil
}

type GetCategoryByIDInput struct {
	CategoryID     int
	OrganizationID int
}

func (s *service) GetCategoryByID(ctx context.Context, params GetCategoryByIDInput) (Category, error) {
	model, err := s.Repository.FetchCategoryByID(ctx, fetchCategoryByIDParams{
		CategoryID:     params.CategoryID,
		OrganizationID: params.OrganizationID,
	})
	if err != nil {
		return Category{}, errors.Wrap(err, "failed to fetch category")
	}

	return Category{}.FromModel(&model), nil
}

type CreateCategoryInput struct {
	UserID         int
	OrganizationID int
	Name           string
	Icon           string
	Color          string
	CategoryType   string
}

func (s *service) CreateCategory(ctx context.Context, params CreateCategoryInput) (Category, error) {
	model, err := s.Repository.InsertCategory(ctx, insertCategoryParams{
		UserID:         params.UserID,
		OrganizationID: params.OrganizationID,
		Name:           params.Name,
		Icon:           params.Icon,
		Color:          params.Color,
		CategoryType:   params.CategoryType,
	})
	if err != nil {
		return Category{}, errors.Wrap(err, "failed to create category")
	}

	return Category{}.FromModel(&model), nil
}

type UpdateCategoryInput struct {
	CategoryID     int
	OrganizationID int
	Name           *string
	Icon           *string
	Color          *string
	CategoryType   *string
	IsControllable *bool
}

func (s *service) UpdateCategory(ctx context.Context, params UpdateCategoryInput) (Category, error) {
	model, err := s.Repository.ModifyCategory(ctx, modifyCategoryParams{
		CategoryID:     params.CategoryID,
		OrganizationID: params.OrganizationID,
		Name:           params.Name,
		Icon:           params.Icon,
		Color:          params.Color,
		CategoryType:   params.CategoryType,
		IsControllable: params.IsControllable,
	})
	if err != nil {
		return Category{}, errors.Wrap(err, "failed to update category")
	}

	return Category{}.FromModel(&model), nil
}

type DeleteCategoryInput struct {
	CategoryID     int
	OrganizationID int
}

func (s *service) DeleteCategory(ctx context.Context, params DeleteCategoryInput) error {
	err := s.Repository.RemoveCategory(ctx, removeCategoryParams{
		CategoryID:     params.CategoryID,
		OrganizationID: params.OrganizationID,
	})
	if err != nil {
		return errors.Wrap(err, "failed to delete category")
	}

	return nil
}

// ============================================================================
// Accounts
// ============================================================================

type GetAccountsInput struct {
	UserID         int
	OrganizationID int
	IsActive       *bool
}

func (s *service) GetAccounts(ctx context.Context, params GetAccountsInput) ([]Account, error) {
	models, err := s.Repository.FetchAccounts(ctx, fetchAccountsParams{
		UserID:         params.UserID,
		OrganizationID: params.OrganizationID,
		IsActive:       params.IsActive,
	})
	if err != nil {
		return nil, errors.Wrap(err, "failed to fetch accounts")
	}

	return Accounts{}.FromModel(models), nil
}

type GetAccountByIDInput struct {
	AccountID      int
	UserID         int
	OrganizationID int
}

func (s *service) GetAccountByID(ctx context.Context, params GetAccountByIDInput) (Account, error) {
	model, err := s.Repository.FetchAccountByID(ctx, fetchAccountByIDParams{
		AccountID:      params.AccountID,
		UserID:         params.UserID,
		OrganizationID: params.OrganizationID,
	})
	if err != nil {
		return Account{}, errors.Wrap(err, "failed to fetch account")
	}

	return Account{}.FromModel(&model), nil
}

type CreateAccountInput struct {
	UserID         int
	OrganizationID int
	Name           string
	AccountType    string
	BankName       string
	Balance        decimal.Decimal
	Currency       string
}

func (s *service) CreateAccount(ctx context.Context, params CreateAccountInput) (Account, error) {
	model, err := s.Repository.InsertAccount(ctx, insertAccountParams{
		UserID:         params.UserID,
		OrganizationID: params.OrganizationID,
		Name:           params.Name,
		AccountType:    params.AccountType,
		BankName:       params.BankName,
		Balance:        params.Balance,
		Currency:       params.Currency,
	})
	if err != nil {
		return Account{}, errors.Wrap(err, "failed to create account")
	}

	return Account{}.FromModel(&model), nil
}

type UpdateAccountInput struct {
	AccountID      int
	UserID         int
	OrganizationID int
	Name           *string
	BankName       *string
	Balance        *decimal.Decimal
	IsActive       *bool
}

func (s *service) UpdateAccount(ctx context.Context, params UpdateAccountInput) (Account, error) {
	model, err := s.Repository.ModifyAccount(ctx, modifyAccountParams{
		AccountID:      params.AccountID,
		UserID:         params.UserID,
		OrganizationID: params.OrganizationID,
		Name:           params.Name,
		BankName:       params.BankName,
		Balance:        params.Balance,
		IsActive:       params.IsActive,
	})
	if err != nil {
		return Account{}, errors.Wrap(err, "failed to update account")
	}

	return Account{}.FromModel(&model), nil
}

type DeleteAccountInput struct {
	AccountID      int
	UserID         int
	OrganizationID int
}

func (s *service) DeleteAccount(ctx context.Context, params DeleteAccountInput) error {
	err := s.Repository.RemoveAccount(ctx, removeAccountParams{
		AccountID:      params.AccountID,
		UserID:         params.UserID,
		OrganizationID: params.OrganizationID,
	})
	if err != nil {
		return errors.Wrap(err, "failed to delete account")
	}

	return nil
}

// ============================================================================
// Transactions
// ============================================================================

type GetTransactionsInput struct {
	AccountID      int
	OrganizationID int
	Limit          int
	Offset         int
}

func (s *service) GetTransactions(ctx context.Context, params GetTransactionsInput) ([]Transaction, error) {
	// Set default limit if not provided
	if params.Limit == 0 {
		params.Limit = 100
	}

	models, err := s.Repository.FetchTransactions(ctx, fetchTransactionsParams{
		AccountID:      params.AccountID,
		OrganizationID: params.OrganizationID,
		Limit:          params.Limit,
		Offset:         params.Offset,
	})
	if err != nil {
		return nil, errors.Wrap(err, "failed to fetch transactions")
	}

	return Transactions{}.FromModel(models), nil
}

type GetUncategorizedTransactionsInput struct {
	OrganizationID int
	Limit          int
	Offset         int
}

func (s *service) GetUncategorizedTransactions(ctx context.Context, params GetUncategorizedTransactionsInput) ([]Transaction, error) {
	models, err := s.Repository.FetchUncategorizedTransactions(ctx, fetchUncategorizedTransactionsParams{
		OrganizationID: params.OrganizationID,
	})
	if err != nil {
		return nil, errors.Wrap(err, "failed to fetch uncategorized transactions")
	}

	// Apply limit and offset in memory if needed
	start := params.Offset
	end := params.Offset + params.Limit

	if start >= len(models) {
		return []Transaction{}, nil
	}

	if end > len(models) {
		end = len(models)
	}

	if params.Limit > 0 {
		models = models[start:end]
	}

	return Transactions{}.FromModel(models), nil
}

type GetTransactionByIDInput struct {
	TransactionID  int
	OrganizationID int
}

func (s *service) GetTransactionByID(ctx context.Context, params GetTransactionByIDInput) (Transaction, error) {
	model, err := s.Repository.FetchTransactionByID(ctx, fetchTransactionByIDParams{
		TransactionID:  params.TransactionID,
		OrganizationID: params.OrganizationID,
	})
	if err != nil {
		return Transaction{}, errors.Wrap(err, "failed to fetch transaction")
	}

	return Transaction{}.FromModel(&model), nil
}

type CreateTransactionInput struct {
	AccountID       int
	UserID          int
	OrganizationID  int
	CategoryID      *int
	Description     string
	Amount          decimal.Decimal
	TransactionDate string
	TransactionType string
	Notes           string
}

func parseTransactionDate(value string) (time.Time, error) {
	for _, layout := range []string{"2006-01-02", time.RFC3339} {
		if parsed, err := time.Parse(layout, value); err == nil {
			return parsed, nil
		}
	}
	return time.Time{}, errors.New("invalid transaction date")
}

// validateCategoryTransactionType validates that the category type matches the transaction type.
// Income categories can only be assigned to credit transactions (money in).
// Expense categories can only be assigned to debit transactions (money out).
func (s *service) validateCategoryTransactionType(ctx context.Context, categoryID int, transactionType string, organizationID int) error {
	category, err := s.Repository.FetchCategoryByID(ctx, fetchCategoryByIDParams{
		CategoryID:     categoryID,
		OrganizationID: organizationID,
	})
	if errors.Is(err, sql.ErrNoRows) {
		return errors.Wrap(internalerrors.ErrCategoryNotFound, "category %d", categoryID)
	}
	if err != nil {
		return errors.Wrap(err, "failed to fetch category for validation")
	}

	// Income categories must be assigned to credit transactions
	if category.CategoryType == "income" && transactionType == "debit" {
		return errors.Wrap(internalerrors.ErrCategoryTypeMismatch, "cannot assign income category to a debit (expense) transaction")
	}

	// Expense categories must be assigned to debit transactions
	if category.CategoryType == "expense" && transactionType == "credit" {
		return errors.Wrap(internalerrors.ErrCategoryTypeMismatch, "cannot assign expense category to a credit (income) transaction")
	}

	return nil
}

func (s *service) CreateTransaction(ctx context.Context, params CreateTransactionInput) (Transaction, error) {
	transactionDate, err := parseTransactionDate(params.TransactionDate)
	if err != nil {
		return Transaction{}, internalerrors.NewInvalidTimeFormatError("transaction_date")
	}
	if err := s.ensureMonthOpen(ctx, monthClosureParams{
		OrganizationID: params.OrganizationID,
		Month:          int(transactionDate.Month()),
		Year:           transactionDate.Year(),
	}); err != nil {
		return Transaction{}, err
	}

	// Validate category type matches transaction type if category is provided
	if params.CategoryID != nil {
		if err := s.validateCategoryTransactionType(ctx, *params.CategoryID, params.TransactionType, params.OrganizationID); err != nil {
			return Transaction{}, err
		}
	}

	model, err := s.Repository.InsertTransaction(ctx, insertTransactionParams{
		AccountID:           params.AccountID,
		CategoryID:          params.CategoryID,
		Description:         params.Description,
		OriginalDescription: params.Description,
		Amount:              params.Amount,
		TransactionDate:     params.TransactionDate,
		TransactionType:     params.TransactionType,
		Notes:               params.Notes,
	})
	if err != nil {
		return Transaction{}, errors.Wrap(err, "failed to create transaction")
	}

	return Transaction{}.FromModel(&model), nil
}

type ImportOFXInput struct {
	AccountID      int
	UserID         int
	OrganizationID int
	OFXData        []byte
}

type ImportOFXOutput struct {
	ImportedCount          int
	DuplicateCount         int
	ErrorCount             int
	PatternMatchedCount    int
	SimilarityMatchedCount int
	SuggestedCount         int
	// SkippedClosedMonthCount counts transactions left out because their month is closed.
	SkippedClosedMonthCount int
	Transactions            []Transaction
}

// ImportTransactionsFromOFX parses OFX data and imports transactions
// separateLaterRefunds gives a refund its own FITID when its purchase came in an earlier file.
// Nubank repeats the FITID of the purchase, so the upsert would overwrite the stored purchase.
// Both sides of a bill payment also share a FITID, but they have the same amount and date.
func (s *service) separateLaterRefunds(ctx context.Context, accountID int, transactions []OFXTransaction) error {
	fitIDs := make([]string, len(transactions))
	for i, tx := range transactions {
		fitIDs[i] = tx.FITID
	}
	stored, err := s.Repository.FetchTransactionsByFITIDs(ctx, fetchTransactionsByFITIDsParams{AccountID: accountID, FITIDs: fitIDs})
	if err != nil {
		return err
	}
	storedByFITID := make(map[string]TransactionModel, len(stored))
	for _, tx := range stored {
		if tx.OFXFitID != nil {
			storedByFITID[*tx.OFXFitID] = tx
		}
	}
	for i := range transactions {
		tx := &transactions[i]
		existing, found := storedByFITID[tx.FITID]
		if !found || tx.Type != TransactionTypeCredit || existing.TransactionType != TransactionTypeDebit {
			continue
		}
		sameDate := existing.TransactionDate.Format(time.DateOnly) == tx.DatePosted.Format(time.DateOnly)
		if existing.Amount.Equal(tx.Amount.Abs()) && sameDate {
			continue
		}
		tx.FITID += "#credit-" + tx.DatePosted.Format("20060102")
	}
	return nil
}

func (s *service) ImportTransactionsFromOFX(ctx context.Context, params ImportOFXInput) (ImportOFXOutput, error) {
	// Start metrics tracking
	importStart := s.system.Time.Now()
	if s.metrics != nil && s.metrics.OFXImportTotal != nil {
		s.metrics.OFXImportTotal.Add(ctx, 1)
	}

	// Verify account ownership
	_, err := s.Repository.FetchAccountByID(ctx, fetchAccountByIDParams{
		AccountID:      params.AccountID,
		UserID:         params.UserID,
		OrganizationID: params.OrganizationID,
	})
	if err != nil {
		if s.metrics != nil && s.metrics.OFXImportFailure != nil {
			s.metrics.OFXImportFailure.Add(ctx, 1)
		}
		return ImportOFXOutput{}, errors.Wrap(err, "account not found or access denied")
	}

	// Parse OFX data
	parser := NewOFXParser()
	parseStart := s.system.Time.Now()
	ofxTransactions, err := parser.ParseOFX(params.OFXData)
	parseDuration := s.system.Time.Now().Sub(parseStart).Seconds()

	// Record parse metrics
	if s.metrics != nil && s.metrics.OFXParseDuration != nil {
		s.metrics.OFXParseDuration.Record(ctx, parseDuration)
	}

	if err != nil {
		if s.metrics != nil {
			if s.metrics.OFXParseErrors != nil {
				s.metrics.OFXParseErrors.Add(ctx, 1)
			}
			if s.metrics.OFXImportFailure != nil {
				s.metrics.OFXImportFailure.Add(ctx, 1)
			}
		}
		return ImportOFXOutput{}, errors.Wrap(err, "failed to parse OFX file")
	}

	// Record transaction count
	if s.metrics != nil && s.metrics.OFXTransactionCount != nil {
		s.metrics.OFXTransactionCount.Record(ctx, int64(len(ofxTransactions)))
	}

	if err := s.separateLaterRefunds(ctx, params.AccountID, ofxTransactions); err != nil {
		return ImportOFXOutput{}, errors.Wrap(err, "failed to match stored transactions")
	}

	// Convert OFX transactions to repository insert params
	insertParams := make([]insertTransactionParams, 0, len(ofxTransactions))
	// A card bill spans two calendar months, so a closed month must not block the open one.
	monthIsClosed := make(map[[2]int]bool)
	skippedClosedMonthCount := 0
	for _, ofxTx := range ofxTransactions {
		monthKey := [2]int{ofxTx.DatePosted.Year(), int(ofxTx.DatePosted.Month())}
		closed, checked := monthIsClosed[monthKey]
		if !checked {
			err := s.ensureMonthOpen(ctx, monthClosureParams{
				OrganizationID: params.OrganizationID,
				Month:          monthKey[1],
				Year:           monthKey[0],
			})
			if err != nil && !errors.Is(err, internalerrors.ErrMonthClosed) {
				return ImportOFXOutput{}, err
			}
			closed = err != nil
			monthIsClosed[monthKey] = closed
		}
		if closed {
			skippedClosedMonthCount++
			continue
		}
		insertParams = append(insertParams, ofxTx.ToInsertParams(params.AccountID))
	}
	if len(insertParams) == 0 {
		return ImportOFXOutput{}, internalerrors.ErrMonthClosed
	}

	// Bulk insert with deduplication
	inserted, err := s.Repository.BulkInsertTransactions(ctx, bulkInsertTransactionsParams{
		Transactions: insertParams,
	})
	if err != nil {
		return ImportOFXOutput{}, errors.Wrap(err, "failed to insert transactions")
	}

	// Calculate statistics
	importedCount := len(inserted)
	duplicateCount := len(insertParams) - importedCount

	// Phase 1: Auto-match imported transactions using patterns (regex-based)
	patternMatchedCount := 0
	patternMatchedIDs := make(map[int]bool)
	for _, tx := range inserted {
		matched, err := s.ApplyPatternsToTransaction(ctx, ApplyPatternsToTransactionInput{
			TransactionID:  tx.TransactionID,
			UserID:         params.UserID,
			OrganizationID: params.OrganizationID,
		})
		if err != nil {
			s.logger.Warn(ctx, "Failed to apply advanced patterns to transaction",
				"transaction_id", tx.TransactionID,
				"error", err.Error(),
			)
			continue
		}
		if matched {
			patternMatchedCount++
			patternMatchedIDs[tx.TransactionID] = true
		}
	}

	// Phase 2: Similarity-based classification for transactions not matched by patterns
	similarityMatchedCount := 0
	suggestedCount := 0
	for _, tx := range inserted {
		if patternMatchedIDs[tx.TransactionID] || tx.CategoryID != nil || tx.IsIgnored {
			continue // preserve existing classifications and ignored transactions on re-import
		}
		if tx.OriginalDescription == nil || *tx.OriginalDescription == "" {
			continue // manual transactions have no original_description
		}

		suggestion, err := s.SuggestCategoryForTransaction(ctx, SuggestCategoryInput{
			OriginalDescription: *tx.OriginalDescription,
			OrganizationID:      params.OrganizationID,
			TransactionType:     tx.TransactionType,
		})
		if err != nil {
			s.logger.Warn(ctx, "Similarity suggestion failed",
				"transaction_id", tx.TransactionID,
				"error", err.Error(),
			)
			continue
		}

		if suggestion.CategoryID == nil {
			continue // no similar history found
		}

		if !suggestion.IsAmbiguous && suggestion.Confidence >= SimilarityAutoClassifyMinScore {
			// Unambiguous + high confidence → auto-classify (category + description)
			classifiedBy := ClassifiedBySimilarity
			err = s.Repository.SetTransactionSimilarityResult(ctx, setTransactionSimilarityResultParams{
				TransactionID:        tx.TransactionID,
				CategoryID:           suggestion.CategoryID,
				Description:          suggestion.SuggestedDescription,
				IsClassified:         true,
				ClassifiedBy:         &classifiedBy,
				SuggestedCategoryID:  suggestion.CategoryID,
				SuggestedDescription: suggestion.SuggestedDescription,
				SuggestionConfidence: &suggestion.Confidence,
			})
			if err != nil {
				s.logger.Warn(ctx, "Failed to auto-classify transaction",
					"transaction_id", tx.TransactionID,
					"error", err.Error(),
				)
				continue
			}
			similarityMatchedCount++
		} else {
			// Ambiguous or low confidence → store suggestion only
			err = s.Repository.SetTransactionSimilarityResult(ctx, setTransactionSimilarityResultParams{
				TransactionID:        tx.TransactionID,
				SuggestedCategoryID:  suggestion.CategoryID,
				SuggestedDescription: suggestion.SuggestedDescription,
				SuggestionConfidence: &suggestion.Confidence,
			})
			if err != nil {
				s.logger.Warn(ctx, "Failed to store category suggestion",
					"transaction_id", tx.TransactionID,
					"error", err.Error(),
				)
				continue
			}
			suggestedCount++
		}
	}

	// Record successful import metrics
	importDuration := s.system.Time.Now().Sub(importStart).Seconds()
	if s.metrics != nil {
		if s.metrics.OFXImportSuccess != nil {
			s.metrics.OFXImportSuccess.Add(ctx, 1)
		}
		if s.metrics.OFXImportDuration != nil {
			s.metrics.OFXImportDuration.Record(ctx, importDuration)
		}
	}

	s.logger.Info(ctx, "OFX import completed",
		"account_id", params.AccountID,
		"total_parsed", len(ofxTransactions),
		"imported", importedCount,
		"duplicates", duplicateCount,
		"skipped_closed_month", skippedClosedMonthCount,
		"pattern_matched", patternMatchedCount,
		"similarity_matched", similarityMatchedCount,
		"suggested", suggestedCount,
		"duration_seconds", importDuration,
	)

	return ImportOFXOutput{
		ImportedCount:           importedCount,
		DuplicateCount:          duplicateCount,
		ErrorCount:              0,
		PatternMatchedCount:     patternMatchedCount,
		SimilarityMatchedCount:  similarityMatchedCount,
		SuggestedCount:          suggestedCount,
		SkippedClosedMonthCount: skippedClosedMonthCount,
		Transactions:            Transactions{}.FromModel(inserted),
	}, nil
}

type UpdateTransactionInput struct {
	TransactionID  int
	OrganizationID int
	CategoryID     *int
	Description    *string
	Amount         *decimal.Decimal
	Notes          *string
	IsIgnored      *bool
	NeedsReview    *bool
}

func (s *service) UpdateTransaction(ctx context.Context, params UpdateTransactionInput) (Transaction, error) {
	existingTx, err := s.Repository.FetchTransactionByID(ctx, fetchTransactionByIDParams{
		TransactionID:  params.TransactionID,
		OrganizationID: params.OrganizationID,
	})
	if err != nil {
		return Transaction{}, errors.Wrap(err, "failed to fetch transaction for validation")
	}
	if err := s.ensureMonthOpen(ctx, monthClosureParams{
		OrganizationID: params.OrganizationID,
		Month:          int(existingTx.TransactionDate.Month()),
		Year:           existingTx.TransactionDate.Year(),
	}); err != nil {
		return Transaction{}, err
	}

	// Validate category type matches transaction type if category is being updated
	if params.CategoryID != nil {
		if err := s.validateCategoryTransactionType(ctx, *params.CategoryID, existingTx.TransactionType, params.OrganizationID); err != nil {
			return Transaction{}, err
		}
	}

	model, err := s.Repository.ModifyTransaction(ctx, modifyTransactionParams{
		TransactionID:  params.TransactionID,
		OrganizationID: params.OrganizationID,
		CategoryID:     params.CategoryID,
		Description:    params.Description,
		Amount:         params.Amount,
		Notes:          params.Notes,
		IsIgnored:      params.IsIgnored,
		NeedsReview:    params.NeedsReview,
	})
	if err != nil {
		return Transaction{}, errors.Wrap(err, "failed to update transaction")
	}

	return Transaction{}.FromModel(&model), nil
}

type DeleteTransactionInput struct {
	TransactionID  int
	OrganizationID int
}

func (s *service) DeleteTransaction(ctx context.Context, params DeleteTransactionInput) error {
	err := s.Repository.RemoveTransaction(ctx, removeTransactionParams{
		TransactionID:  params.TransactionID,
		OrganizationID: params.OrganizationID,
	})
	if err != nil {
		return errors.Wrap(err, "failed to delete transaction")
	}

	return nil
}

// ============================================================================
// ============================================================================
// Classification Rules
// ============================================================================

type GetClassificationRulesInput struct {
	UserID   int
	IsActive *bool
}

func (s *service) GetClassificationRules(ctx context.Context, params GetClassificationRulesInput) ([]ClassificationRule, error) {
	models, err := s.Repository.FetchClassificationRules(ctx, fetchClassificationRulesParams{
		UserID:   params.UserID,
		IsActive: params.IsActive,
	})
	if err != nil {
		return nil, errors.Wrap(err, "failed to fetch classification rules")
	}

	return ClassificationRules{}.FromModel(models), nil
}

type GetClassificationRuleByIDInput struct {
	RuleID int
	UserID int
}

func (s *service) GetClassificationRuleByID(ctx context.Context, params GetClassificationRuleByIDInput) (ClassificationRule, error) {
	model, err := s.Repository.FetchClassificationRuleByID(ctx, fetchClassificationRuleByIDParams{
		RuleID: params.RuleID,
		UserID: params.UserID,
	})
	if err != nil {
		return ClassificationRule{}, errors.Wrap(err, "failed to fetch classification rule")
	}

	return ClassificationRule{}.FromModel(&model), nil
}

type CreateClassificationRuleInput struct {
	UserID               int
	CategoryID           int
	Name                 string
	Priority             int
	MatchDescription     *string
	MatchAmountMin       *decimal.Decimal
	MatchAmountMax       *decimal.Decimal
	MatchTransactionType *string
}

func (s *service) CreateClassificationRule(ctx context.Context, params CreateClassificationRuleInput) (ClassificationRule, error) {
	model, err := s.Repository.InsertClassificationRule(ctx, insertClassificationRuleParams{
		UserID:               params.UserID,
		CategoryID:           params.CategoryID,
		Name:                 params.Name,
		Priority:             params.Priority,
		MatchDescription:     params.MatchDescription,
		MatchAmountMin:       params.MatchAmountMin,
		MatchAmountMax:       params.MatchAmountMax,
		MatchTransactionType: params.MatchTransactionType,
	})
	if err != nil {
		return ClassificationRule{}, errors.Wrap(err, "failed to create classification rule")
	}

	return ClassificationRule{}.FromModel(&model), nil
}

type UpdateClassificationRuleInput struct {
	RuleID               int
	UserID               int
	CategoryID           *int
	Name                 *string
	Priority             *int
	MatchDescription     *string
	MatchAmountMin       *decimal.Decimal
	MatchAmountMax       *decimal.Decimal
	MatchTransactionType *string
	IsActive             *bool
}

func (s *service) UpdateClassificationRule(ctx context.Context, params UpdateClassificationRuleInput) (ClassificationRule, error) {
	model, err := s.Repository.ModifyClassificationRule(ctx, modifyClassificationRuleParams{
		RuleID:               params.RuleID,
		UserID:               params.UserID,
		CategoryID:           params.CategoryID,
		Name:                 params.Name,
		Priority:             params.Priority,
		MatchDescription:     params.MatchDescription,
		MatchAmountMin:       params.MatchAmountMin,
		MatchAmountMax:       params.MatchAmountMax,
		MatchTransactionType: params.MatchTransactionType,
		IsActive:             params.IsActive,
	})
	if err != nil {
		return ClassificationRule{}, errors.Wrap(err, "failed to update classification rule")
	}

	return ClassificationRule{}.FromModel(&model), nil
}

type DeleteClassificationRuleInput struct {
	RuleID int
	UserID int
}

func (s *service) DeleteClassificationRule(ctx context.Context, params DeleteClassificationRuleInput) error {
	err := s.Repository.RemoveClassificationRule(ctx, removeClassificationRuleParams{
		RuleID: params.RuleID,
		UserID: params.UserID,
	})
	if err != nil {
		return errors.Wrap(err, "failed to delete classification rule")
	}

	return nil
}

// ============================================================================
// Category Budgets
// ============================================================================

type GetCategoryBudgetsInput struct {
	UserID         int
	OrganizationID int
	Month          *int
	Year           *int
	CategoryID     *int
}

func (s *service) GetCategoryBudgets(ctx context.Context, params GetCategoryBudgetsInput) ([]CategoryBudget, error) {
	models, err := s.Repository.FetchCategoryBudgets(ctx, fetchCategoryBudgetsParams{
		UserID:         params.UserID,
		OrganizationID: params.OrganizationID,
		Month:          params.Month,
		Year:           params.Year,
		CategoryID:     params.CategoryID,
	})
	if err != nil {
		return nil, errors.Wrap(err, "failed to fetch category budgets")
	}

	return CategoryBudgets{}.FromModel(models), nil
}

type GetCategoryBudgetByIDInput struct {
	CategoryBudgetID int
	UserID           int
	OrganizationID   int
}

func (s *service) GetCategoryBudgetByID(ctx context.Context, params GetCategoryBudgetByIDInput) (CategoryBudget, error) {
	model, err := s.Repository.FetchCategoryBudgetByID(ctx, fetchCategoryBudgetByIDParams{
		CategoryBudgetID: params.CategoryBudgetID,
		UserID:           params.UserID,
		OrganizationID:   params.OrganizationID,
	})
	if err != nil {
		return CategoryBudget{}, errors.Wrap(err, "failed to fetch category budget")
	}

	return CategoryBudget{}.FromModel(&model), nil
}

type CreateCategoryBudgetInput struct {
	UserID           int
	OrganizationID   int
	CategoryID       int
	Month            int
	Year             int
	ControlledAmount decimal.Decimal
	Granularity      *int
}

func (s *service) CreateCategoryBudget(ctx context.Context, params CreateCategoryBudgetInput) (CategoryBudget, error) {
	if err := s.ensureMonthOpen(ctx, monthClosureParams{
		OrganizationID: params.OrganizationID,
		Month:          params.Month,
		Year:           params.Year,
	}); err != nil {
		return CategoryBudget{}, err
	}

	model, err := s.Repository.InsertCategoryBudget(ctx, insertCategoryBudgetParams{
		UserID:           params.UserID,
		OrganizationID:   params.OrganizationID,
		CategoryID:       params.CategoryID,
		Month:            params.Month,
		Year:             params.Year,
		ControlledAmount: params.ControlledAmount,
		Granularity:      params.Granularity,
	})
	if err != nil {
		return CategoryBudget{}, errors.Wrap(err, "failed to create category budget")
	}

	return CategoryBudget{}.FromModel(&model), nil
}

type UpdateCategoryBudgetInput struct {
	CategoryBudgetID int
	UserID           int
	OrganizationID   int
	ControlledAmount *decimal.Decimal
	Granularity      *int
	GranularitySet   bool
}

func (s *service) UpdateCategoryBudget(ctx context.Context, params UpdateCategoryBudgetInput) (CategoryBudget, error) {
	existing, err := s.Repository.FetchCategoryBudgetByID(ctx, fetchCategoryBudgetByIDParams{
		CategoryBudgetID: params.CategoryBudgetID,
		UserID:           params.UserID,
		OrganizationID:   params.OrganizationID,
	})
	if err != nil {
		return CategoryBudget{}, errors.Wrap(err, "failed to fetch category budget")
	}
	if err := s.ensureMonthOpen(ctx, monthClosureParams{
		OrganizationID: params.OrganizationID,
		Month:          existing.Month,
		Year:           existing.Year,
	}); err != nil {
		return CategoryBudget{}, err
	}

	model, err := s.Repository.ModifyCategoryBudget(ctx, modifyCategoryBudgetParams{
		CategoryBudgetID: params.CategoryBudgetID,
		UserID:           params.UserID,
		OrganizationID:   params.OrganizationID,
		ControlledAmount: params.ControlledAmount,
		Granularity:      params.Granularity,
		GranularitySet:   params.GranularitySet,
	})
	if err != nil {
		return CategoryBudget{}, errors.Wrap(err, "failed to update category budget")
	}

	return CategoryBudget{}.FromModel(&model), nil
}

type DeleteCategoryBudgetInput struct {
	CategoryBudgetID int
	UserID           int
	OrganizationID   int
}

func (s *service) DeleteCategoryBudget(ctx context.Context, params DeleteCategoryBudgetInput) error {
	existing, err := s.Repository.FetchCategoryBudgetByID(ctx, fetchCategoryBudgetByIDParams{
		CategoryBudgetID: params.CategoryBudgetID,
		UserID:           params.UserID,
		OrganizationID:   params.OrganizationID,
	})
	if err != nil {
		return errors.Wrap(err, "failed to fetch category budget")
	}
	if err := s.ensureMonthOpen(ctx, monthClosureParams{
		OrganizationID: params.OrganizationID,
		Month:          existing.Month,
		Year:           existing.Year,
	}); err != nil {
		return err
	}

	err = s.Repository.RemoveCategoryBudget(ctx, removeCategoryBudgetParams{
		CategoryBudgetID: params.CategoryBudgetID,
		UserID:           params.UserID,
		OrganizationID:   params.OrganizationID,
	})
	if err != nil {
		return errors.Wrap(err, "failed to delete category budget")
	}

	return nil
}

func (s *service) ensureMonthOpen(ctx context.Context, params monthClosureParams) error {
	closed, err := s.Repository.IsMonthClosed(ctx, params)
	if err != nil {
		return errors.Wrap(err, "failed to check month closure")
	}
	if closed {
		return internalerrors.ErrMonthClosed
	}
	return nil
}

type ConsolidateCategoryBudgetInput struct {
	CategoryBudgetID int
	UserID           int
	OrganizationID   int
}

// ConsolidateCategoryBudget consolidates a budget and creates a snapshot
func (s *service) ConsolidateCategoryBudget(ctx context.Context, params ConsolidateCategoryBudgetInput) (MonthlySnapshot, error) {
	// Fetch the budget
	budget, err := s.Repository.FetchCategoryBudgetByID(ctx, fetchCategoryBudgetByIDParams{
		CategoryBudgetID: params.CategoryBudgetID,
		UserID:           params.UserID,
		OrganizationID:   params.OrganizationID,
	})
	if err != nil {
		return MonthlySnapshot{}, errors.Wrap(err, "failed to fetch budget for consolidation")
	}

	// Check if already consolidated
	if budget.IsConsolidated {
		return MonthlySnapshot{}, errors.New("budget already consolidated")
	}

	// Fetch actual spending for the category/month/year
	spending, err := s.Repository.FetchSpendingByCategory(ctx, fetchSpendingByCategoryParams{
		OrganizationID: params.OrganizationID,
		Month:          budget.Month,
		Year:           budget.Year,
	})
	if err != nil {
		return MonthlySnapshot{}, errors.Wrap(err, "failed to fetch spending")
	}

	actualAmount := spending[budget.CategoryID]
	if actualAmount.IsZero() {
		actualAmount = decimal.Zero
	}

	// Calculate total planned: sum of planned entries + controlled amount
	plannedEntrySums, err := s.Repository.FetchPlannedEntrySumsByCategory(ctx, fetchPlannedEntrySumsByCategoryParams{
		OrganizationID: params.OrganizationID,
	})
	if err != nil {
		return MonthlySnapshot{}, errors.Wrap(err, "failed to fetch planned entry sums")
	}
	totalPlanned := plannedEntrySums[budget.CategoryID].Add(budget.ControlledAmount)

	// Calculate variance percentage
	variancePercent := decimal.Zero
	if totalPlanned.GreaterThan(decimal.Zero) {
		variance := actualAmount.Sub(totalPlanned)
		variancePercent = variance.Div(totalPlanned).Mul(decimal.NewFromInt(100))
	}

	// Create snapshot
	snapshot, err := s.Repository.InsertMonthlySnapshot(ctx, insertMonthlySnapshotParams{
		UserID:          params.UserID,
		OrganizationID:  params.OrganizationID,
		CategoryID:      budget.CategoryID,
		Month:           budget.Month,
		Year:            budget.Year,
		PlannedAmount:   totalPlanned,
		ActualAmount:    actualAmount,
		VariancePercent: variancePercent,
		BudgetType:      "controlled",
	})
	if err != nil {
		return MonthlySnapshot{}, errors.Wrap(err, "failed to create snapshot")
	}

	// Mark budget as consolidated
	isConsolidated := true
	_, err = s.Repository.ModifyCategoryBudget(ctx, modifyCategoryBudgetParams{
		CategoryBudgetID: params.CategoryBudgetID,
		UserID:           params.UserID,
		OrganizationID:   params.OrganizationID,
		IsConsolidated:   &isConsolidated,
	})
	if err != nil {
		return MonthlySnapshot{}, errors.Wrap(err, "failed to mark budget as consolidated")
	}

	return MonthlySnapshot{}.FromModel(&snapshot), nil
}

// CopyCategoryBudgetsInput contains the parameters for copying budgets
type CopyCategoryBudgetsInput struct {
	UserID         int
	OrganizationID int
	SourceMonth    int
	SourceYear     int
	TargetMonth    int
	TargetYear     int
}

func (s *service) CopyCategoryBudgetsFromMonth(ctx context.Context, params CopyCategoryBudgetsInput) ([]CategoryBudget, error) {
	// Fetch all budgets from the source month
	sourceBudgets, err := s.Repository.FetchCategoryBudgets(ctx, fetchCategoryBudgetsParams{
		UserID:         params.UserID,
		OrganizationID: params.OrganizationID,
		Month:          &params.SourceMonth,
		Year:           &params.SourceYear,
	})
	if err != nil {
		return nil, errors.Wrap(err, "failed to fetch source month budgets")
	}

	// If no budgets in source month, return empty array (not an error)
	if len(sourceBudgets) == 0 {
		return []CategoryBudget{}, nil
	}

	// Check if target month already has budgets
	existingBudgets, err := s.Repository.FetchCategoryBudgets(ctx, fetchCategoryBudgetsParams{
		UserID:         params.UserID,
		OrganizationID: params.OrganizationID,
		Month:          &params.TargetMonth,
		Year:           &params.TargetYear,
	})
	if err != nil {
		return nil, errors.Wrap(err, "failed to check existing budgets")
	}

	// Build a map of existing category IDs in target month
	existingCategoryIDs := make(map[int]bool)
	for _, b := range existingBudgets {
		existingCategoryIDs[b.CategoryID] = true
	}

	// Create new budgets for the target month (skip categories that already exist)
	// Initialize as empty slice (not nil) to ensure JSON returns [] instead of omitting the field
	createdBudgets := make([]CategoryBudget, 0)
	for _, src := range sourceBudgets {
		// Skip if category already has a budget in target month
		if existingCategoryIDs[src.CategoryID] {
			continue
		}

		model, err := s.Repository.InsertCategoryBudget(ctx, insertCategoryBudgetParams{
			UserID:           params.UserID,
			OrganizationID:   params.OrganizationID,
			CategoryID:       src.CategoryID,
			Month:            params.TargetMonth,
			Year:             params.TargetYear,
			ControlledAmount: src.ControlledAmount,
			Granularity:      src.Granularity,
		})
		if err != nil {
			return nil, fmt.Errorf("failed to create budget for category %d: %w", src.CategoryID, err)
		}

		createdBudgets = append(createdBudgets, CategoryBudget{}.FromModel(&model))
	}

	// Return empty array if nothing was copied (all categories already exist)
	// This is not an error condition - just nothing new to copy
	return createdBudgets, nil
}

// CloseMonthInput contains parameters for closing a month
type CloseMonthInput struct {
	UserID         int
	OrganizationID int
	Month          int
	Year           int
}

// CloseMonthResult contains the result of closing a month
type CloseMonthResult struct {
	Snapshots            []MonthlySnapshot `json:"snapshots"`
	CarryoverTransaction *Transaction      `json:"carryover_transaction,omitempty"`
	Surplus              decimal.Decimal   `json:"surplus"`
}

var ptMonthNames = []string{"", "Janeiro", "Fevereiro", "Março", "Abril", "Maio", "Junho",
	"Julho", "Agosto", "Setembro", "Outubro", "Novembro", "Dezembro"}

// CloseMonth consolidates all category budgets for a month and creates a carry-over transaction
// representing the real surplus/deficit (income - spending) into the next month.
func (s *service) CloseMonth(ctx context.Context, params CloseMonthInput) (CloseMonthResult, error) {
	closure := monthClosureParams{
		OrganizationID: params.OrganizationID,
		Month:          params.Month,
		Year:           params.Year,
	}
	if err := s.ensureMonthOpen(ctx, closure); err != nil {
		return CloseMonthResult{}, err
	}

	result, err := s.closeMonth(ctx, params)
	if err != nil {
		return CloseMonthResult{}, err
	}
	if err := s.Repository.MarkMonthClosed(ctx, closure); err != nil {
		return CloseMonthResult{}, errors.Wrap(err, "failed to mark month closed")
	}
	return result, nil
}

func (s *service) closeMonth(ctx context.Context, params CloseMonthInput) (CloseMonthResult, error) {
	// 1. Fetch all category budgets for the month
	budgets, err := s.Repository.FetchCategoryBudgets(ctx, fetchCategoryBudgetsParams{
		UserID:         params.UserID,
		OrganizationID: params.OrganizationID,
		Month:          &params.Month,
		Year:           &params.Year,
	})
	if err != nil {
		return CloseMonthResult{}, errors.Wrap(err, "failed to fetch category budgets")
	}

	// 2. Consolidate all unconsolidated budgets (skip already consolidated ones)
	snapshots := make([]MonthlySnapshot, 0)
	for _, budget := range budgets {
		if budget.IsConsolidated {
			continue
		}
		snapshot, err := s.ConsolidateCategoryBudget(ctx, ConsolidateCategoryBudgetInput{
			CategoryBudgetID: budget.CategoryBudgetID,
			UserID:           params.UserID,
			OrganizationID:   params.OrganizationID,
		})
		if err != nil {
			return CloseMonthResult{}, errors.Wrap(err, "failed to consolidate budget")
		}
		snapshots = append(snapshots, snapshot)
	}

	// 3. Calculate real surplus/deficit: total_income - total_spending
	transactions, err := s.Repository.FetchTransactionsByMonth(ctx, fetchTransactionsByMonthParams{
		OrganizationID: params.OrganizationID,
		Month:          params.Month,
		Year:           params.Year,
	})
	if err != nil {
		return CloseMonthResult{}, errors.Wrap(err, "failed to fetch transactions for month")
	}

	totalIncome := decimal.Zero
	totalSpending := decimal.Zero
	for _, tx := range transactions {
		if tx.IsIgnored {
			continue
		}
		if tx.TransactionType == TransactionTypeCredit {
			totalIncome = totalIncome.Add(tx.Amount)
		} else if tx.TransactionType == TransactionTypeDebit {
			totalSpending = totalSpending.Add(tx.Amount)
		}
	}
	surplus := totalIncome.Sub(totalSpending)

	// No carry-over needed if balance is zero
	if surplus.IsZero() {
		return CloseMonthResult{Snapshots: snapshots, Surplus: surplus}, nil
	}

	// 4. Find first active account (prefer checking)
	isActive := true
	accounts, err := s.Repository.FetchAccounts(ctx, fetchAccountsParams{
		OrganizationID: params.OrganizationID,
		IsActive:       &isActive,
	})
	if err != nil || len(accounts) == 0 {
		// No account found — return snapshots without carry-over
		return CloseMonthResult{Snapshots: snapshots, Surplus: surplus}, nil
	}

	var selectedAccount *AccountModel
	for i := range accounts {
		if accounts[i].AccountType == "checking" {
			selectedAccount = &accounts[i]
			break
		}
	}
	if selectedAccount == nil {
		selectedAccount = &accounts[0]
	}

	// 5. Compute next month date for the carry-over transaction
	nextMonth := params.Month + 1
	nextYear := params.Year
	if nextMonth > 12 {
		nextMonth = 1
		nextYear++
	}
	txDate := fmt.Sprintf("%d-%02d-01", nextYear, nextMonth)

	// 6. Determine type/amount and build description
	txType := TransactionTypeCredit
	txAmount := surplus
	if surplus.LessThan(decimal.Zero) {
		txType = TransactionTypeDebit
		txAmount = surplus.Neg()
	}
	carryoverFitID := fmt.Sprintf("CARRYOVER-%d-%02d", params.Year, params.Month)
	description := fmt.Sprintf("Saldo anterior - %s/%d", ptMonthNames[params.Month], params.Year)

	// 7. Insert carry-over transaction (ON CONFLICT on ofx_fitid ensures idempotency)
	model, err := s.Repository.InsertTransaction(ctx, insertTransactionParams{
		AccountID:           selectedAccount.AccountID,
		Description:         description,
		OriginalDescription: description,
		Amount:              txAmount,
		TransactionDate:     txDate,
		TransactionType:     txType,
		OFXFitID:            &carryoverFitID,
	})
	if err != nil {
		return CloseMonthResult{}, errors.Wrap(err, "failed to create carry-over transaction")
	}

	carryoverTx := Transaction{}.FromModel(&model)
	return CloseMonthResult{
		Snapshots:            snapshots,
		CarryoverTransaction: &carryoverTx,
		Surplus:              surplus,
	}, nil
}

// ============================================================================
// Planned Entries
// ============================================================================

type GetPlannedEntriesInput struct {
	UserID         int
	OrganizationID int
	CategoryID     *int
	IsRecurrent    *bool
	IsActive       *bool
}

func (s *service) GetPlannedEntries(ctx context.Context, params GetPlannedEntriesInput) ([]PlannedEntry, error) {
	models, err := s.Repository.FetchPlannedEntries(ctx, fetchPlannedEntriesParams{
		UserID:         params.UserID,
		OrganizationID: params.OrganizationID,
		CategoryID:     params.CategoryID,
		IsRecurrent:    params.IsRecurrent,
		IsActive:       params.IsActive,
	})
	if err != nil {
		return nil, errors.Wrap(err, "failed to fetch planned entries")
	}
	entries := PlannedEntries{}.FromModel(models)
	for i := range entries {
		entries[i].TagIDs = s.plannedEntryTagIDs(ctx, entries[i].PlannedEntryID)
	}
	return entries, nil
}

// plannedEntryTagIDs returns the tag IDs assigned to a planned entry. On a fetch
// error it logs and returns an empty slice rather than failing the caller, so a
// tag lookup problem never breaks listing planned entries.
func (s *service) plannedEntryTagIDs(ctx context.Context, plannedEntryID int) []int {
	tags, err := s.Repository.FetchTagsByPlannedEntryID(ctx, fetchTagsByPlannedEntryIDParams{
		PlannedEntryID: plannedEntryID,
	})
	if err != nil {
		s.logger.Warn(ctx, "failed to fetch tags for planned entry",
			"planned_entry_id", plannedEntryID,
			"error", err.Error(),
		)
		return []int{}
	}
	ids := make([]int, len(tags))
	for i, t := range tags {
		ids[i] = t.TagID
	}
	return ids
}

type GetPlannedEntryByIDInput struct {
	PlannedEntryID int
	UserID         int
	OrganizationID int
}

func (s *service) GetPlannedEntryByID(ctx context.Context, params GetPlannedEntryByIDInput) (PlannedEntry, error) {
	model, err := s.Repository.FetchPlannedEntryByID(ctx, fetchPlannedEntryByIDParams{
		PlannedEntryID: params.PlannedEntryID,
		UserID:         params.UserID,
		OrganizationID: params.OrganizationID,
	})
	if err != nil {
		return PlannedEntry{}, errors.Wrap(err, "failed to fetch planned entry")
	}

	entry := PlannedEntry{}.FromModel(&model)
	entry.TagIDs = s.plannedEntryTagIDs(ctx, entry.PlannedEntryID)
	return entry, nil
}

type CreatePlannedEntryInput struct {
	UserID           int
	OrganizationID   int
	CategoryID       int
	PatternID        *int
	Description      string
	Amount           decimal.Decimal
	AmountMin        *decimal.Decimal
	AmountMax        *decimal.Decimal
	ExpectedDayStart *int
	ExpectedDayEnd   *int
	ExpectedDay      *int
	EntryType        string
	IsRecurrent      bool
	ParentEntryID    *int
	TargetMonth      *int
	TargetYear       *int
	SavingsGoalID    *int
	TagIDs           []int // Tags to assign - will transfer to matched transactions
}

func (s *service) CreatePlannedEntry(ctx context.Context, params CreatePlannedEntryInput) (PlannedEntry, error) {
	// Default entry type to expense if not provided
	if params.EntryType == "" {
		params.EntryType = PlannedEntryTypeExpense
	}

	model, err := s.Repository.InsertPlannedEntry(ctx, insertPlannedEntryParams{
		UserID:           params.UserID,
		OrganizationID:   params.OrganizationID,
		CategoryID:       params.CategoryID,
		PatternID:        params.PatternID,
		Description:      params.Description,
		Amount:           params.Amount,
		AmountMin:        params.AmountMin,
		AmountMax:        params.AmountMax,
		ExpectedDayStart: params.ExpectedDayStart,
		ExpectedDayEnd:   params.ExpectedDayEnd,
		ExpectedDay:      params.ExpectedDay,
		EntryType:        params.EntryType,
		IsRecurrent:      params.IsRecurrent,
		ParentEntryID:    params.ParentEntryID,
		TargetMonth:      params.TargetMonth,
		TargetYear:       params.TargetYear,
		SavingsGoalID:    params.SavingsGoalID,
	})
	if err != nil {
		return PlannedEntry{}, errors.Wrap(err, "failed to create planned entry")
	}

	// Set tags if provided
	if len(params.TagIDs) > 0 {
		err = s.Repository.SetPlannedEntryTags(ctx, setPlannedEntryTagsParams{
			PlannedEntryID: model.PlannedEntryID,
			TagIDs:         params.TagIDs,
		})
		if err != nil {
			s.logger.Warn(ctx, "failed to set planned entry tags",
				"planned_entry_id", model.PlannedEntryID,
				"error", err)
			// Continue - entry was created successfully, tags are optional
		}
	}

	entry := PlannedEntry{}.FromModel(&model)
	entry.TagIDs = s.plannedEntryTagIDs(ctx, entry.PlannedEntryID)
	return entry, nil
}

type UpdatePlannedEntryInput struct {
	PlannedEntryID   int
	UserID           int
	OrganizationID   int
	PatternID        *int
	Description      *string
	Amount           *decimal.Decimal
	AmountMin        *decimal.Decimal
	AmountMax        *decimal.Decimal
	ExpectedDayStart *int
	ExpectedDayEnd   *int
	ExpectedDay      *int
	EntryType        *string
	IsActive         *bool
	SavingsGoalID    *int // Use -1 to clear
	CategoryID       *int
	TagIDs           *[]int // Tags to assign - nil means no change, empty array clears tags
}

func (s *service) UpdatePlannedEntry(ctx context.Context, params UpdatePlannedEntryInput) (PlannedEntry, error) {
	model, err := s.Repository.ModifyPlannedEntry(ctx, modifyPlannedEntryParams{
		PlannedEntryID:   params.PlannedEntryID,
		UserID:           params.UserID,
		OrganizationID:   params.OrganizationID,
		PatternID:        params.PatternID,
		Description:      params.Description,
		Amount:           params.Amount,
		AmountMin:        params.AmountMin,
		AmountMax:        params.AmountMax,
		ExpectedDayStart: params.ExpectedDayStart,
		ExpectedDayEnd:   params.ExpectedDayEnd,
		ExpectedDay:      params.ExpectedDay,
		EntryType:        params.EntryType,
		IsActive:         params.IsActive,
		SavingsGoalID:    params.SavingsGoalID,
		CategoryID:       params.CategoryID,
	})
	if err != nil {
		return PlannedEntry{}, errors.Wrap(err, "failed to update planned entry")
	}

	// Update tags if provided (nil means no change)
	if params.TagIDs != nil {
		err = s.Repository.SetPlannedEntryTags(ctx, setPlannedEntryTagsParams{
			PlannedEntryID: params.PlannedEntryID,
			TagIDs:         *params.TagIDs,
		})
		if err != nil {
			s.logger.Warn(ctx, "failed to update planned entry tags",
				"planned_entry_id", params.PlannedEntryID,
				"error", err)
			// Continue - entry was updated successfully, tags are optional
		}
	}

	entry := PlannedEntry{}.FromModel(&model)
	entry.TagIDs = s.plannedEntryTagIDs(ctx, entry.PlannedEntryID)
	return entry, nil
}

type DeletePlannedEntryInput struct {
	PlannedEntryID int
	UserID         int
	OrganizationID int
}

var ErrPlannedEntryNotFound = fmt.Errorf("planned entry not found")

func (s *service) DeletePlannedEntry(ctx context.Context, params DeletePlannedEntryInput) error {
	err := s.Repository.RemovePlannedEntry(ctx, removePlannedEntryParams{
		PlannedEntryID: params.PlannedEntryID,
		UserID:         params.UserID,
		OrganizationID: params.OrganizationID,
	})
	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return ErrPlannedEntryNotFound
		}
		return errors.Wrap(err, "failed to delete planned entry")
	}

	return nil
}

type GenerateMonthlyInstancesInput struct {
	ParentEntryID  int
	UserID         int
	OrganizationID int
	Month          int
	Year           int
}

// GenerateMonthlyInstances generates monthly instances for a recurrent entry
func (s *service) GenerateMonthlyInstances(ctx context.Context, params GenerateMonthlyInstancesInput) ([]PlannedEntry, error) {
	// Fetch the parent entry
	parent, err := s.Repository.FetchPlannedEntryByID(ctx, fetchPlannedEntryByIDParams{
		PlannedEntryID: params.ParentEntryID,
		UserID:         params.UserID,
		OrganizationID: params.OrganizationID,
	})
	if err != nil {
		return nil, errors.Wrap(err, "failed to fetch parent entry")
	}

	if !parent.IsRecurrent {
		return nil, errors.New("entry is not recurrent")
	}

	// Check if instance already exists for this month
	existingInstances, err := s.Repository.FetchPlannedEntriesByParent(ctx, fetchPlannedEntriesByParentParams{
		ParentEntryID:  params.ParentEntryID,
		UserID:         params.UserID,
		OrganizationID: params.OrganizationID,
	})
	if err != nil {
		return nil, errors.Wrap(err, "failed to check existing instances")
	}

	// Check if an instance already exists for this specific month/year
	for _, instance := range existingInstances {
		if instance.IsActive {
			// Check if instance was created in the same month/year
			instanceMonth := int(instance.CreatedAt.Month())
			instanceYear := instance.CreatedAt.Year()
			if instanceMonth == params.Month && instanceYear == params.Year {
				return nil, errors.New("instance already exists for this month")
			}
		}
	}

	// Create new instance
	instance, err := s.Repository.InsertPlannedEntry(ctx, insertPlannedEntryParams{
		UserID:         params.UserID,
		OrganizationID: params.OrganizationID,
		CategoryID:     parent.CategoryID,
		Description:    parent.Description,
		Amount:         parent.Amount,
		IsRecurrent:    false,
		ParentEntryID:  &params.ParentEntryID,
		ExpectedDay:    parent.ExpectedDay,
		EntryType:      parent.EntryType,
	})
	if err != nil {
		return nil, errors.Wrap(err, "failed to create monthly instance")
	}

	return []PlannedEntry{PlannedEntry{}.FromModel(&instance)}, nil
}

// ============================================================================
// Monthly Snapshots
// ============================================================================

type GetMonthlySnapshotsInput struct {
	UserID         int
	OrganizationID int
	CategoryID     *int
	Month          *int
	Year           *int
}

func (s *service) GetMonthlySnapshots(ctx context.Context, params GetMonthlySnapshotsInput) ([]MonthlySnapshot, error) {
	models, err := s.Repository.FetchMonthlySnapshots(ctx, fetchMonthlySnapshotsParams{
		UserID:         params.UserID,
		OrganizationID: params.OrganizationID,
		CategoryID:     params.CategoryID,
		Month:          params.Month,
		Year:           params.Year,
	})
	if err != nil {
		return nil, errors.Wrap(err, "failed to fetch monthly snapshots")
	}

	return MonthlySnapshots{}.FromModel(models), nil
}

type GetMonthlySnapshotByIDInput struct {
	SnapshotID     int
	UserID         int
	OrganizationID int
}

func (s *service) GetMonthlySnapshotByID(ctx context.Context, params GetMonthlySnapshotByIDInput) (MonthlySnapshot, error) {
	model, err := s.Repository.FetchMonthlySnapshotByID(ctx, fetchMonthlySnapshotByIDParams{
		SnapshotID:     params.SnapshotID,
		UserID:         params.UserID,
		OrganizationID: params.OrganizationID,
	})
	if err != nil {
		return MonthlySnapshot{}, errors.Wrap(err, "failed to fetch monthly snapshot")
	}

	return MonthlySnapshot{}.FromModel(&model), nil
}

// ============================================================================
// Planned Entry Statuses (Entrada Planejada)
// ============================================================================

type GetPlannedEntriesForMonthInput struct {
	UserID         int
	OrganizationID int
	Month          int
	Year           int
}

// GetPlannedEntriesForMonth returns all planned entries with their monthly status
func (s *service) GetPlannedEntriesForMonth(ctx context.Context, params GetPlannedEntriesForMonthInput) ([]PlannedEntryWithStatus, error) {
	// 1. Fetch active recurrent planned entries (entradas planejadas)
	// These are entries that should appear every month for tracking
	isActive := true
	isRecurrent := true
	entries, err := s.Repository.FetchPlannedEntries(ctx, fetchPlannedEntriesParams{
		UserID:         params.UserID,
		OrganizationID: params.OrganizationID,
		IsRecurrent:    &isRecurrent,
		IsActive:       &isActive,
	})
	if err != nil {
		return nil, errors.Wrap(err, "failed to fetch planned entries")
	}
	entries = slices.DeleteFunc(entries, func(entry PlannedEntryModel) bool {
		return !plannedEntryAppliesToMonth(entry, params.Month, params.Year)
	})

	// Auto-generate planned entries for savings goals
	fmt.Printf("[GOAL-ENTRIES] GetPlannedEntriesForMonth called for %d/%d\n", params.Month, params.Year)
	if err := s.generateSavingsGoalEntries(ctx, params.UserID, params.OrganizationID, params.Month, params.Year); err != nil {
		fmt.Printf("[GOAL-ENTRIES] ERROR in generateSavingsGoalEntries: %v\n", err)
	}

	// Fetch non-recurrent savings goal entries for this specific month
	isNotRecurrent := false
	allNonRecurrent, err := s.Repository.FetchPlannedEntries(ctx, fetchPlannedEntriesParams{
		UserID:         params.UserID,
		OrganizationID: params.OrganizationID,
		IsRecurrent:    &isNotRecurrent,
		IsActive:       &isActive,
	})
	if err != nil {
		return nil, errors.Wrap(err, "failed to fetch non-recurrent planned entries")
	}
	for _, entry := range allNonRecurrent {
		if entry.TargetMonth != nil && entry.TargetYear != nil &&
			*entry.TargetMonth == params.Month && *entry.TargetYear == params.Year {
			entries = append(entries, entry)
		}
	}

	// 2. Fetch statuses for the given month
	statuses, err := s.Repository.FetchPlannedEntryStatusesByMonth(ctx, fetchPlannedEntryStatusesByMonthParams{
		UserID:         params.UserID,
		OrganizationID: params.OrganizationID,
		Month:          params.Month,
		Year:           params.Year,
	})
	if err != nil {
		return nil, errors.Wrap(err, "failed to fetch planned entry statuses")
	}

	// 3. Create a map of status by planned entry ID
	statusMap := make(map[int]PlannedEntryStatusModel)
	for _, status := range statuses {
		statusMap[status.PlannedEntryID] = status
	}

	// 4. Fetch linked patterns
	patterns, err := s.Repository.FetchAdvancedPatterns(ctx, fetchAdvancedPatternsParams{
		UserID:         params.UserID,
		OrganizationID: params.OrganizationID,
		IsActive:       &isActive,
	})
	if err != nil {
		return nil, errors.Wrap(err, "failed to fetch patterns")
	}

	patternMap := make(map[int]AdvancedPatternModel)
	for _, pattern := range patterns {
		patternMap[pattern.PatternID] = pattern
	}

	// 5. Build result with computed status
	currentDay := s.system.Time.Now().Day()
	currentMonth := int(s.system.Time.Now().Month())
	currentYear := s.system.Time.Now().Year()

	result := make([]PlannedEntryWithStatus, 0, len(entries))
	for _, entry := range entries {
		entryDTO := PlannedEntry{}.FromModel(&entry)
		entryDTO.TagIDs = s.plannedEntryTagIDs(ctx, entry.PlannedEntryID)
		statusDTO := PlannedEntryWithStatus{
			PlannedEntry: entryDTO,
		}

		// Check if we have a status for this month
		if status, exists := statusMap[entry.PlannedEntryID]; exists {
			statusDTO.Status = status.Status
			statusDTO.StatusColor = GetStatusColor(status.Status)
			statusDTO.MatchedAmount = status.MatchedAmount
			statusDTO.MatchedTransactionID = status.MatchedTransactionID
			if status.MatchedAt != nil {
				matchedAt := status.MatchedAt.Format(time.RFC3339)
				statusDTO.MatchedAt = &matchedAt
			}
		} else {
			// Compute status based on current day and expected day range
			statusDTO.Status = s.computePlannedEntryStatus(entry, currentDay, currentMonth, currentYear, params.Month, params.Year)
			statusDTO.StatusColor = GetStatusColor(statusDTO.Status)
		}

		// Add linked pattern if available
		if entry.PatternID != nil {
			if pattern, exists := patternMap[*entry.PatternID]; exists {
				patternDTO := Pattern{}.FromModel(&pattern)
				statusDTO.LinkedPattern = &patternDTO
			}
		}

		result = append(result, statusDTO)
	}

	return result, nil
}

// computePlannedEntryStatus calculates the status based on current date and expected period
// Returns "scheduled" if still on time, "pending" if overdue
func (s *service) computePlannedEntryStatus(entry PlannedEntryModel, currentDay, currentMonth, currentYear, targetMonth, targetYear int) string {
	// If target month is in the past - overdue
	if targetYear < currentYear || (targetYear == currentYear && targetMonth < currentMonth) {
		return PlannedEntryStatusPending
	}

	// If target month is in the future - on time
	if targetYear > currentYear || (targetYear == currentYear && targetMonth > currentMonth) {
		return PlannedEntryStatusScheduled
	}

	// Same month - check the end of the expected period. Older entries only have
	// ExpectedDay, so use it as the deadline when ExpectedDayEnd is absent.
	expectedDayEnd := entry.ExpectedDayEnd
	if expectedDayEnd == nil {
		expectedDayEnd = entry.ExpectedDay
	}
	if expectedDayEnd == nil {
		return PlannedEntryStatusScheduled
	}

	// If current day is after the expected end day - overdue
	if currentDay > *expectedDayEnd {
		return PlannedEntryStatusPending
	}

	// Still within the expected period - on time
	return PlannedEntryStatusScheduled
}

func plannedEntryAppliesToMonth(entry PlannedEntryModel, month, year int) bool {
	if entry.CreatedAt.IsZero() {
		return true
	}

	createdYear := entry.CreatedAt.Year()
	createdMonth := int(entry.CreatedAt.Month())
	return year > createdYear || (year == createdYear && month >= createdMonth)
}

type MatchPlannedEntryInput struct {
	PlannedEntryID int
	TransactionID  int
	Month          int
	Year           int
	UserID         int
	OrganizationID int
}

// MatchPlannedEntryToTransaction links a transaction to a planned entry
func (s *service) MatchPlannedEntryToTransaction(ctx context.Context, params MatchPlannedEntryInput) (PlannedEntryStatus, error) {
	if err := s.ensureMonthOpen(ctx, monthClosureParams{OrganizationID: params.OrganizationID, Month: params.Month, Year: params.Year}); err != nil {
		return PlannedEntryStatus{}, err
	}

	// 1. Verify the planned entry exists and belongs to the user
	entry, err := s.Repository.FetchPlannedEntryByID(ctx, fetchPlannedEntryByIDParams{
		PlannedEntryID: params.PlannedEntryID,
		UserID:         params.UserID,
		OrganizationID: params.OrganizationID,
	})
	if err != nil {
		return PlannedEntryStatus{}, errors.Wrap(err, "failed to fetch planned entry")
	}

	// 2. Verify the transaction exists and belongs to the organization
	tx, err := s.Repository.FetchTransactionByID(ctx, fetchTransactionByIDParams{
		TransactionID:  params.TransactionID,
		OrganizationID: params.OrganizationID,
	})
	if err != nil {
		return PlannedEntryStatus{}, errors.Wrap(err, "failed to fetch transaction")
	}

	// 3. First create/update the status as "matched"
	matchedAt := s.system.Time.Now().Format(time.RFC3339)
	statusModel, err := s.Repository.UpsertPlannedEntryStatus(ctx, upsertPlannedEntryStatusParams{
		PlannedEntryID: params.PlannedEntryID,
		Month:          params.Month,
		Year:           params.Year,
		Status:         PlannedEntryStatusMatched,
	})
	if err != nil {
		return PlannedEntryStatus{}, errors.Wrap(err, "failed to create status")
	}

	// 4. Update the status with transaction details
	statusModel, err = s.Repository.ModifyPlannedEntryStatus(ctx, modifyPlannedEntryStatusParams{
		StatusID:             statusModel.StatusID,
		MatchedTransactionID: &params.TransactionID,
		MatchedAmount:        &tx.Amount,
		MatchedAt:            &matchedAt,
	})
	if err != nil {
		return PlannedEntryStatus{}, errors.Wrap(err, "failed to update status with match details")
	}

	// 5. Update the planned entry amount based on the matched transaction amount
	// - If exact amount (no range): replace amount with transaction amount
	// - If range: expand range if transaction amount is outside (min if below, max if above)
	s.updatePlannedEntryAmountFromTransaction(ctx, entry, tx, params.UserID, params.OrganizationID)

	// 6. Update the transaction with data from the planned entry
	// Always copy the description; copy category and savings_goal if they exist
	modifyParams := modifyTransactionParams{
		TransactionID:  params.TransactionID,
		OrganizationID: params.OrganizationID,
		Description:    &entry.Description,
	}
	if entry.CategoryID > 0 {
		modifyParams.CategoryID = &entry.CategoryID
	}
	// Inherit savings_goal_id from planned entry (consistent with auto-match behavior)
	if entry.SavingsGoalID != nil && tx.SavingsGoalID == nil {
		modifyParams.SavingsGoalID = entry.SavingsGoalID
	}
	_, err = s.Repository.ModifyTransaction(ctx, modifyParams)
	if err != nil {
		s.logger.Warn(ctx, "failed to update transaction from planned entry",
			"transaction_id", params.TransactionID,
			"category_id", entry.CategoryID,
			"description", entry.Description,
			"error", err.Error(),
		)
	}

	// 6. Transfer tags from planned entry to transaction (merge with existing)
	s.transferPlannedEntryTagsToTransaction(ctx, params.PlannedEntryID, params.TransactionID)

	return PlannedEntryStatus{}.FromModel(&statusModel), nil
}

// transferPlannedEntryTagsToTransaction copies the planned entry's tags onto the
// transaction, merging with any tags the transaction already carries. This is how
// a tag reaches transaction_tags (and therefore the per-tag spending view), so it
// must run on every match path, manual and automatic alike. Failures are logged
// and swallowed: a match should never fail because tag bookkeeping did.
func (s *service) transferPlannedEntryTagsToTransaction(ctx context.Context, plannedEntryID, transactionID int) {
	entryTags, err := s.Repository.FetchTagsByPlannedEntryID(ctx, fetchTagsByPlannedEntryIDParams{
		PlannedEntryID: plannedEntryID,
	})
	if err != nil {
		s.logger.Warn(ctx, "failed to fetch planned entry tags for transfer",
			"planned_entry_id", plannedEntryID,
			"error", err.Error(),
		)
		return
	}
	if len(entryTags) == 0 {
		return
	}

	existingTags, err := s.Repository.FetchTagsByTransactionID(ctx, fetchTagsByTransactionIDParams{
		TransactionID: transactionID,
	})
	if err != nil {
		s.logger.Warn(ctx, "failed to fetch existing transaction tags",
			"transaction_id", transactionID,
			"error", err.Error(),
		)
		return
	}

	// Merge entry tags with existing transaction tags, no duplicates.
	tagIDSet := make(map[int]bool)
	for _, tag := range existingTags {
		tagIDSet[tag.TagID] = true
	}
	for _, tag := range entryTags {
		tagIDSet[tag.TagID] = true
	}
	mergedTagIDs := make([]int, 0, len(tagIDSet))
	for tagID := range tagIDSet {
		mergedTagIDs = append(mergedTagIDs, tagID)
	}

	if err := s.Repository.SetTransactionTags(ctx, setTransactionTagsParams{
		TransactionID: transactionID,
		TagIDs:        mergedTagIDs,
	}); err != nil {
		s.logger.Warn(ctx, "failed to transfer tags to transaction",
			"transaction_id", transactionID,
			"tag_count", len(mergedTagIDs),
			"error", err.Error(),
		)
		return
	}

	s.logger.Info(ctx, "transferred tags from planned entry to transaction",
		"planned_entry_id", plannedEntryID,
		"transaction_id", transactionID,
		"tags_transferred", len(entryTags),
		"total_tags", len(mergedTagIDs),
	)
}

func (s *service) updatePlannedEntryAmountFromTransaction(
	ctx context.Context,
	entry PlannedEntryModel,
	tx TransactionModel,
	userID int,
	organizationID int,
) {
	var updateParams modifyPlannedEntryParams
	updateParams.PlannedEntryID = entry.PlannedEntryID
	updateParams.UserID = userID
	updateParams.OrganizationID = organizationID

	hasRange := entry.AmountMin != nil && entry.AmountMax != nil

	if hasRange {
		if tx.Amount.LessThan(*entry.AmountMin) {
			updateParams.AmountMin = &tx.Amount
		} else if tx.Amount.GreaterThan(*entry.AmountMax) {
			updateParams.AmountMax = &tx.Amount
		}
	} else {
		if !tx.Amount.Equal(entry.Amount) {
			updateParams.Amount = &tx.Amount
		}
	}

	if updateParams.Amount != nil || updateParams.AmountMin != nil || updateParams.AmountMax != nil {
		_, err := s.Repository.ModifyPlannedEntry(ctx, updateParams)
		if err != nil {
			s.logger.Warn(ctx, "failed to update planned entry amount from matched transaction",
				"planned_entry_id", entry.PlannedEntryID,
				"transaction_amount", tx.Amount,
				"error", err.Error(),
			)
		}
	}
}

type UnmatchPlannedEntryInput struct {
	PlannedEntryID int
	Month          int
	Year           int
	UserID         int
	OrganizationID int
}

// UnmatchPlannedEntry removes the link between a transaction and a planned entry
func (s *service) UnmatchPlannedEntry(ctx context.Context, params UnmatchPlannedEntryInput) error {
	if err := s.ensureMonthOpen(ctx, monthClosureParams{OrganizationID: params.OrganizationID, Month: params.Month, Year: params.Year}); err != nil {
		return err
	}

	status, err := s.Repository.FetchPlannedEntryStatus(ctx, fetchPlannedEntryStatusParams{
		PlannedEntryID: params.PlannedEntryID,
		Month:          params.Month,
		Year:           params.Year,
	})
	if err != nil {
		return errors.Wrap(err, "failed to fetch status")
	}

	if status.MatchedTransactionID != nil {
		tx, err := s.Repository.FetchTransactionByID(ctx, fetchTransactionByIDParams{
			TransactionID:  *status.MatchedTransactionID,
			OrganizationID: params.OrganizationID,
		})
		if err == nil && tx.OriginalDescription != nil {
			_, err = s.Repository.ModifyTransaction(ctx, modifyTransactionParams{
				TransactionID:  tx.TransactionID,
				OrganizationID: params.OrganizationID,
				Description:    tx.OriginalDescription,
			})
			if err != nil {
				s.logger.Warn(ctx, "failed to restore transaction description on unmatch",
					"transaction_id", tx.TransactionID,
					"error", err.Error(),
				)
			}
		}
	}

	_, err = s.Repository.ClearPlannedEntryMatch(ctx, clearPlannedEntryMatchParams{
		StatusID: status.StatusID,
	})
	if err != nil {
		return errors.Wrap(err, "failed to clear match")
	}

	return nil
}

type DismissPlannedEntryInput struct {
	PlannedEntryID int
	Month          int
	Year           int
	Reason         string
	UserID         int
	OrganizationID int
}

// DismissPlannedEntry dismisses a planned entry for a specific month
func (s *service) DismissPlannedEntry(ctx context.Context, params DismissPlannedEntryInput) (PlannedEntryStatus, error) {
	if err := s.ensureMonthOpen(ctx, monthClosureParams{OrganizationID: params.OrganizationID, Month: params.Month, Year: params.Year}); err != nil {
		return PlannedEntryStatus{}, err
	}

	// 1. Verify the planned entry exists and belongs to the user
	_, err := s.Repository.FetchPlannedEntryByID(ctx, fetchPlannedEntryByIDParams{
		PlannedEntryID: params.PlannedEntryID,
		UserID:         params.UserID,
		OrganizationID: params.OrganizationID,
	})
	if err != nil {
		return PlannedEntryStatus{}, errors.Wrap(err, "failed to fetch planned entry")
	}

	// 2. Create/update the status as "dismissed"
	statusModel, err := s.Repository.UpsertPlannedEntryStatus(ctx, upsertPlannedEntryStatusParams{
		PlannedEntryID: params.PlannedEntryID,
		Month:          params.Month,
		Year:           params.Year,
		Status:         PlannedEntryStatusDismissed,
	})
	if err != nil {
		return PlannedEntryStatus{}, errors.Wrap(err, "failed to create status")
	}

	// 3. Update with dismissal details
	dismissedAt := s.system.Time.Now().Format(time.RFC3339)
	statusModel, err = s.Repository.ModifyPlannedEntryStatus(ctx, modifyPlannedEntryStatusParams{
		StatusID:        statusModel.StatusID,
		DismissedAt:     &dismissedAt,
		DismissalReason: &params.Reason,
	})
	if err != nil {
		return PlannedEntryStatus{}, errors.Wrap(err, "failed to update status with dismissal details")
	}

	return PlannedEntryStatus{}.FromModel(&statusModel), nil
}

type UndismissPlannedEntryInput struct {
	PlannedEntryID int
	Month          int
	Year           int
	UserID         int
	OrganizationID int
}

// UndismissPlannedEntry reverts a dismissed planned entry back to pending
func (s *service) UndismissPlannedEntry(ctx context.Context, params UndismissPlannedEntryInput) (PlannedEntryStatus, error) {
	if err := s.ensureMonthOpen(ctx, monthClosureParams{OrganizationID: params.OrganizationID, Month: params.Month, Year: params.Year}); err != nil {
		return PlannedEntryStatus{}, err
	}

	// 1. Fetch the status
	status, err := s.Repository.FetchPlannedEntryStatus(ctx, fetchPlannedEntryStatusParams{
		PlannedEntryID: params.PlannedEntryID,
		Month:          params.Month,
		Year:           params.Year,
	})
	if err != nil {
		return PlannedEntryStatus{}, errors.Wrap(err, "failed to fetch status")
	}

	// 2. Clear dismissal fields and set status to pending
	status, err = s.Repository.ClearPlannedEntryDismissal(ctx, clearPlannedEntryDismissalParams{
		StatusID: status.StatusID,
	})
	if err != nil {
		return PlannedEntryStatus{}, errors.Wrap(err, "failed to clear dismissal")
	}

	return PlannedEntryStatus{}.FromModel(&status), nil
}

type GetPlannedEntryForTransactionInput struct {
	TransactionID  int
	UserID         int
	OrganizationID int
}

// GetPlannedEntryForTransaction retrieves the planned entry linked to a transaction, if any.
// Returns nil if the transaction is not linked to any planned entry.
func (s *service) GetPlannedEntryForTransaction(ctx context.Context, params GetPlannedEntryForTransactionInput) (*PlannedEntryWithStatus, error) {
	// 1. Find the status that has this transaction as matched
	status, err := s.Repository.FetchPlannedEntryStatusByTransactionID(ctx, fetchPlannedEntryStatusByTransactionIDParams{
		TransactionID:  params.TransactionID,
		UserID:         params.UserID,
		OrganizationID: params.OrganizationID,
	})
	if err != nil {
		// If not found, return nil (not an error, just no linked entry)
		if errors.Is(err, sql.ErrNoRows) {
			return nil, nil
		}
		return nil, errors.Wrap(err, "failed to fetch planned entry status")
	}

	// 2. Fetch the planned entry itself
	entry, err := s.Repository.FetchPlannedEntryByID(ctx, fetchPlannedEntryByIDParams{
		PlannedEntryID: status.PlannedEntryID,
		UserID:         params.UserID,
		OrganizationID: params.OrganizationID,
	})
	if err != nil {
		return nil, errors.Wrap(err, "failed to fetch planned entry")
	}

	// 3. Convert matched_at timestamp if present
	var matchedAt *string
	if status.MatchedAt != nil {
		formatted := status.MatchedAt.Format(time.RFC3339)
		matchedAt = &formatted
	}

	// 4. Build the result
	result := &PlannedEntryWithStatus{
		PlannedEntry:         PlannedEntry{}.FromModel(&entry),
		Status:               status.Status,
		StatusColor:          GetStatusColor(status.Status),
		MatchedAmount:        status.MatchedAmount,
		MatchedTransactionID: status.MatchedTransactionID,
		MatchedAt:            matchedAt,
	}

	return result, nil
}

// =============================================================================
// Amazon Sync
// =============================================================================

// SyncAmazonOrders matches Amazon orders with transactions and updates descriptions
func (s *service) SyncAmazonOrders(ctx context.Context, params SyncAmazonOrdersInput) (*SyncAmazonOrdersResult, error) {
	s.logger.Info(ctx, "Starting Amazon orders sync",
		"user_id", params.UserID,
		"organization_id", params.OrganizationID,
		"order_count", len(params.Orders),
		"month", params.Month,
		"year", params.Year,
	)

	// Fetch all transactions for the organization in the given month/year
	transactions, err := s.Repository.FetchTransactionsByMonth(ctx, fetchTransactionsByMonthParams{
		OrganizationID: params.OrganizationID,
		Month:          params.Month,
		Year:           params.Year,
	})
	if err != nil {
		return nil, errors.Wrap(err, "failed to fetch transactions")
	}

	s.logger.Info(ctx, "Found transactions for matching",
		"transaction_count", len(transactions),
	)

	result := &SyncAmazonOrdersResult{
		TotalOrders:     len(params.Orders),
		MatchedOrders:   make([]AmazonMatchedOrder, 0),
		UnmatchedOrders: make([]AmazonUnmatchedOrder, 0),
	}

	// Track matched transaction IDs to avoid duplicates
	matchedTxIDs := make(map[int]bool)

	// For each Amazon order, find a matching transaction
	for _, order := range params.Orders {
		if order.ParsedTotal.IsZero() {
			result.UnmatchedOrders = append(result.UnmatchedOrders, AmazonUnmatchedOrder{
				OrderID:     order.OrderID,
				Amount:      order.ParsedTotal,
				Date:        order.DateString,
				Description: order.ItemDescription,
				Reason:      "Valor do pedido não disponível",
			})
			continue
		}

		// Parse order date if available
		var orderDate *time.Time
		if order.ParsedDate != nil && *order.ParsedDate != "" {
			if parsed, err := time.Parse("2006-01-02", *order.ParsedDate); err == nil {
				orderDate = &parsed
			}
		}

		// Find matching transaction by amount (with tolerance) and date (±2 days)
		var bestMatch *TransactionModel
		var bestMatchScore float64 = 0

		for i := range transactions {
			tx := &transactions[i]

			// Skip already matched transactions
			if matchedTxIDs[tx.TransactionID] {
				continue
			}

			// Calculate amount match score
			// Amazon orders are typically negative (purchases), so compare absolute values
			orderAmt := order.ParsedTotal.Abs()
			txAmt := tx.Amount.Abs()

			// Calculate percentage difference
			if orderAmt.IsZero() || txAmt.IsZero() {
				continue
			}

			diff := orderAmt.Sub(txAmt).Abs()
			percentDiff := diff.Div(orderAmt).InexactFloat64()

			// Allow tolerance for rounding differences
			if percentDiff > AmazonAmountTolerancePercent {
				continue
			}

			// Check date proximity (±5 days tolerance for credit card processing delays)
			var dateScore float64 = 0.3 // Default score if no date available
			if orderDate != nil {
				daysDiff := int(tx.TransactionDate.Sub(*orderDate).Hours() / 24)
				if daysDiff < 0 {
					daysDiff = -daysDiff
				}

				// Skip if date difference exceeds tolerance
				if daysDiff > AmazonDateToleranceDays {
					continue
				}

				// Score based on date proximity (0 days = 0.5, decreasing by 0.08 per day)
				dateScore = 0.5 - (float64(daysDiff) * 0.08)
			}

			// Score based on how close the amounts are (1.0 = exact match)
			score := 1.0 - percentDiff + dateScore

			// Prefer transactions with Amazon-related patterns in description
			desc := tx.Description
			if tx.OriginalDescription != nil {
				desc = *tx.OriginalDescription
			}
			isAmazonTx := containsIgnoreCase(desc, "amazon") ||
				containsIgnoreCase(desc, "amzn") ||
				containsIgnoreCase(desc, "mktplc") ||
				containsIgnoreCase(desc, "marketplace")
			if isAmazonTx {
				score += 0.5
			}

			if score > bestMatchScore {
				bestMatchScore = score
				bestMatch = tx
			}
		}

		if bestMatch != nil {
			// Build new description with Amazon order info
			newDesc := order.ItemDescription
			if order.OrderID != "" {
				newDesc = fmt.Sprintf("Amazon: %s (Pedido: %s)", order.ItemDescription, order.OrderID)
			} else if order.ItemDescription != "" {
				newDesc = fmt.Sprintf("Amazon: %s", order.ItemDescription)
			}

			// Update transaction description
			_, err := s.UpdateTransaction(ctx, UpdateTransactionInput{
				TransactionID:  bestMatch.TransactionID,
				OrganizationID: params.OrganizationID,
				Description:    &newDesc,
			})
			if err != nil {
				s.logger.Warn(ctx, "Failed to update transaction",
					"transaction_id", bestMatch.TransactionID,
					"error", err.Error(),
				)
				result.UnmatchedOrders = append(result.UnmatchedOrders, AmazonUnmatchedOrder{
					OrderID:     order.OrderID,
					Amount:      order.ParsedTotal,
					Date:        order.DateString,
					Description: order.ItemDescription,
					Reason:      "Erro ao atualizar transação",
				})
				continue
			}

			// Track matched transaction
			matchedTxIDs[bestMatch.TransactionID] = true

			result.MatchedOrders = append(result.MatchedOrders, AmazonMatchedOrder{
				OrderID:           order.OrderID,
				TransactionID:     bestMatch.TransactionID,
				OriginalDesc:      bestMatch.Description,
				NewDescription:    newDesc,
				OrderAmount:       order.ParsedTotal,
				TransactionAmount: bestMatch.Amount,
			})
		} else {
			// Log why no match was found - find potential candidates
			reason := "Nenhuma transação correspondente encontrada"
			orderAmt := order.ParsedTotal.Abs()

			// Look for close matches to explain why they didn't match
			for _, tx := range transactions {
				if matchedTxIDs[tx.TransactionID] {
					continue
				}
				txAmt := tx.Amount.Abs()
				diff := orderAmt.Sub(txAmt).Abs()
				percentDiff := diff.Div(orderAmt).InexactFloat64() * 100

				desc := tx.Description
				if tx.OriginalDescription != nil {
					desc = *tx.OriginalDescription
				}

				isAmazonTx := containsIgnoreCase(desc, "amazon") ||
					containsIgnoreCase(desc, "amzn") ||
					containsIgnoreCase(desc, "mktplc") ||
					containsIgnoreCase(desc, "marketplace")

				if isAmazonTx {
					// This is an Amazon transaction that didn't match - explain why
					if orderDate != nil {
						daysDiff := int(tx.TransactionDate.Sub(*orderDate).Hours() / 24)
						if daysDiff < 0 {
							daysDiff = -daysDiff
						}
						tolerancePercent := AmazonAmountTolerancePercent * 100
						if percentDiff <= tolerancePercent && daysDiff > AmazonDateToleranceDays {
							reason = fmt.Sprintf("Valor OK (%.1f%% diff) mas data muito distante (%d dias): TX %s em %s",
								percentDiff, daysDiff, desc, tx.TransactionDate.Format("02/01"))
							break
						}
						if percentDiff > tolerancePercent && daysDiff <= AmazonDateToleranceDays {
							reason = fmt.Sprintf("Data OK (%d dias) mas valor diferente (%.1f%%): TX R$%.2f vs Pedido R$%.2f",
								daysDiff, percentDiff, txAmt.InexactFloat64(), orderAmt.InexactFloat64())
							break
						}
						if percentDiff > tolerancePercent && daysDiff > AmazonDateToleranceDays {
							reason = fmt.Sprintf("Candidato Amazon: %s - valor %.1f%% diff, %d dias diff",
								desc, percentDiff, daysDiff)
						}
					} else {
						tolerancePercent := AmazonAmountTolerancePercent * 100
						if percentDiff <= tolerancePercent {
							reason = fmt.Sprintf("Valor OK mas sem data para comparar: TX %s", desc)
							break
						}
					}
				}
			}

			result.UnmatchedOrders = append(result.UnmatchedOrders, AmazonUnmatchedOrder{
				OrderID:     order.OrderID,
				Amount:      order.ParsedTotal,
				Date:        order.DateString,
				Description: order.ItemDescription,
				Reason:      reason,
			})
		}
	}

	result.MatchedCount = len(result.MatchedOrders)

	if result.MatchedCount > 0 {
		result.Message = fmt.Sprintf("Sincronizado! %d de %d pedidos correspondidos", result.MatchedCount, result.TotalOrders)
	} else {
		result.Message = "Nenhum pedido correspondido"
	}

	s.logger.Info(ctx, "Amazon sync completed",
		"matched", result.MatchedCount,
		"unmatched", len(result.UnmatchedOrders),
		"total", result.TotalOrders,
	)

	return result, nil
}

// containsIgnoreCase checks if s contains substr (case-insensitive)
func containsIgnoreCase(s, substr string) bool {
	return strings.Contains(strings.ToLower(s), strings.ToLower(substr))
}

// ============================================================================
// Tags
// ============================================================================

type GetTagsInput struct {
	UserID         int
	OrganizationID int
}

func (s *service) GetTags(ctx context.Context, input GetTagsInput) ([]Tag, error) {
	models, err := s.Repository.FetchTags(ctx, fetchTagsParams{
		UserID:         input.UserID,
		OrganizationID: input.OrganizationID,
	})
	if err != nil {
		return nil, err
	}

	return Tags{}.FromModel(models), nil
}

type GetTagSpendingInput struct {
	OrganizationID int
	Month          int
	Year           int
}

// GetTagSpending returns, per tag, the amount spent this month, the planned
// budget, and the planned entries that make up that budget (dismissed planned
// entries excluded). A tag is listed when it has spending or a planned budget.
// Sorted by spent then planned, both descending.
func (s *service) GetTagSpending(ctx context.Context, input GetTagSpendingInput) ([]TagSpending, error) {
	spentModels, err := s.Repository.FetchTagSpendingByMonth(ctx, fetchTagSpendingByMonthParams{
		OrganizationID: input.OrganizationID,
		Month:          input.Month,
		Year:           input.Year,
	})
	if err != nil {
		return nil, errors.Wrap(err, "failed to fetch tag spending")
	}

	plannedModels, err := s.Repository.FetchTagPlannedByMonth(ctx, fetchTagPlannedByMonthParams{
		OrganizationID: input.OrganizationID,
		Month:          input.Month,
		Year:           input.Year,
	})
	if err != nil {
		return nil, errors.Wrap(err, "failed to fetch tag planned amounts")
	}

	plannedEntryModels, err := s.Repository.FetchTagPlannedEntriesByMonth(ctx, fetchTagPlannedEntriesByMonthParams{
		OrganizationID: input.OrganizationID,
		Month:          input.Month,
		Year:           input.Year,
	})
	if err != nil {
		return nil, errors.Wrap(err, "failed to fetch tag planned entries")
	}

	type tagAggregate struct {
		tag            TagModel
		spent          decimal.Decimal
		planned        decimal.Decimal
		txCount        int
		plannedEntries []TagPlannedEntry
	}

	byTag := make(map[int]*tagAggregate)
	get := func(id int, name, icon, color string) *tagAggregate {
		agg, ok := byTag[id]
		if !ok {
			agg = &tagAggregate{
				tag:     TagModel{TagID: id, Name: name, Icon: icon, Color: color},
				spent:   decimal.Zero,
				planned: decimal.Zero,
			}
			byTag[id] = agg
		}
		return agg
	}

	for _, m := range spentModels {
		agg := get(m.TagID, m.Name, m.Icon, m.Color)
		agg.spent = m.Total
		agg.txCount = m.TransactionCount
	}
	for _, p := range plannedModels {
		agg := get(p.TagID, p.Name, p.Icon, p.Color)
		agg.planned = p.Total
	}
	for _, entry := range plannedEntryModels {
		agg, ok := byTag[entry.TagID]
		if !ok {
			continue
		}
		agg.plannedEntries = append(agg.plannedEntries, TagPlannedEntry{
			PlannedEntryID: entry.PlannedEntryID,
			Description:    entry.Description,
			Amount:         entry.Amount.StringFixed(2),
			Status:         entry.Status,
			Paid:           entry.Paid,
		})
	}

	aggregates := make([]*tagAggregate, 0, len(byTag))
	for _, agg := range byTag {
		aggregates = append(aggregates, agg)
	}
	sort.Slice(aggregates, func(i, j int) bool {
		if c := aggregates[i].spent.Cmp(aggregates[j].spent); c != 0 {
			return c > 0
		}
		if c := aggregates[i].planned.Cmp(aggregates[j].planned); c != 0 {
			return c > 0
		}
		return aggregates[i].tag.TagID < aggregates[j].tag.TagID
	})

	result := make([]TagSpending, len(aggregates))
	for i, agg := range aggregates {
		result[i] = TagSpending{
			TagID:            agg.tag.TagID,
			Name:             agg.tag.Name,
			Icon:             agg.tag.Icon,
			Color:            agg.tag.Color,
			Total:            agg.spent.StringFixed(2),
			Planned:          agg.planned.StringFixed(2),
			TransactionCount: agg.txCount,
			PlannedEntries:   agg.plannedEntries,
		}
	}

	return result, nil
}

type GetTagByIDInput struct {
	TagID          int
	UserID         int
	OrganizationID int
}

func (s *service) GetTagByID(ctx context.Context, input GetTagByIDInput) (Tag, error) {
	model, err := s.Repository.FetchTagByID(ctx, fetchTagByIDParams{
		TagID:          input.TagID,
		UserID:         input.UserID,
		OrganizationID: input.OrganizationID,
	})
	if err != nil {
		return Tag{}, errors.Wrap(err, "failed to fetch tag")
	}

	return Tag{}.FromModel(&model), nil
}

type CreateTagInput struct {
	UserID         int
	OrganizationID int
	Name           string
	Icon           string
	Color          string
}

func (s *service) CreateTag(ctx context.Context, input CreateTagInput) (Tag, error) {
	// Validate required fields
	if input.Name == "" {
		return Tag{}, fmt.Errorf("name is required")
	}

	// Set defaults
	icon := input.Icon
	if icon == "" {
		icon = "🏷️"
	}
	color := input.Color
	if color == "" {
		color = "#6B7280"
	}

	model, err := s.Repository.InsertTag(ctx, insertTagParams{
		UserID:         input.UserID,
		OrganizationID: input.OrganizationID,
		Name:           input.Name,
		Icon:           icon,
		Color:          color,
	})
	if err != nil {
		return Tag{}, err
	}

	return Tag{}.FromModel(&model), nil
}

type UpdateTagInput struct {
	TagID          int
	UserID         int
	OrganizationID int
	Name           *string
	Icon           *string
	Color          *string
}

func (s *service) UpdateTag(ctx context.Context, input UpdateTagInput) (Tag, error) {
	model, err := s.Repository.ModifyTag(ctx, modifyTagParams{
		TagID:          input.TagID,
		UserID:         input.UserID,
		OrganizationID: input.OrganizationID,
		Name:           input.Name,
		Icon:           input.Icon,
		Color:          input.Color,
	})
	if err != nil {
		return Tag{}, errors.Wrap(err, "failed to update tag")
	}

	return Tag{}.FromModel(&model), nil
}

type DeleteTagInput struct {
	TagID          int
	UserID         int
	OrganizationID int
}

func (s *service) DeleteTag(ctx context.Context, input DeleteTagInput) error {
	return s.Repository.RemoveTag(ctx, removeTagParams{
		TagID:          input.TagID,
		UserID:         input.UserID,
		OrganizationID: input.OrganizationID,
	})
}

// ============================================================================
// Transaction Tags
// ============================================================================

type GetTransactionTagsInput struct {
	TransactionID  int
	OrganizationID int
}

func (s *service) GetTransactionTags(ctx context.Context, input GetTransactionTagsInput) ([]Tag, error) {
	if _, err := s.Repository.FetchTransactionByID(ctx, fetchTransactionByIDParams{
		TransactionID:  input.TransactionID,
		OrganizationID: input.OrganizationID,
	}); err != nil {
		return nil, errors.Wrap(err, "failed to fetch transaction")
	}

	models, err := s.Repository.FetchTagsByTransactionID(ctx, fetchTagsByTransactionIDParams{
		TransactionID: input.TransactionID,
	})
	if err != nil {
		return nil, err
	}

	return Tags{}.FromModel(models), nil
}

type SetTransactionTagsInput struct {
	TransactionID  int
	OrganizationID int
	TagIDs         []int
}

func (s *service) SetTransactionTags(ctx context.Context, input SetTransactionTagsInput) error {
	if _, err := s.Repository.FetchTransactionByID(ctx, fetchTransactionByIDParams{
		TransactionID:  input.TransactionID,
		OrganizationID: input.OrganizationID,
	}); err != nil {
		return errors.Wrap(err, "failed to fetch transaction")
	}
	if err := s.ensureTagsInOrganization(ctx, input.TagIDs, input.OrganizationID); err != nil {
		return err
	}

	return s.db.Tx(ctx, func(ctx context.Context) error {
		return s.Repository.SetTransactionTags(ctx, setTransactionTagsParams{
			TransactionID: input.TransactionID,
			TagIDs:        input.TagIDs,
		})
	})
}

// ensureTagsInOrganization rejects tags that do not exist in the organization,
// so a transaction can never reference another organization's tag.
func (s *service) ensureTagsInOrganization(ctx context.Context, tagIDs []int, organizationID int) error {
	for _, tagID := range tagIDs {
		_, err := s.Repository.FetchTagByID(ctx, fetchTagByIDParams{
			TagID:          tagID,
			OrganizationID: organizationID,
		})
		if errors.Is(err, sql.ErrNoRows) {
			return errors.Wrap(internalerrors.ErrTagNotFound, "tag %d", tagID)
		}
		if err != nil {
			return errors.Wrap(err, "failed to fetch tag")
		}
	}
	return nil
}

// ============================================================================
// Planned Entry Tags
// ============================================================================

type GetPlannedEntryTagsInput struct {
	PlannedEntryID int
}

func (s *service) GetPlannedEntryTags(ctx context.Context, input GetPlannedEntryTagsInput) ([]Tag, error) {
	models, err := s.Repository.FetchTagsByPlannedEntryID(ctx, fetchTagsByPlannedEntryIDParams{
		PlannedEntryID: input.PlannedEntryID,
	})
	if err != nil {
		return nil, err
	}
	return Tags{}.FromModel(models), nil
}

type SetPlannedEntryTagsInput struct {
	PlannedEntryID int
	TagIDs         []int
}

func (s *service) SetPlannedEntryTags(ctx context.Context, input SetPlannedEntryTagsInput) error {
	return s.Repository.SetPlannedEntryTags(ctx, setPlannedEntryTagsParams{
		PlannedEntryID: input.PlannedEntryID,
		TagIDs:         input.TagIDs,
	})
}

// ============================================================================
// Similarity Classification
// ============================================================================

const (
	// SimilarityThreshold is the minimum trigram similarity to consider descriptions as related
	SimilarityThreshold = 0.6
	// SimilarityLookbackMonths is how far back to look for categorized transactions
	SimilarityLookbackMonths = 3
	// SimilarityAutoClassifyMinScore is the minimum score to auto-classify without review
	SimilarityAutoClassifyMinScore = 0.7
	// ClassifiedBySimilarity is the value for classified_by when auto-classified
	ClassifiedBySimilarity = "similarity"
)

type SuggestCategoryInput struct {
	OriginalDescription string
	OrganizationID      int
	TransactionType     string
}

type SuggestCategoryOutput struct {
	CategoryID           *int    // Best category (nil if no history found)
	SuggestedDescription *string // Most common user-edited description for similar transactions
	Confidence           float64 // Normalized score (0.0 - 1.0)
	IsAmbiguous          bool    // true if 2+ categories found for similar descriptions
}

// SuggestCategoryForTransaction analyzes past categorized transactions to find
// the best category match for a description. Returns ambiguity information
// so the caller can decide whether to auto-classify or suggest.
func (s *service) SuggestCategoryForTransaction(ctx context.Context, input SuggestCategoryInput) (SuggestCategoryOutput, error) {
	distribution, err := s.Repository.FetchSimilarCategoryDistribution(ctx, fetchSimilarCategoryDistributionParams{
		OriginalDescription: input.OriginalDescription,
		OrganizationID:      input.OrganizationID,
		TransactionType:     input.TransactionType,
		SimilarityThreshold: SimilarityThreshold,
		LookbackMonths:      SimilarityLookbackMonths,
	})
	if err != nil {
		return SuggestCategoryOutput{}, fmt.Errorf("fetch similar categories: %w", err)
	}

	// No history — unknown
	if len(distribution) == 0 {
		return SuggestCategoryOutput{}, nil
	}

	best := distribution[0] // Sorted by score DESC

	// Normalize score to 0-1 range.
	// The raw score is AVG(similarity) * LN(frequency + 1).
	// Max theoretical: similarity=1.0 * LN(inf) → unbounded, but practically
	// capped around 3-4 for realistic frequencies.
	// We use the avg_similarity as the primary confidence signal since it's
	// already in [0,1], weighted slightly by whether we have frequency backing.
	confidence := best.AvgSimilarity
	if best.Frequency > 1 {
		// Small bonus for repeated matches, capped at 1.0
		bonus := 0.05 * float64(best.Frequency-1)
		if bonus > 0.15 {
			bonus = 0.15
		}
		confidence += bonus
		if confidence > 1.0 {
			confidence = 1.0
		}
	}

	return SuggestCategoryOutput{
		CategoryID:           &best.CategoryID,
		SuggestedDescription: best.SuggestedDescription,
		Confidence:           confidence,
		IsAmbiguous:          len(distribution) >= 2,
	}, nil
}

type GetTransactionsNeedingReviewInput struct {
	OrganizationID int
	Month          int
	Year           int
}

// GetTransactionsNeedingReview returns transactions that were auto-classified by
// similarity (need confirmation) or have suggestions but no category (need action).
func (s *service) GetTransactionsNeedingReview(ctx context.Context, input GetTransactionsNeedingReviewInput) ([]Transaction, error) {
	models, err := s.Repository.FetchTransactionsNeedingReview(ctx, fetchTransactionsNeedingReviewParams{
		OrganizationID: input.OrganizationID,
		Month:          input.Month,
		Year:           input.Year,
	})
	if err != nil {
		return nil, fmt.Errorf("fetch transactions needing review: %w", err)
	}
	return Transactions{}.FromModel(models), nil
}
