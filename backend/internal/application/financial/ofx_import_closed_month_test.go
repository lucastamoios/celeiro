package financial

import (
	"context"
	"testing"

	internalerrors "github.com/catrutech/celeiro/internal/errors"
	"github.com/catrutech/celeiro/pkg/logging"
	"github.com/catrutech/celeiro/pkg/system"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/mock"
	"github.com/stretchr/testify/require"
)

// A card bill spans two calendar months, so its file mixes a closed month with an open one.
const cardBillAcrossMonthsOFX = `
<OFX>
<BANKTRANLIST>
<STMTTRN>
<TRNTYPE>DEBIT</TRNTYPE>
<DTPOSTED>20261127000000[-3:BRT]</DTPOSTED>
<TRNAMT>-10.00</TRNAMT>
<FITID>november-purchase</FITID>
<MEMO>Padaria</MEMO>
</STMTTRN>
<STMTTRN>
<TRNTYPE>DEBIT</TRNTYPE>
<DTPOSTED>20261202000000[-3:BRT]</DTPOSTED>
<TRNAMT>-20.00</TRNAMT>
<FITID>december-purchase</FITID>
<MEMO>Mercado</MEMO>
</STMTTRN>
</BANKTRANLIST>
</OFX>
`

func newClosedMonthImportService(closed ...monthClosureParams) (*service, *MockRepository) {
	repo := new(MockRepository)
	repo.On("FetchAccountByID", mock.Anything, mock.Anything).Return(AccountModel{AccountID: 1, OrganizationID: 1}, nil)
	for _, month := range closed {
		repo.On("IsMonthClosed", mock.Anything, month).Return(true, nil)
	}
	repo.On("IsMonthClosed", mock.Anything, mock.Anything).Return(false, nil).Maybe()
	repo.On("FetchTransactionsByFITIDs", mock.Anything, mock.Anything).Return([]TransactionModel{}, nil).Maybe()
	return &service{Repository: repo, system: system.NewSystem(), logger: &logging.TestLogger{}}, repo
}

func TestFinancialService_ImportTransactionsFromOFX_SkipsOnlyClosedMonths(t *testing.T) {
	svc, repo := newClosedMonthImportService(monthClosureParams{OrganizationID: 1, Month: 11, Year: 2026})
	repo.On("BulkInsertTransactions", mock.Anything, mock.MatchedBy(func(params bulkInsertTransactionsParams) bool {
		return len(params.Transactions) == 1 && *params.Transactions[0].OFXFitID == "december-purchase"
	})).Return([]TransactionModel{{TransactionID: 1, AccountID: 1, IsIgnored: true}}, nil)
	repo.On("FetchTransactionByID", mock.Anything, mock.Anything).Return(TransactionModel{TransactionID: 1, AccountID: 1, IsIgnored: true}, nil).Maybe()
	repo.On("FetchAdvancedPatterns", mock.Anything, mock.Anything).Return([]AdvancedPatternModel{}, nil).Maybe()

	result, err := svc.ImportTransactionsFromOFX(context.Background(), ImportOFXInput{
		UserID: 1, OrganizationID: 1, AccountID: 1, OFXData: []byte(cardBillAcrossMonthsOFX),
	})

	require.NoError(t, err)
	assert.Equal(t, 1, result.ImportedCount)
	assert.Equal(t, 1, result.SkippedClosedMonthCount)
	assert.Equal(t, 0, result.DuplicateCount)
	repo.AssertExpectations(t)
}

func TestFinancialService_ImportTransactionsFromOFX_RejectsFileWithOnlyClosedMonths(t *testing.T) {
	svc, repo := newClosedMonthImportService(
		monthClosureParams{OrganizationID: 1, Month: 11, Year: 2026},
		monthClosureParams{OrganizationID: 1, Month: 12, Year: 2026},
	)

	_, err := svc.ImportTransactionsFromOFX(context.Background(), ImportOFXInput{
		UserID: 1, OrganizationID: 1, AccountID: 1, OFXData: []byte(cardBillAcrossMonthsOFX),
	})

	assert.ErrorIs(t, err, internalerrors.ErrMonthClosed)
	repo.AssertNotCalled(t, "BulkInsertTransactions", mock.Anything, mock.Anything)
}
