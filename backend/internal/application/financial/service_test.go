package financial

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
	"slices"
	"testing"
	"time"

	internalerrors "github.com/catrutech/celeiro/internal/errors"
	"github.com/catrutech/celeiro/pkg/system"

	"github.com/shopspring/decimal"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/mock"
)

// MockRepository is a mock implementation of Repository for testing
type MockRepository struct {
	mock.Mock
}

// Categories
func (m *MockRepository) FetchCategories(ctx context.Context, params fetchCategoriesParams) ([]CategoryModel, error) {
	args := m.Called(ctx, params)
	return args.Get(0).([]CategoryModel), args.Error(1)
}

func (m *MockRepository) FetchCategoriesByIDs(ctx context.Context, params fetchCategoriesByIDsParams) ([]CategoryModel, error) {
	args := m.Called(ctx, params)
	return args.Get(0).([]CategoryModel), args.Error(1)
}

func (m *MockRepository) FetchCategoryByID(ctx context.Context, params fetchCategoryByIDParams) (CategoryModel, error) {
	args := m.Called(ctx, params)
	return args.Get(0).(CategoryModel), args.Error(1)
}

func (m *MockRepository) InsertCategory(ctx context.Context, params insertCategoryParams) (CategoryModel, error) {
	args := m.Called(ctx, params)
	return args.Get(0).(CategoryModel), args.Error(1)
}

func (m *MockRepository) ModifyCategory(ctx context.Context, params modifyCategoryParams) (CategoryModel, error) {
	args := m.Called(ctx, params)
	return args.Get(0).(CategoryModel), args.Error(1)
}

func (m *MockRepository) RemoveCategory(ctx context.Context, params removeCategoryParams) error {
	args := m.Called(ctx, params)
	return args.Error(0)
}

// Accounts
func (m *MockRepository) FetchAccounts(ctx context.Context, params fetchAccountsParams) ([]AccountModel, error) {
	args := m.Called(ctx, params)
	return args.Get(0).([]AccountModel), args.Error(1)
}

func (m *MockRepository) FetchAccountByID(ctx context.Context, params fetchAccountByIDParams) (AccountModel, error) {
	args := m.Called(ctx, params)
	return args.Get(0).(AccountModel), args.Error(1)
}

func (m *MockRepository) InsertAccount(ctx context.Context, params insertAccountParams) (AccountModel, error) {
	args := m.Called(ctx, params)
	return args.Get(0).(AccountModel), args.Error(1)
}

func (m *MockRepository) ModifyAccount(ctx context.Context, params modifyAccountParams) (AccountModel, error) {
	args := m.Called(ctx, params)
	return args.Get(0).(AccountModel), args.Error(1)
}

func (m *MockRepository) RemoveAccount(ctx context.Context, params removeAccountParams) error {
	args := m.Called(ctx, params)
	return args.Error(0)
}

// Transactions
func (m *MockRepository) FetchTransactions(ctx context.Context, params fetchTransactionsParams) ([]TransactionModel, error) {
	args := m.Called(ctx, params)
	return args.Get(0).([]TransactionModel), args.Error(1)
}

func (m *MockRepository) SearchTransactions(ctx context.Context, params searchTransactionsParams) ([]TransactionModel, error) {
	args := m.Called(ctx, params)
	return args.Get(0).([]TransactionModel), args.Error(1)
}

func (m *MockRepository) FetchTransactionByID(ctx context.Context, params fetchTransactionByIDParams) (TransactionModel, error) {
	args := m.Called(ctx, params)
	return args.Get(0).(TransactionModel), args.Error(1)
}

func (m *MockRepository) FetchTransactionsByMonth(ctx context.Context, params fetchTransactionsByMonthParams) ([]TransactionModel, error) {
	args := m.Called(ctx, params)
	return args.Get(0).([]TransactionModel), args.Error(1)
}

func (m *MockRepository) FetchMatchedTransactionIDs(ctx context.Context, params fetchMatchedTransactionIDsParams) ([]int, error) {
	args := m.Called(ctx, params)
	return args.Get(0).([]int), args.Error(1)
}

func (m *MockRepository) InsertTransaction(ctx context.Context, params insertTransactionParams) (TransactionModel, error) {
	args := m.Called(ctx, params)
	return args.Get(0).(TransactionModel), args.Error(1)
}

func (m *MockRepository) FetchTransactionsByFITIDs(ctx context.Context, params fetchTransactionsByFITIDsParams) ([]TransactionModel, error) {
	args := m.Called(ctx, params)
	return args.Get(0).([]TransactionModel), args.Error(1)
}

func (m *MockRepository) BulkInsertTransactions(ctx context.Context, params bulkInsertTransactionsParams) ([]TransactionModel, error) {
	args := m.Called(ctx, params)
	return args.Get(0).([]TransactionModel), args.Error(1)
}

func (m *MockRepository) ModifyTransaction(ctx context.Context, params modifyTransactionParams) (TransactionModel, error) {
	args := m.Called(ctx, params)
	return args.Get(0).(TransactionModel), args.Error(1)
}

func (m *MockRepository) RemoveTransaction(ctx context.Context, params removeTransactionParams) error {
	args := m.Called(ctx, params)
	return args.Error(0)
}

func (m *MockRepository) FetchTransactionsForPatternMatching(ctx context.Context, params fetchTransactionsForPatternMatchingParams) ([]TransactionModel, error) {
	args := m.Called(ctx, params)
	return args.Get(0).([]TransactionModel), args.Error(1)
}

func (m *MockRepository) FetchUncategorizedTransactions(ctx context.Context, params fetchUncategorizedTransactionsParams) ([]TransactionModel, error) {
	args := m.Called(ctx, params)
	return args.Get(0).([]TransactionModel), args.Error(1)
}

func (m *MockRepository) FetchSimilarCategoryDistribution(ctx context.Context, params fetchSimilarCategoryDistributionParams) ([]CategoryDistributionModel, error) {
	args := m.Called(ctx, params)
	return args.Get(0).([]CategoryDistributionModel), args.Error(1)
}

func (m *MockRepository) SetTransactionSimilarityResult(ctx context.Context, params setTransactionSimilarityResultParams) error {
	args := m.Called(ctx, params)
	return args.Error(0)
}

func (m *MockRepository) FetchTransactionsNeedingReview(ctx context.Context, params fetchTransactionsNeedingReviewParams) ([]TransactionModel, error) {
	args := m.Called(ctx, params)
	return args.Get(0).([]TransactionModel), args.Error(1)
}

// Spending Aggregation
func (m *MockRepository) FetchSpendingByCategory(ctx context.Context, params fetchSpendingByCategoryParams) (map[int]decimal.Decimal, error) {
	args := m.Called(ctx, params)
	if args.Get(0) == nil {
		return nil, args.Error(1)
	}
	return args.Get(0).(map[int]decimal.Decimal), args.Error(1)
}

// Classification Rules
func (m *MockRepository) FetchClassificationRules(ctx context.Context, params fetchClassificationRulesParams) ([]ClassificationRuleModel, error) {
	args := m.Called(ctx, params)
	return args.Get(0).([]ClassificationRuleModel), args.Error(1)
}

func (m *MockRepository) FetchClassificationRuleByID(ctx context.Context, params fetchClassificationRuleByIDParams) (ClassificationRuleModel, error) {
	args := m.Called(ctx, params)
	return args.Get(0).(ClassificationRuleModel), args.Error(1)
}

func (m *MockRepository) InsertClassificationRule(ctx context.Context, params insertClassificationRuleParams) (ClassificationRuleModel, error) {
	args := m.Called(ctx, params)
	return args.Get(0).(ClassificationRuleModel), args.Error(1)
}

func (m *MockRepository) ModifyClassificationRule(ctx context.Context, params modifyClassificationRuleParams) (ClassificationRuleModel, error) {
	args := m.Called(ctx, params)
	return args.Get(0).(ClassificationRuleModel), args.Error(1)
}

func (m *MockRepository) RemoveClassificationRule(ctx context.Context, params removeClassificationRuleParams) error {
	args := m.Called(ctx, params)
	return args.Error(0)
}

// Category Budgets
func (m *MockRepository) FetchCategoryBudgets(ctx context.Context, params fetchCategoryBudgetsParams) ([]CategoryBudgetModel, error) {
	args := m.Called(ctx, params)
	return args.Get(0).([]CategoryBudgetModel), args.Error(1)
}

func (m *MockRepository) FetchCategoryBudgetByID(ctx context.Context, params fetchCategoryBudgetByIDParams) (CategoryBudgetModel, error) {
	args := m.Called(ctx, params)
	return args.Get(0).(CategoryBudgetModel), args.Error(1)
}

func (m *MockRepository) InsertCategoryBudget(ctx context.Context, params insertCategoryBudgetParams) (CategoryBudgetModel, error) {
	args := m.Called(ctx, params)
	return args.Get(0).(CategoryBudgetModel), args.Error(1)
}

func (m *MockRepository) ModifyCategoryBudget(ctx context.Context, params modifyCategoryBudgetParams) (CategoryBudgetModel, error) {
	args := m.Called(ctx, params)
	return args.Get(0).(CategoryBudgetModel), args.Error(1)
}

func (m *MockRepository) RemoveCategoryBudget(ctx context.Context, params removeCategoryBudgetParams) error {
	args := m.Called(ctx, params)
	return args.Error(0)
}

func (m *MockRepository) IsMonthClosed(ctx context.Context, params monthClosureParams) (bool, error) {
	args := m.Called(ctx, params)
	return args.Bool(0), args.Error(1)
}

func (m *MockRepository) MarkMonthClosed(ctx context.Context, params monthClosureParams) error {
	args := m.Called(ctx, params)
	return args.Error(0)
}

// Planned Entries
func (m *MockRepository) FetchPlannedEntries(ctx context.Context, params fetchPlannedEntriesParams) ([]PlannedEntryModel, error) {
	args := m.Called(ctx, params)
	return args.Get(0).([]PlannedEntryModel), args.Error(1)
}

func (m *MockRepository) FetchPlannedEntrySumsByCategory(ctx context.Context, params fetchPlannedEntrySumsByCategoryParams) (map[int]decimal.Decimal, error) {
	args := m.Called(ctx, params)
	return args.Get(0).(map[int]decimal.Decimal), args.Error(1)
}

func (m *MockRepository) FetchPlannedEntryByID(ctx context.Context, params fetchPlannedEntryByIDParams) (PlannedEntryModel, error) {
	args := m.Called(ctx, params)
	return args.Get(0).(PlannedEntryModel), args.Error(1)
}

func (m *MockRepository) FetchPlannedEntriesByParent(ctx context.Context, params fetchPlannedEntriesByParentParams) ([]PlannedEntryModel, error) {
	args := m.Called(ctx, params)
	return args.Get(0).([]PlannedEntryModel), args.Error(1)
}

func (m *MockRepository) InsertPlannedEntry(ctx context.Context, params insertPlannedEntryParams) (PlannedEntryModel, error) {
	args := m.Called(ctx, params)
	return args.Get(0).(PlannedEntryModel), args.Error(1)
}

func (m *MockRepository) ModifyPlannedEntry(ctx context.Context, params modifyPlannedEntryParams) (PlannedEntryModel, error) {
	args := m.Called(ctx, params)
	return args.Get(0).(PlannedEntryModel), args.Error(1)
}

func (m *MockRepository) RemovePlannedEntry(ctx context.Context, params removePlannedEntryParams) error {
	args := m.Called(ctx, params)
	return args.Error(0)
}

// Planned Entry Statuses
func (m *MockRepository) FetchPlannedEntryStatus(ctx context.Context, params fetchPlannedEntryStatusParams) (PlannedEntryStatusModel, error) {
	args := m.Called(ctx, params)
	return args.Get(0).(PlannedEntryStatusModel), args.Error(1)
}

func (m *MockRepository) FetchPlannedEntryStatusesByMonth(ctx context.Context, params fetchPlannedEntryStatusesByMonthParams) ([]PlannedEntryStatusModel, error) {
	args := m.Called(ctx, params)
	return args.Get(0).([]PlannedEntryStatusModel), args.Error(1)
}

func (m *MockRepository) FetchPlannedEntryStatusByTransactionID(ctx context.Context, params fetchPlannedEntryStatusByTransactionIDParams) (PlannedEntryStatusModel, error) {
	args := m.Called(ctx, params)
	return args.Get(0).(PlannedEntryStatusModel), args.Error(1)
}

func (m *MockRepository) UpsertPlannedEntryStatus(ctx context.Context, params upsertPlannedEntryStatusParams) (PlannedEntryStatusModel, error) {
	args := m.Called(ctx, params)
	return args.Get(0).(PlannedEntryStatusModel), args.Error(1)
}

func (m *MockRepository) ModifyPlannedEntryStatus(ctx context.Context, params modifyPlannedEntryStatusParams) (PlannedEntryStatusModel, error) {
	args := m.Called(ctx, params)
	return args.Get(0).(PlannedEntryStatusModel), args.Error(1)
}

func (m *MockRepository) ClearPlannedEntryMatch(ctx context.Context, params clearPlannedEntryMatchParams) (PlannedEntryStatusModel, error) {
	args := m.Called(ctx, params)
	return args.Get(0).(PlannedEntryStatusModel), args.Error(1)
}

func (m *MockRepository) ClearPlannedEntryDismissal(ctx context.Context, params clearPlannedEntryDismissalParams) (PlannedEntryStatusModel, error) {
	args := m.Called(ctx, params)
	return args.Get(0).(PlannedEntryStatusModel), args.Error(1)
}

func (m *MockRepository) RemovePlannedEntryStatus(ctx context.Context, params removePlannedEntryStatusParams) error {
	args := m.Called(ctx, params)
	return args.Error(0)
}

// Monthly Snapshots
func (m *MockRepository) FetchMonthlySnapshots(ctx context.Context, params fetchMonthlySnapshotsParams) ([]MonthlySnapshotModel, error) {
	args := m.Called(ctx, params)
	return args.Get(0).([]MonthlySnapshotModel), args.Error(1)
}

func (m *MockRepository) FetchMonthlySnapshotByID(ctx context.Context, params fetchMonthlySnapshotByIDParams) (MonthlySnapshotModel, error) {
	args := m.Called(ctx, params)
	return args.Get(0).(MonthlySnapshotModel), args.Error(1)
}

func (m *MockRepository) InsertMonthlySnapshot(ctx context.Context, params insertMonthlySnapshotParams) (MonthlySnapshotModel, error) {
	args := m.Called(ctx, params)
	return args.Get(0).(MonthlySnapshotModel), args.Error(1)
}

// Advanced Patterns
func (m *MockRepository) FetchAdvancedPatterns(ctx context.Context, params fetchAdvancedPatternsParams) ([]AdvancedPatternModel, error) {
	args := m.Called(ctx, params)
	return args.Get(0).([]AdvancedPatternModel), args.Error(1)
}

func (m *MockRepository) FetchAdvancedPatternByID(ctx context.Context, params fetchAdvancedPatternByIDParams) (AdvancedPatternModel, error) {
	args := m.Called(ctx, params)
	return args.Get(0).(AdvancedPatternModel), args.Error(1)
}

func (m *MockRepository) InsertAdvancedPattern(ctx context.Context, params insertAdvancedPatternParams) (AdvancedPatternModel, error) {
	args := m.Called(ctx, params)
	return args.Get(0).(AdvancedPatternModel), args.Error(1)
}

func (m *MockRepository) ModifyAdvancedPattern(ctx context.Context, params modifyAdvancedPatternParams) (AdvancedPatternModel, error) {
	args := m.Called(ctx, params)
	return args.Get(0).(AdvancedPatternModel), args.Error(1)
}

func (m *MockRepository) RemoveAdvancedPattern(ctx context.Context, params removeAdvancedPatternParams) error {
	args := m.Called(ctx, params)
	return args.Error(0)
}

func (m *MockRepository) FetchPlannedEntriesByPatternIDs(ctx context.Context, params fetchPlannedEntriesByPatternIDsParams) ([]PlannedEntryByPatternModel, error) {
	args := m.Called(ctx, params)
	return args.Get(0).([]PlannedEntryByPatternModel), args.Error(1)
}

// Savings Goals
func (m *MockRepository) FetchSavingsGoals(ctx context.Context, params fetchSavingsGoalsParams) ([]SavingsGoalModel, error) {
	args := m.Called(ctx, params)
	return args.Get(0).([]SavingsGoalModel), args.Error(1)
}

func (m *MockRepository) FetchSavingsGoalByID(ctx context.Context, params fetchSavingsGoalByIDParams) (SavingsGoalModel, error) {
	args := m.Called(ctx, params)
	return args.Get(0).(SavingsGoalModel), args.Error(1)
}

func (m *MockRepository) InsertSavingsGoal(ctx context.Context, params insertSavingsGoalParams) (SavingsGoalModel, error) {
	args := m.Called(ctx, params)
	return args.Get(0).(SavingsGoalModel), args.Error(1)
}

func (m *MockRepository) ModifySavingsGoal(ctx context.Context, params modifySavingsGoalParams) (SavingsGoalModel, error) {
	args := m.Called(ctx, params)
	return args.Get(0).(SavingsGoalModel), args.Error(1)
}

func (m *MockRepository) RemoveSavingsGoal(ctx context.Context, params removeSavingsGoalParams) error {
	args := m.Called(ctx, params)
	return args.Error(0)
}

func (m *MockRepository) AddContribution(ctx context.Context, params addContributionParams) (SavingsGoalModel, error) {
	args := m.Called(ctx, params)
	return args.Get(0).(SavingsGoalModel), args.Error(1)
}

func (m *MockRepository) FetchGoalContributions(ctx context.Context, params fetchGoalContributionsParams) ([]TransactionModel, error) {
	args := m.Called(ctx, params)
	return args.Get(0).([]TransactionModel), args.Error(1)
}

func (m *MockRepository) FetchGoalMonthlyContributions(ctx context.Context, params fetchGoalMonthlyContributionsParams) ([]GoalMonthlyContributionModel, error) {
	args := m.Called(ctx, params)
	return args.Get(0).([]GoalMonthlyContributionModel), args.Error(1)
}

// Tags
func (m *MockRepository) FetchTags(ctx context.Context, params fetchTagsParams) ([]TagModel, error) {
	args := m.Called(ctx, params)
	return args.Get(0).([]TagModel), args.Error(1)
}

func (m *MockRepository) FetchTagSpendingByMonth(ctx context.Context, params fetchTagSpendingByMonthParams) ([]TagSpendingModel, error) {
	args := m.Called(ctx, params)
	return args.Get(0).([]TagSpendingModel), args.Error(1)
}

func (m *MockRepository) FetchTagPlannedByMonth(ctx context.Context, params fetchTagPlannedByMonthParams) ([]TagPlannedModel, error) {
	args := m.Called(ctx, params)
	return args.Get(0).([]TagPlannedModel), args.Error(1)
}

func (m *MockRepository) FetchTagPlannedEntriesByMonth(ctx context.Context, params fetchTagPlannedEntriesByMonthParams) ([]TagPlannedEntryModel, error) {
	args := m.Called(ctx, params)
	return args.Get(0).([]TagPlannedEntryModel), args.Error(1)
}

func (m *MockRepository) FetchIncomeBudgetForMonth(ctx context.Context, params fetchIncomeBudgetForMonthParams) (decimal.Decimal, error) {
	args := m.Called(ctx, params)
	return args.Get(0).(decimal.Decimal), args.Error(1)
}

func (m *MockRepository) FetchTagByID(ctx context.Context, params fetchTagByIDParams) (TagModel, error) {
	args := m.Called(ctx, params)
	return args.Get(0).(TagModel), args.Error(1)
}

func (m *MockRepository) InsertTag(ctx context.Context, params insertTagParams) (TagModel, error) {
	args := m.Called(ctx, params)
	return args.Get(0).(TagModel), args.Error(1)
}

func (m *MockRepository) ModifyTag(ctx context.Context, params modifyTagParams) (TagModel, error) {
	args := m.Called(ctx, params)
	return args.Get(0).(TagModel), args.Error(1)
}

func (m *MockRepository) RemoveTag(ctx context.Context, params removeTagParams) error {
	args := m.Called(ctx, params)
	return args.Error(0)
}

// Transaction Tags (junction table)
func (m *MockRepository) FetchTagsByTransactionID(ctx context.Context, params fetchTagsByTransactionIDParams) ([]TagModel, error) {
	args := m.Called(ctx, params)
	return args.Get(0).([]TagModel), args.Error(1)
}

func (m *MockRepository) SetTransactionTags(ctx context.Context, params setTransactionTagsParams) error {
	args := m.Called(ctx, params)
	return args.Error(0)
}

// Planned Entry Tags (junction table)
func (m *MockRepository) FetchTagsByPlannedEntryID(ctx context.Context, params fetchTagsByPlannedEntryIDParams) ([]TagModel, error) {
	args := m.Called(ctx, params)
	return args.Get(0).([]TagModel), args.Error(1)
}

func (m *MockRepository) SetPlannedEntryTags(ctx context.Context, params setPlannedEntryTagsParams) error {
	args := m.Called(ctx, params)
	return args.Error(0)
}

func (m *MockRepository) FetchTagsBySavingsGoalID(ctx context.Context, params fetchTagsBySavingsGoalIDParams) ([]TagModel, error) {
	args := m.Called(ctx, params)
	return args.Get(0).([]TagModel), args.Error(1)
}

func (m *MockRepository) SetSavingsGoalTags(ctx context.Context, params setSavingsGoalTagsParams) error {
	args := m.Called(ctx, params)
	return args.Error(0)
}

func TestFinancialService_GenerateSavingsGoalEntries_UsesLastDayOfTargetMonth(t *testing.T) {
	testCases := []struct {
		name        string
		month       int
		year        int
		expectedDay int
	}{
		{name: "non-leap year February", month: 2, year: 2027, expectedDay: 28},
		{name: "leap year February", month: 2, year: 2028, expectedDay: 29},
		{name: "thirty day month", month: 4, year: 2028, expectedDay: 30},
		{name: "thirty one day month", month: 7, year: 2028, expectedDay: 31},
		{name: "year end", month: 12, year: 2028, expectedDay: 31},
	}

	for _, testCase := range testCases {
		t.Run(testCase.name, func(t *testing.T) {
			mockRepo := new(MockRepository)
			svc := &service{Repository: mockRepo, system: system.NewSystem()}
			ctx := context.Background()
			categoryID := 7
			monthlyContribution := decimal.NewFromInt(100)
			goal := SavingsGoalModel{
				SavingsGoalID:       11,
				UserID:              10,
				OrganizationID:      9,
				CategoryID:          &categoryID,
				Name:                "Reserva de emergencia",
				GoalType:            SavingsGoalTypeInvestimento,
				TargetAmount:        decimal.NewFromInt(1000),
				InitialAmount:       decimal.Zero,
				MonthlyContribution: &monthlyContribution,
			}

			mockRepo.On("FetchSavingsGoals", ctx, mock.Anything).Return([]SavingsGoalModel{goal}, nil)
			mockRepo.On("FetchPlannedEntries", ctx, mock.Anything).Return([]PlannedEntryModel{}, nil)
			mockRepo.On("FetchGoalContributions", ctx, mock.Anything).Return([]TransactionModel{}, nil)
			mockRepo.On("InsertPlannedEntry", ctx, mock.MatchedBy(func(params insertPlannedEntryParams) bool {
				return params.ExpectedDayStart != nil &&
					params.ExpectedDayEnd != nil &&
					*params.ExpectedDayStart == testCase.expectedDay &&
					*params.ExpectedDayEnd == testCase.expectedDay
			})).Return(PlannedEntryModel{PlannedEntryID: 21}, nil).Once()
			mockRepo.On("FetchTagsBySavingsGoalID", ctx, mock.Anything).Return([]TagModel{}, nil)

			err := svc.generateSavingsGoalEntries(ctx, 10, 9, testCase.month, testCase.year)

			assert.NoError(t, err)
			mockRepo.AssertExpectations(t)
		})
	}
}

func TestFinancialService_GenerateSavingsGoalEntries_SetsLastDayOnExistingEntryWithoutExpectedDay(t *testing.T) {
	mockRepo := new(MockRepository)
	svc := &service{Repository: mockRepo, system: system.NewSystem()}
	ctx := context.Background()
	goalID := 11
	targetMonth := 2
	targetYear := 2028
	existingEntry := PlannedEntryModel{
		PlannedEntryID: 21,
		SavingsGoalID:  &goalID,
		TargetMonth:    &targetMonth,
		TargetYear:     &targetYear,
	}

	mockRepo.On("FetchSavingsGoals", ctx, mock.Anything).Return([]SavingsGoalModel{}, nil)
	mockRepo.On("FetchPlannedEntries", ctx, mock.Anything).Return([]PlannedEntryModel{existingEntry}, nil)
	mockRepo.On("ModifyPlannedEntry", ctx, mock.MatchedBy(func(params modifyPlannedEntryParams) bool {
		return params.PlannedEntryID == existingEntry.PlannedEntryID &&
			params.UserID == 10 &&
			params.OrganizationID == 9 &&
			params.ExpectedDayStart != nil &&
			params.ExpectedDayEnd != nil &&
			*params.ExpectedDayStart == 29 &&
			*params.ExpectedDayEnd == 29
	})).Return(existingEntry, nil).Once()

	err := svc.generateSavingsGoalEntries(ctx, 10, 9, targetMonth, targetYear)

	assert.NoError(t, err)
	mockRepo.AssertExpectations(t)
}

func TestFinancialService_GenerateSavingsGoalEntries_PreservesManualExpectedDay(t *testing.T) {
	manualDay := 15
	testCases := []struct {
		name  string
		entry PlannedEntryModel
	}{
		{name: "date range", entry: PlannedEntryModel{ExpectedDayStart: &manualDay, ExpectedDayEnd: &manualDay}},
		{name: "legacy date", entry: PlannedEntryModel{ExpectedDay: &manualDay}},
	}

	for _, testCase := range testCases {
		t.Run(testCase.name, func(t *testing.T) {
			mockRepo := new(MockRepository)
			svc := &service{Repository: mockRepo, system: system.NewSystem()}
			ctx := context.Background()
			goalID, categoryID := 11, 7
			targetMonth, targetYear := 2, 2028
			entry := testCase.entry
			entry.PlannedEntryID = 21
			entry.SavingsGoalID = &goalID
			entry.TargetMonth = &targetMonth
			entry.TargetYear = &targetYear

			mockRepo.On("FetchSavingsGoals", ctx, mock.Anything).Return([]SavingsGoalModel{{
				SavingsGoalID: goalID,
				CategoryID:    &categoryID,
			}}, nil).Once()
			mockRepo.On("FetchPlannedEntries", ctx, mock.Anything).Return([]PlannedEntryModel{entry}, nil).Once()

			err := svc.generateSavingsGoalEntries(ctx, 10, 9, targetMonth, targetYear)

			assert.NoError(t, err)
			mockRepo.AssertNotCalled(t, "ModifyPlannedEntry", mock.Anything, mock.Anything)
			mockRepo.AssertNotCalled(t, "InsertPlannedEntry", mock.Anything, mock.Anything)
			mockRepo.AssertExpectations(t)
		})
	}
}

func TestFinancialService_GenerateSavingsGoalEntries_LeavesUnrelatedEntriesUnchanged(t *testing.T) {
	mockRepo := new(MockRepository)
	svc := &service{Repository: mockRepo, system: system.NewSystem()}
	ctx := context.Background()
	goalID := 11
	targetMonth, targetYear := 2, 2028
	otherMonth, otherYear := 3, 2027
	entries := []PlannedEntryModel{
		{PlannedEntryID: 21, SavingsGoalID: &goalID, TargetMonth: &otherMonth, TargetYear: &targetYear},
		{PlannedEntryID: 22, SavingsGoalID: &goalID, TargetMonth: &targetMonth, TargetYear: &otherYear},
		{PlannedEntryID: 23, TargetMonth: &targetMonth, TargetYear: &targetYear},
		{PlannedEntryID: 24, SavingsGoalID: &goalID},
	}

	mockRepo.On("FetchSavingsGoals", ctx, mock.Anything).Return([]SavingsGoalModel{}, nil).Once()
	mockRepo.On("FetchPlannedEntries", ctx, mock.Anything).Return(entries, nil).Once()

	err := svc.generateSavingsGoalEntries(ctx, 10, 9, targetMonth, targetYear)

	assert.NoError(t, err)
	mockRepo.AssertNotCalled(t, "ModifyPlannedEntry", mock.Anything, mock.Anything)
	mockRepo.AssertNotCalled(t, "InsertPlannedEntry", mock.Anything, mock.Anything)
	mockRepo.AssertExpectations(t)
}

// ============================================================================
// Service Tests
// ============================================================================

func TestFinancialService_CreateCategoryBudget_RejectsClosedMonth(t *testing.T) {
	mockRepo := new(MockRepository)
	svc := &service{Repository: mockRepo, system: system.NewSystem()}
	ctx := context.Background()

	mockRepo.On("IsMonthClosed", ctx, monthClosureParams{
		OrganizationID: 9,
		Month:          6,
		Year:           2026,
	}).Return(true, nil)
	mockRepo.On("InsertCategoryBudget", ctx, mock.Anything).Return(CategoryBudgetModel{}, nil).Maybe()

	_, err := svc.CreateCategoryBudget(ctx, CreateCategoryBudgetInput{
		UserID:           10,
		OrganizationID:   9,
		CategoryID:       67,
		Month:            6,
		Year:             2026,
		ControlledAmount: decimal.NewFromInt(50),
	})

	assert.ErrorIs(t, err, internalerrors.ErrMonthClosed)
	mockRepo.AssertNotCalled(t, "InsertCategoryBudget", mock.Anything, mock.Anything)
	mockRepo.AssertExpectations(t)
}

func TestFinancialService_CreateTransaction_RejectsClosedMonth(t *testing.T) {
	mockRepo := new(MockRepository)
	svc := &service{Repository: mockRepo, system: system.NewSystem()}
	ctx := context.Background()

	mockRepo.On("IsMonthClosed", ctx, monthClosureParams{OrganizationID: 9, Month: 6, Year: 2026}).Return(true, nil)

	_, err := svc.CreateTransaction(ctx, CreateTransactionInput{
		AccountID: 1, UserID: 10, OrganizationID: 9, Description: "Mercado",
		Amount: decimal.NewFromInt(20), TransactionDate: "2026-06-18", TransactionType: TransactionTypeDebit,
	})

	assert.ErrorIs(t, err, internalerrors.ErrMonthClosed)
	mockRepo.AssertNotCalled(t, "InsertTransaction", mock.Anything, mock.Anything)
}

func TestFinancialService_UpdateTransaction_RejectsClosedMonth(t *testing.T) {
	mockRepo := new(MockRepository)
	svc := &service{Repository: mockRepo, system: system.NewSystem()}
	ctx := context.Background()
	tx := TransactionModel{TransactionID: 4, TransactionDate: time.Date(2026, time.June, 18, 0, 0, 0, 0, time.UTC)}

	mockRepo.On("FetchTransactionByID", ctx, fetchTransactionByIDParams{TransactionID: 4, OrganizationID: 9}).Return(tx, nil)
	mockRepo.On("IsMonthClosed", ctx, monthClosureParams{OrganizationID: 9, Month: 6, Year: 2026}).Return(true, nil)

	description := "Novo nome"
	_, err := svc.UpdateTransaction(ctx, UpdateTransactionInput{TransactionID: 4, OrganizationID: 9, Description: &description})

	assert.ErrorIs(t, err, internalerrors.ErrMonthClosed)
	mockRepo.AssertNotCalled(t, "ModifyTransaction", mock.Anything, mock.Anything)
}

func TestFinancialService_MatchPlannedEntry_RejectsClosedMonth(t *testing.T) {
	mockRepo := new(MockRepository)
	svc := &service{Repository: mockRepo, system: system.NewSystem()}
	ctx := context.Background()

	mockRepo.On("IsMonthClosed", ctx, monthClosureParams{OrganizationID: 9, Month: 6, Year: 2026}).Return(true, nil)

	_, err := svc.MatchPlannedEntryToTransaction(ctx, MatchPlannedEntryInput{
		PlannedEntryID: 2, TransactionID: 4, Month: 6, Year: 2026, UserID: 10, OrganizationID: 9,
	})

	assert.ErrorIs(t, err, internalerrors.ErrMonthClosed)
	mockRepo.AssertNotCalled(t, "FetchPlannedEntryByID", mock.Anything, mock.Anything)
}

func TestFinancialService_CloseMonth_MarksMonthClosedAfterSuccess(t *testing.T) {
	mockRepo := new(MockRepository)
	svc := &service{Repository: mockRepo, system: system.NewSystem()}
	ctx := context.Background()
	closure := monthClosureParams{OrganizationID: 9, Month: 6, Year: 2026}

	mockRepo.On("IsMonthClosed", ctx, closure).Return(false, nil)
	mockRepo.On("FetchCategoryBudgets", ctx, mock.Anything).Return([]CategoryBudgetModel{}, nil)
	mockRepo.On("FetchTransactionsByMonth", ctx, fetchTransactionsByMonthParams{
		OrganizationID: 9,
		Month:          6,
		Year:           2026,
	}).Return([]TransactionModel{}, nil)
	mockRepo.On("MarkMonthClosed", ctx, closure).Return(nil)

	result, err := svc.CloseMonth(ctx, CloseMonthInput{
		UserID:         10,
		OrganizationID: 9,
		Month:          6,
		Year:           2026,
	})

	assert.NoError(t, err)
	assert.True(t, result.Surplus.IsZero())
	mockRepo.AssertExpectations(t)
}

func TestGetCategories_Success(t *testing.T) {
	mockRepo := new(MockRepository)
	svc := &service{
		metrics:    nil,
		Repository: mockRepo,
		system:     system.NewSystem(),
	}

	ctx := context.Background()
	organizationID := 1

	expectedModels := []CategoryModel{
		{CategoryID: 1, Name: "Food", Icon: "🍔", IsSystem: true, OrganizationID: nil},
		{CategoryID: 2, Name: "Custom", Icon: "✨", IsSystem: false, OrganizationID: &organizationID},
	}

	mockRepo.On("FetchCategories", ctx, mock.MatchedBy(func(params fetchCategoriesParams) bool {
		return *params.OrganizationID == organizationID && params.IncludeSystem == true
	})).Return(expectedModels, nil)

	result, err := svc.GetCategories(ctx, GetCategoriesInput{
		OrganizationID: organizationID,
		IncludeSystem:  true,
	})

	assert.NoError(t, err)
	assert.Len(t, result, 2)
	assert.Equal(t, "Food", result[0].Name)
	assert.True(t, result[0].IsSystem)
	mockRepo.AssertExpectations(t)
}

func TestCreateAccount_Success(t *testing.T) {
	mockRepo := new(MockRepository)
	svc := &service{
		metrics:    nil,
		Repository: mockRepo,
		system:     system.NewSystem(),
	}

	ctx := context.Background()
	balance := decimal.NewFromFloat(1000.50)

	expectedModel := AccountModel{
		AccountID:      1,
		UserID:         1,
		OrganizationID: 1,
		Name:           "Checking Account",
		AccountType:    AccountTypeChecking,
		BankName:       "Test Bank",
		Balance:        balance,
		Currency:       "BRL",
		IsActive:       true,
	}

	mockRepo.On("InsertAccount", ctx, mock.MatchedBy(func(params insertAccountParams) bool {
		return params.Name == "Checking Account" &&
			params.AccountType == AccountTypeChecking &&
			params.Balance.Equal(balance)
	})).Return(expectedModel, nil)

	result, err := svc.CreateAccount(ctx, CreateAccountInput{
		UserID:         1,
		OrganizationID: 1,
		Name:           "Checking Account",
		AccountType:    AccountTypeChecking,
		BankName:       "Test Bank",
		Balance:        balance,
		Currency:       "BRL",
	})

	assert.NoError(t, err)
	assert.Equal(t, 1, result.AccountID)
	assert.Equal(t, "Checking Account", result.Name)
	assert.True(t, result.Balance.Equal(balance))
	mockRepo.AssertExpectations(t)
}

func TestGetTransactions_DefaultLimit(t *testing.T) {
	mockRepo := new(MockRepository)
	svc := &service{
		metrics:    nil,
		Repository: mockRepo,
		system:     system.NewSystem(),
	}

	ctx := context.Background()
	expectedModels := []TransactionModel{}

	mockRepo.On("FetchTransactions", ctx, mock.MatchedBy(func(params fetchTransactionsParams) bool {
		// Should default to 100 if limit is 0
		return params.Limit == 100
	})).Return(expectedModels, nil)

	_, err := svc.GetTransactions(ctx, GetTransactionsInput{
		AccountID:      1,
		OrganizationID: 1,
		Limit:          0, // Should default to 100
		Offset:         0,
	})

	assert.NoError(t, err)
	mockRepo.AssertExpectations(t)
}

func TestFinancialService_CreateTransaction_PreservesDescriptionAndNotes(t *testing.T) {
	mockRepo := new(MockRepository)
	svc := &service{Repository: mockRepo, system: system.NewSystem()}
	ctx := context.Background()

	mockRepo.On("IsMonthClosed", ctx, monthClosureParams{OrganizationID: 9, Month: 7, Year: 2026}).Return(false, nil)
	mockRepo.On("InsertTransaction", ctx, mock.MatchedBy(func(params insertTransactionParams) bool {
		return params.Description == "Mercado semanal" &&
			params.OriginalDescription == "Mercado semanal" &&
			params.Notes == "Compra para a família"
	})).Return(TransactionModel{
		TransactionID:       1,
		Description:         "Mercado semanal",
		OriginalDescription: stringPointer("Mercado semanal"),
		Notes:               stringPointer("Compra para a família"),
	}, nil)

	transaction, err := svc.CreateTransaction(ctx, CreateTransactionInput{
		AccountID:       9,
		UserID:          10,
		OrganizationID:  9,
		Description:     "Mercado semanal",
		Amount:          decimal.NewFromInt(100),
		TransactionDate: "2026-07-19",
		TransactionType: TransactionTypeDebit,
		Notes:           "Compra para a família",
	})

	assert.NoError(t, err)
	assert.Equal(t, "Compra para a família", *transaction.Notes)
	mockRepo.AssertExpectations(t)
}

func stringPointer(value string) *string {
	return &value
}

func TestFinancialService_PlannedEntryAppliesToMonth_DoesNotBackfillBeforeCreation(t *testing.T) {
	entry := PlannedEntryModel{CreatedAt: time.Date(2026, time.July, 18, 12, 0, 0, 0, time.UTC)}

	assert.False(t, plannedEntryAppliesToMonth(entry, 6, 2026))
	assert.True(t, plannedEntryAppliesToMonth(entry, 7, 2026))
	assert.True(t, plannedEntryAppliesToMonth(entry, 1, 2027))
}

func TestFinancialService_ComputePlannedEntryStatus_FutureExpectedDayIsScheduled(t *testing.T) {
	svc := &service{}
	expectedDay := 21
	entry := PlannedEntryModel{ExpectedDay: &expectedDay, ExpectedDayEnd: &expectedDay}

	status := svc.computePlannedEntryStatus(entry, 18, 7, 2026, 7, 2026)

	assert.Equal(t, PlannedEntryStatusScheduled, status)
}

func TestFinancialService_ComputePlannedEntryStatus_PastExpectedDayIsPending(t *testing.T) {
	svc := &service{}
	expectedDay := 17
	entry := PlannedEntryModel{ExpectedDay: &expectedDay}

	status := svc.computePlannedEntryStatus(entry, 18, 7, 2026, 7, 2026)

	assert.Equal(t, PlannedEntryStatusPending, status)
}

// pacingCategoryTestSetup expects one scoped category batch, never an N+1 lookup.
func pacingCategoryTestSetup(mockRepo *MockRepository, categories []CategoryModel) {
	ids := make([]int, 0, len(categories))
	for _, category := range categories {
		ids = append(ids, category.CategoryID)
	}
	slices.Sort(ids)
	mockRepo.On("FetchCategoriesByIDs", mock.Anything, fetchCategoriesByIDsParams{
		CategoryIDs: ids, OrganizationID: 1,
	}).Return(categories, nil).Once()
}

// pacingTestSetup wires budget-driven category lookups and the pacing totals.
func pacingTestSetup(mockRepo *MockRepository, categories []CategoryModel, budgets []CategoryBudgetModel, plannedIncome decimal.Decimal) {
	pacingCategoryTestSetup(mockRepo, categories)
	mockRepo.On("FetchCategoryBudgets", mock.Anything, mock.Anything).Return(budgets, nil)
	controlledIDs := []int{}
	for _, category := range categories {
		if category.CategoryType != "income" {
			controlledIDs = append(controlledIDs, category.CategoryID)
		}
	}
	slices.Sort(controlledIDs)
	mockRepo.On("FetchTransactionsByMonth", mock.Anything, mock.MatchedBy(func(params fetchTransactionsByMonthParams) bool {
		return params.OrganizationID == 1 && slices.Equal(params.CategoryIDs, controlledIDs)
	})).Return([]TransactionModel{}, nil)
	mockRepo.On("FetchMatchedTransactionIDs", mock.Anything, mock.Anything).Return([]int{}, nil)
	mockRepo.On("FetchIncomeBudgetForMonth", mock.Anything, mock.Anything).Return(plannedIncome, nil)
}

func TestGetControllableCategoryPacing_FiltersBelowOnePercentOfIncome(t *testing.T) {
	mockRepo := new(MockRepository)
	svc := &service{Repository: mockRepo, system: system.NewSystem()}
	ctx := context.Background()

	categories := []CategoryModel{
		{CategoryID: 10, Name: "Família", Icon: "🛏️", IsControllable: true},
		{CategoryID: 20, Name: "Compras Essenciais", Icon: "👕", IsControllable: true},
	}
	// Planned income 39000 -> 1% threshold is 390.00.
	budgets := []CategoryBudgetModel{
		{CategoryID: 10, ControlledAmount: decimal.NewFromInt(1)},   // below threshold -> hidden
		{CategoryID: 20, ControlledAmount: decimal.NewFromInt(500)}, // above threshold -> shown
	}
	pacingTestSetup(mockRepo, categories, budgets, decimal.NewFromInt(39000))

	result, err := svc.GetControllableCategoryPacing(ctx, GetControllableCategoryPacingInput{
		UserID: 1, OrganizationID: 1, Month: 6, Year: 2026,
	})

	assert.NoError(t, err)
	assert.Len(t, result.Categories, 1)
	assert.Equal(t, "Compras Essenciais", result.Categories[0].CategoryName)
}

func TestGetControllableCategoryPacing_NoIncomeShowsAll(t *testing.T) {
	mockRepo := new(MockRepository)
	svc := &service{Repository: mockRepo, system: system.NewSystem()}
	ctx := context.Background()

	categories := []CategoryModel{
		{CategoryID: 10, Name: "Família", Icon: "🛏️", IsControllable: true},
		{CategoryID: 20, Name: "Compras Essenciais", Icon: "👕", IsControllable: true},
	}
	budgets := []CategoryBudgetModel{
		{CategoryID: 10, ControlledAmount: decimal.NewFromInt(1)},
		{CategoryID: 20, ControlledAmount: decimal.NewFromInt(500)},
	}
	// No planned income: nothing to filter against, so everything shows.
	pacingTestSetup(mockRepo, categories, budgets, decimal.Zero)

	result, err := svc.GetControllableCategoryPacing(ctx, GetControllableCategoryPacingInput{
		UserID: 1, OrganizationID: 1, Month: 6, Year: 2026,
	})

	assert.NoError(t, err)
	assert.Len(t, result.Categories, 2)
}

func TestGetControllableCategoryPacing_IncludesSystemCategories(t *testing.T) {
	mockRepo := new(MockRepository)
	svc := &service{Repository: mockRepo, system: system.NewSystem()}
	ctx := context.Background()

	// System categories (Transporte, Moradia, Dívida...) carry budgets too; the
	// pacing list must request them, otherwise they silently disappear from the
	// widget regardless of budget size.
	categories := []CategoryModel{
		{CategoryID: 10, Name: "Transporte", IsSystem: true, CategoryType: "expense"},
	}
	budgets := []CategoryBudgetModel{
		{CategoryID: 10, ControlledAmount: decimal.NewFromInt(1700)},
	}
	pacingCategoryTestSetup(mockRepo, categories)
	mockRepo.On("FetchCategoryBudgets", mock.Anything, mock.Anything).Return(budgets, nil)
	mockRepo.On("FetchTransactionsByMonth", mock.Anything, mock.Anything).Return([]TransactionModel{}, nil)
	mockRepo.On("FetchMatchedTransactionIDs", mock.Anything, mock.Anything).Return([]int{}, nil)
	mockRepo.On("FetchIncomeBudgetForMonth", mock.Anything, mock.Anything).Return(decimal.NewFromInt(45000), nil)

	result, err := svc.GetControllableCategoryPacing(ctx, GetControllableCategoryPacingInput{
		UserID: 1, OrganizationID: 1, Month: 6, Year: 2026,
	})

	assert.NoError(t, err)
	assert.Len(t, result.Categories, 1)
	assert.Equal(t, "Transporte", result.Categories[0].CategoryName)
	mockRepo.AssertExpectations(t)
}

func TestGetControllableCategoryPacing_ExcludesIncomeCategories(t *testing.T) {
	mockRepo := new(MockRepository)
	svc := &service{Repository: mockRepo, system: system.NewSystem()}
	ctx := context.Background()

	// Income categories (Receita) have large controlled amounts but pacing is
	// about expense control; they must not appear even above the 1% threshold.
	categories := []CategoryModel{
		{CategoryID: 53, Name: "Receita", IsSystem: true, CategoryType: "income"},
		{CategoryID: 58, Name: "Mercado", CategoryType: "expense"},
	}
	budgets := []CategoryBudgetModel{
		{CategoryID: 53, ControlledAmount: decimal.NewFromInt(45000)},
		{CategoryID: 58, ControlledAmount: decimal.NewFromInt(3500)},
	}
	pacingTestSetup(mockRepo, categories, budgets, decimal.NewFromInt(45000))

	result, err := svc.GetControllableCategoryPacing(ctx, GetControllableCategoryPacingInput{
		UserID: 1, OrganizationID: 1, Month: 6, Year: 2026,
	})

	assert.NoError(t, err)
	assert.Len(t, result.Categories, 1)
	assert.Equal(t, "Mercado", result.Categories[0].CategoryName)
}

func TestGetControllableCategoryPacing_ExcludesPlannedSpending(t *testing.T) {
	mockRepo := new(MockRepository)
	svc := &service{Repository: mockRepo, system: system.NewSystem()}
	ctx := context.Background()

	// The pacing budget is the controlled amount only (planned entries are
	// budgeted separately), so spending matched to a planned entry must not
	// count toward the pace; only unplanned (controlled) spending does.
	categoryID := 58
	categories := []CategoryModel{
		{CategoryID: categoryID, Name: "Mercado", CategoryType: "expense"},
	}
	budgets := []CategoryBudgetModel{
		{CategoryID: categoryID, ControlledAmount: decimal.NewFromInt(3500)},
	}
	transactions := []TransactionModel{
		{TransactionID: 7, CategoryID: &categoryID, TransactionType: TransactionTypeDebit, Amount: decimal.NewFromInt(250)}, // matched to a planned entry
		{TransactionID: 8, CategoryID: &categoryID, TransactionType: TransactionTypeDebit, Amount: decimal.NewFromInt(100)}, // unplanned
	}
	pacingCategoryTestSetup(mockRepo, categories)
	mockRepo.On("FetchCategoryBudgets", mock.Anything, mock.Anything).Return(budgets, nil)
	mockRepo.On("FetchTransactionsByMonth", mock.Anything, mock.Anything).Return(transactions, nil)
	mockRepo.On("FetchMatchedTransactionIDs", mock.Anything, mock.Anything).Return([]int{7}, nil)
	mockRepo.On("FetchIncomeBudgetForMonth", mock.Anything, mock.Anything).Return(decimal.NewFromInt(45000), nil)

	result, err := svc.GetControllableCategoryPacing(ctx, GetControllableCategoryPacingInput{
		UserID: 1, OrganizationID: 1, Month: 6, Year: 2026,
	})

	assert.NoError(t, err)
	assert.Len(t, result.Categories, 1)
	assert.True(t, result.Categories[0].Spent.Equal(decimal.NewFromInt(100)),
		"spent should count only unplanned spending, got %s", result.Categories[0].Spent)
}

func TestGetControllableCategoryPacing_UsesBudgetGranularityForExpectedSpend(t *testing.T) {
	mockRepo := new(MockRepository)
	sys := system.NewStubSystem()
	sys.Time.SetTimes(time.Date(2026, 6, 1, 12, 0, 0, 0, time.UTC))
	svc := &service{Repository: mockRepo, system: sys.ToSystem()}
	ctx := context.Background()

	categoryID := 58
	categories := []CategoryModel{
		{CategoryID: categoryID, Name: "Mercado", CategoryType: "expense"},
	}
	granularity := 5
	budgets := []CategoryBudgetModel{
		{CategoryID: categoryID, ControlledAmount: decimal.NewFromInt(1000), Granularity: &granularity},
	}
	transactions := []TransactionModel{
		{TransactionID: 8, CategoryID: &categoryID, TransactionType: TransactionTypeDebit, Amount: decimal.NewFromInt(200)},
	}
	pacingCategoryTestSetup(mockRepo, categories)
	mockRepo.On("FetchCategoryBudgets", mock.Anything, mock.Anything).Return(budgets, nil)
	mockRepo.On("FetchTransactionsByMonth", mock.Anything, mock.Anything).Return(transactions, nil)
	mockRepo.On("FetchMatchedTransactionIDs", mock.Anything, mock.Anything).Return([]int{}, nil)
	mockRepo.On("FetchIncomeBudgetForMonth", mock.Anything, mock.Anything).Return(decimal.Zero, nil)

	result, err := svc.GetControllableCategoryPacing(ctx, GetControllableCategoryPacingInput{
		UserID: 1, OrganizationID: 1, Month: 6, Year: 2026,
	})

	assert.NoError(t, err)
	assert.Len(t, result.Categories, 1)
	assert.True(t, result.Categories[0].Expected.Equal(decimal.NewFromInt(250)),
		"expected should allow the first granularity chunk, got %s", result.Categories[0].Expected)
	assert.Equal(t, 5, result.Categories[0].Granularity)
	assert.Equal(t, "configured", result.Categories[0].GranularitySource)
	assert.Equal(t, PaceStatusUnderPace, result.Categories[0].Status)
}

func TestGetControllableCategoryPacing_DerivesGranularityFromPreviousMonth(t *testing.T) {
	mockRepo := new(MockRepository)
	sys := system.NewStubSystem()
	sys.Time.SetTimes(time.Date(2026, 6, 1, 12, 0, 0, 0, time.UTC))
	svc := &service{Repository: mockRepo, system: sys.ToSystem()}
	ctx := context.Background()

	categoryID := 58
	categories := []CategoryModel{
		{CategoryID: categoryID, Name: "Mercado", CategoryType: "expense"},
	}
	budgets := []CategoryBudgetModel{
		{CategoryID: categoryID, ControlledAmount: decimal.NewFromInt(1000), Granularity: nil},
	}
	currentTransactions := []TransactionModel{
		{TransactionID: 8, CategoryID: &categoryID, TransactionType: TransactionTypeDebit, Amount: decimal.NewFromInt(200)},
	}
	previousTransactions := []TransactionModel{
		{TransactionID: 1, CategoryID: &categoryID, TransactionType: TransactionTypeDebit, Amount: decimal.NewFromInt(50)},
		{TransactionID: 2, CategoryID: &categoryID, TransactionType: TransactionTypeDebit, Amount: decimal.NewFromInt(60)},
		{TransactionID: 3, CategoryID: &categoryID, TransactionType: TransactionTypeDebit, Amount: decimal.NewFromInt(70)},
		{TransactionID: 4, CategoryID: &categoryID, TransactionType: TransactionTypeDebit, Amount: decimal.NewFromInt(80)},
		{TransactionID: 5, CategoryID: &categoryID, TransactionType: TransactionTypeDebit, Amount: decimal.NewFromInt(90)},
	}
	pacingCategoryTestSetup(mockRepo, categories)
	mockRepo.On("FetchCategoryBudgets", mock.Anything, mock.Anything).Return(budgets, nil)
	mockRepo.On("FetchTransactionsByMonth", mock.Anything, mock.MatchedBy(func(params fetchTransactionsByMonthParams) bool {
		return params.Month == 6 && params.Year == 2026 && slices.Equal(params.CategoryIDs, []int{categoryID})
	})).Return(currentTransactions, nil)
	mockRepo.On("FetchTransactionsByMonth", mock.Anything, mock.MatchedBy(func(params fetchTransactionsByMonthParams) bool {
		return params.Month == 5 && params.Year == 2026 && slices.Equal(params.CategoryIDs, []int{categoryID})
	})).Return(previousTransactions, nil)
	mockRepo.On("FetchMatchedTransactionIDs", mock.Anything, mock.Anything).Return([]int{}, nil)
	mockRepo.On("FetchIncomeBudgetForMonth", mock.Anything, mock.Anything).Return(decimal.Zero, nil)

	result, err := svc.GetControllableCategoryPacing(ctx, GetControllableCategoryPacingInput{
		UserID: 1, OrganizationID: 1, Month: 6, Year: 2026,
	})

	assert.NoError(t, err)
	assert.Len(t, result.Categories, 1)
	assert.True(t, result.Categories[0].Expected.Equal(decimal.NewFromInt(250)),
		"expected should use previous month count as granularity, got %s", result.Categories[0].Expected)
	assert.Equal(t, 5, result.Categories[0].Granularity)
	assert.Equal(t, "previous_month", result.Categories[0].GranularitySource)
	assert.Equal(t, PaceStatusUnderPace, result.Categories[0].Status)
}

func TestGetPlannedEntryByID_ReturnsTagIDs(t *testing.T) {
	mockRepo := new(MockRepository)
	svc := &service{Repository: mockRepo, system: system.NewSystem()}
	ctx := context.Background()

	mockRepo.On("FetchPlannedEntryByID", mock.Anything, mock.Anything).
		Return(PlannedEntryModel{PlannedEntryID: 7, Description: "Escola", EntryType: "expense"}, nil)
	mockRepo.On("FetchTagsByPlannedEntryID", mock.Anything, mock.Anything).
		Return([]TagModel{{TagID: 3}, {TagID: 9}}, nil)

	entry, err := svc.GetPlannedEntryByID(ctx, GetPlannedEntryByIDInput{
		PlannedEntryID: 7, UserID: 1, OrganizationID: 1,
	})

	assert.NoError(t, err)
	assert.Equal(t, []int{3, 9}, entry.TagIDs)
	mockRepo.AssertExpectations(t)
}

func TestGetTagSpending_UnionsPlannedAndSpent(t *testing.T) {
	mockRepo := new(MockRepository)
	svc := &service{Repository: mockRepo, system: system.NewSystem()}
	ctx := context.Background()
	orgID := 1

	// Tag 1: spent and planned.    Tag 2: spent only.    Tag 3: planned only (no spending yet).
	spendingModels := []TagSpendingModel{
		{TagID: 1, Name: "Mercado", Icon: "🛒", Color: "#C6943A", Total: decimal.NewFromInt(450), TransactionCount: 3},
		{TagID: 2, Name: "Lazer", Icon: "🎮", Color: "#6B7280", Total: decimal.NewFromInt(120), TransactionCount: 1},
	}
	plannedModels := []TagPlannedModel{
		{TagID: 1, Name: "Mercado", Icon: "🛒", Color: "#C6943A", Total: decimal.NewFromInt(500)},
		{TagID: 3, Name: "Escola", Icon: "🏫", Color: "#A67A2A", Total: decimal.NewFromInt(800)},
	}
	plannedEntryModels := []TagPlannedEntryModel{
		{TagID: 1, PlannedEntryID: 10, Description: "Supermercado", Amount: decimal.NewFromInt(500), Status: PlannedEntryStatusMatched, Paid: true},
		{TagID: 3, PlannedEntryID: 11, Description: "Mensalidade", Amount: decimal.NewFromInt(800), Status: PlannedEntryStatusScheduled, Paid: false},
	}
	mockRepo.On("FetchTagSpendingByMonth", mock.Anything, mock.Anything).Return(spendingModels, nil)
	mockRepo.On("FetchTagPlannedByMonth", mock.Anything, mock.Anything).Return(plannedModels, nil)
	mockRepo.On("FetchTagPlannedEntriesByMonth", mock.Anything, mock.Anything).Return(plannedEntryModels, nil)

	result, err := svc.GetTagSpending(ctx, GetTagSpendingInput{OrganizationID: orgID, Month: 6, Year: 2026})

	assert.NoError(t, err)
	assert.Len(t, result, 3)

	// Sorted by spent desc, then planned desc: Mercado (450), Lazer (120), Escola (0 spent).
	assert.Equal(t, "Mercado", result[0].Name)
	assert.Equal(t, "450.00", result[0].Total)
	assert.Equal(t, "500.00", result[0].Planned)
	assert.Equal(t, 3, result[0].TransactionCount)
	assert.Len(t, result[0].PlannedEntries, 1)
	assert.True(t, result[0].PlannedEntries[0].Paid)

	assert.Equal(t, "Lazer", result[1].Name)
	assert.Equal(t, "120.00", result[1].Total)
	assert.Equal(t, "0.00", result[1].Planned)

	// Planned-only tag still appears so the user knows what to set aside.
	assert.Equal(t, "Escola", result[2].Name)
	assert.Equal(t, "0.00", result[2].Total)
	assert.Equal(t, "800.00", result[2].Planned)
	assert.Equal(t, 0, result[2].TransactionCount)
	assert.Len(t, result[2].PlannedEntries, 1)
	assert.False(t, result[2].PlannedEntries[0].Paid)

	mockRepo.AssertExpectations(t)
}

func TestCreateSavingsGoal_ReturnsNameExistsForOpenGoalNameConflict(t *testing.T) {
	mockRepo := new(MockRepository)
	svc := &service{Repository: mockRepo, system: system.NewSystem()}
	ctx := context.Background()

	mockRepo.On("InsertSavingsGoal", mock.Anything, mock.Anything).
		Return(SavingsGoalModel{}, errors.New(`ERROR: duplicate key value violates unique constraint "idx_savings_goals_open_org_name"`))

	_, err := svc.CreateSavingsGoal(ctx, CreateSavingsGoalInput{
		UserID:         1,
		OrganizationID: 1,
		Name:           "Reserva",
		GoalType:       SavingsGoalTypeInvestimento,
		TargetAmount:   decimal.NewFromInt(1000),
	})

	assert.ErrorIs(t, err, internalerrors.ErrSavingsGoalNameExists)
	mockRepo.AssertExpectations(t)
}

func TestDeletePlannedEntry_Success(t *testing.T) {
	mockRepo := new(MockRepository)
	svc := &service{
		metrics:    nil,
		Repository: mockRepo,
		system:     system.NewSystem(),
	}

	ctx := context.Background()

	mockRepo.On("RemovePlannedEntry", ctx, removePlannedEntryParams{
		PlannedEntryID: 42,
		UserID:         1,
		OrganizationID: 1,
	}).Return(nil)

	err := svc.DeletePlannedEntry(ctx, DeletePlannedEntryInput{
		PlannedEntryID: 42,
		UserID:         1,
		OrganizationID: 1,
	})

	assert.NoError(t, err)
	mockRepo.AssertExpectations(t)
}

func TestDeletePlannedEntry_RepositoryError(t *testing.T) {
	mockRepo := new(MockRepository)
	svc := &service{
		metrics:    nil,
		Repository: mockRepo,
		system:     system.NewSystem(),
	}

	ctx := context.Background()

	mockRepo.On("RemovePlannedEntry", ctx, removePlannedEntryParams{
		PlannedEntryID: 99,
		UserID:         1,
		OrganizationID: 1,
	}).Return(fmt.Errorf("entry not found"))

	err := svc.DeletePlannedEntry(ctx, DeletePlannedEntryInput{
		PlannedEntryID: 99,
		UserID:         1,
		OrganizationID: 1,
	})

	assert.Error(t, err)
	assert.Contains(t, err.Error(), "failed to delete planned entry")
	mockRepo.AssertExpectations(t)
}

func TestDeletePlannedEntry_NotFound(t *testing.T) {
	mockRepo := new(MockRepository)
	svc := &service{
		metrics:    nil,
		Repository: mockRepo,
		system:     system.NewSystem(),
	}

	ctx := context.Background()

	mockRepo.On("RemovePlannedEntry", ctx, removePlannedEntryParams{
		PlannedEntryID: 999,
		UserID:         1,
		OrganizationID: 1,
	}).Return(sql.ErrNoRows)

	err := svc.DeletePlannedEntry(ctx, DeletePlannedEntryInput{
		PlannedEntryID: 999,
		UserID:         1,
		OrganizationID: 1,
	})

	assert.Error(t, err)
	assert.Equal(t, ErrPlannedEntryNotFound, err)
	mockRepo.AssertExpectations(t)
}

// ============================================================================
// Similarity Classification Tests
// ============================================================================

func TestSuggestCategoryForTransaction_Unambiguous_HighConfidence(t *testing.T) {
	// When a description maps to exactly 1 category with high score,
	// it should auto-classify.
	mockRepo := new(MockRepository)
	svc := &service{
		metrics:    nil,
		Repository: mockRepo,
		system:     system.NewSystem(),
	}

	ctx := context.Background()
	desc := "PAG*JoseDaSilva"

	suggestedDesc := "José - Mercado"
	mockRepo.On("FetchSimilarCategoryDistribution", ctx, mock.MatchedBy(func(p fetchSimilarCategoryDistributionParams) bool {
		return p.OriginalDescription == desc && p.OrganizationID == 1 && p.LookbackMonths == 3
	})).Return([]CategoryDistributionModel{
		{CategoryID: 10, SuggestedDescription: &suggestedDesc, AvgSimilarity: 0.85, Frequency: 5, Score: 1.52},
	}, nil)

	result, err := svc.SuggestCategoryForTransaction(ctx, SuggestCategoryInput{
		OriginalDescription: desc,
		OrganizationID:      1,
	})

	assert.NoError(t, err)
	assert.NotNil(t, result.CategoryID)
	assert.Equal(t, 10, *result.CategoryID)
	assert.NotNil(t, result.SuggestedDescription)
	assert.Equal(t, "José - Mercado", *result.SuggestedDescription)
	assert.False(t, result.IsAmbiguous)
	assert.Greater(t, result.Confidence, 0.0)
	mockRepo.AssertExpectations(t)
}

func TestSuggestCategoryForTransaction_Ambiguous_MultipleCategories(t *testing.T) {
	// When a description maps to 2+ categories (e.g., Amazon),
	// it should mark as ambiguous and only suggest, never auto-classify.
	mockRepo := new(MockRepository)
	svc := &service{
		metrics:    nil,
		Repository: mockRepo,
		system:     system.NewSystem(),
	}

	ctx := context.Background()
	desc := "AMZN MKTP US*AB1234"

	mockRepo.On("FetchSimilarCategoryDistribution", ctx, mock.MatchedBy(func(p fetchSimilarCategoryDistributionParams) bool {
		return p.OriginalDescription == desc && p.OrganizationID == 1
	})).Return([]CategoryDistributionModel{
		{CategoryID: 10, AvgSimilarity: 0.82, Frequency: 8, Score: 1.80}, // Electronics
		{CategoryID: 20, AvgSimilarity: 0.80, Frequency: 4, Score: 1.28}, // Groceries
		{CategoryID: 30, AvgSimilarity: 0.78, Frequency: 2, Score: 0.86}, // Household
	}, nil)

	result, err := svc.SuggestCategoryForTransaction(ctx, SuggestCategoryInput{
		OriginalDescription: desc,
		OrganizationID:      1,
	})

	assert.NoError(t, err)
	assert.True(t, result.IsAmbiguous)
	// Should still return the best suggestion even when ambiguous
	assert.NotNil(t, result.CategoryID)
	assert.Equal(t, 10, *result.CategoryID) // Highest score
	mockRepo.AssertExpectations(t)
}

func TestSuggestCategoryForTransaction_NoHistory(t *testing.T) {
	// When there are no similar transactions at all,
	// it should return nil category (unknown).
	mockRepo := new(MockRepository)
	svc := &service{
		metrics:    nil,
		Repository: mockRepo,
		system:     system.NewSystem(),
	}

	ctx := context.Background()
	desc := "COMPLETELY NEW MERCHANT"

	mockRepo.On("FetchSimilarCategoryDistribution", ctx, mock.MatchedBy(func(p fetchSimilarCategoryDistributionParams) bool {
		return p.OriginalDescription == desc
	})).Return([]CategoryDistributionModel{}, nil)

	result, err := svc.SuggestCategoryForTransaction(ctx, SuggestCategoryInput{
		OriginalDescription: desc,
		OrganizationID:      1,
	})

	assert.NoError(t, err)
	assert.Nil(t, result.CategoryID)
	assert.False(t, result.IsAmbiguous)
	assert.Equal(t, 0.0, result.Confidence)
	mockRepo.AssertExpectations(t)
}

func TestSuggestCategoryForTransaction_Unambiguous_LowConfidence(t *testing.T) {
	// When a description maps to 1 category but with a low score,
	// it should still suggest (not auto-classify). The caller decides the threshold.
	mockRepo := new(MockRepository)
	svc := &service{
		metrics:    nil,
		Repository: mockRepo,
		system:     system.NewSystem(),
	}

	ctx := context.Background()
	desc := "PARTIAL MATCH DESC"

	mockRepo.On("FetchSimilarCategoryDistribution", ctx, mock.MatchedBy(func(p fetchSimilarCategoryDistributionParams) bool {
		return p.OriginalDescription == desc
	})).Return([]CategoryDistributionModel{
		{CategoryID: 15, AvgSimilarity: 0.45, Frequency: 1, Score: 0.31},
	}, nil)

	result, err := svc.SuggestCategoryForTransaction(ctx, SuggestCategoryInput{
		OriginalDescription: desc,
		OrganizationID:      1,
	})

	assert.NoError(t, err)
	assert.NotNil(t, result.CategoryID)
	assert.Equal(t, 15, *result.CategoryID)
	assert.False(t, result.IsAmbiguous)
	// Low confidence — caller should decide to suggest rather than auto-classify
	assert.Less(t, result.Confidence, 1.0)
	mockRepo.AssertExpectations(t)
}

func TestSuggestCategoryForTransaction_RepositoryError(t *testing.T) {
	mockRepo := new(MockRepository)
	svc := &service{
		metrics:    nil,
		Repository: mockRepo,
		system:     system.NewSystem(),
	}

	ctx := context.Background()

	mockRepo.On("FetchSimilarCategoryDistribution", ctx, mock.Anything).
		Return([]CategoryDistributionModel{}, fmt.Errorf("database error"))

	_, err := svc.SuggestCategoryForTransaction(ctx, SuggestCategoryInput{
		OriginalDescription: "anything",
		OrganizationID:      1,
	})

	assert.Error(t, err)
	assert.Contains(t, err.Error(), "fetch similar categories")
	mockRepo.AssertExpectations(t)
}

func TestGetTransactionsNeedingReview_Success(t *testing.T) {
	mockRepo := new(MockRepository)
	svc := &service{
		metrics:    nil,
		Repository: mockRepo,
		system:     system.NewSystem(),
	}

	ctx := context.Background()
	classifiedBy := "similarity"
	suggestedCatID := 10
	confidence := 0.75

	expectedModels := []TransactionModel{
		{
			TransactionID: 1,
			Description:   "Auto-classified",
			ClassifiedBy:  &classifiedBy,
			CategoryID:    &suggestedCatID,
		},
		{
			TransactionID:        2,
			Description:          "Suggestion only",
			SuggestedCategoryID:  &suggestedCatID,
			SuggestionConfidence: &confidence,
		},
	}

	mockRepo.On("FetchTransactionsNeedingReview", ctx, fetchTransactionsNeedingReviewParams{
		OrganizationID: 1,
		Month:          3,
		Year:           2026,
	}).Return(expectedModels, nil)

	result, err := svc.GetTransactionsNeedingReview(ctx, GetTransactionsNeedingReviewInput{
		OrganizationID: 1,
		Month:          3,
		Year:           2026,
	})

	assert.NoError(t, err)
	assert.Len(t, result, 2)
	assert.Equal(t, "Auto-classified", result[0].Description)
	assert.Equal(t, "Suggestion only", result[1].Description)
	mockRepo.AssertExpectations(t)
}
