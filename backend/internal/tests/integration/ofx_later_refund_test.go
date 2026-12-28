package integration

import (
	"context"
	"fmt"

	"github.com/catrutech/celeiro/internal/application/financial"
	"github.com/shopspring/decimal"
)

// Nubank repeats the FITID of a purchase in a refund that comes in a later bill.
func (test *FinancialTestSuite) TestImportOFX_KeepsPurchaseWhenItsRefundComesInALaterBill() {
	ctx := context.Background()
	auth := test.CreateUserAndAuthenticate("refund@example.com", "Refund User", "Refund Org")
	svc := financial.New(test.financialRepo, test.System, test.Logger, test.DB, nil)
	account, err := svc.CreateAccount(ctx, financial.CreateAccountInput{
		UserID: auth.GetUserID(), OrganizationID: auth.GetOrganizationID(), Name: "Card",
		AccountType: "checking", Currency: "BRL", Balance: decimal.Zero,
	})
	test.Require().NoError(err)
	importRow := func(kind, date, amount, fitID, memo string) {
		ofx := fmt.Sprintf(`<OFX><BANKTRANLIST><STMTTRN>
<TRNTYPE>%s</TRNTYPE>
<DTPOSTED>%s000000[-3:BRT]</DTPOSTED>
<TRNAMT>%s</TRNAMT>
<FITID>%s</FITID>
<MEMO>%s</MEMO>
</STMTTRN></BANKTRANLIST></OFX>`, kind, date, amount, fitID, memo)
		_, err := svc.ImportTransactionsFromOFX(ctx, financial.ImportOFXInput{
			UserID: auth.GetUserID(), OrganizationID: auth.GetOrganizationID(), AccountID: account.AccountID, OFXData: []byte(ofx),
		})
		test.Require().NoError(err)
	}

	importRow("DEBIT", "20261030", "-149.90", "purchase", "Google One")
	importRow("DEBIT", "20261118", "-50.00", "payment", "Pagamento de fatura")
	// The later files are imported twice because Nubank exports the same bill many times.
	for range 2 {
		importRow("CREDIT", "20261209", "133.06", "purchase", "Crédito de Google One")
		importRow("CREDIT", "20261118", "50.00", "payment", "Pagamento recebido")
	}

	var rows []struct {
		Amount string `db:"amount"`
		Type   string `db:"transaction_type"`
		Date   string `db:"date"`
	}
	err = test.DB.Query(ctx, &rows, `
		SELECT amount::text, transaction_type, to_char(transaction_date, 'YYYY-MM-DD') AS date
		FROM transactions WHERE account_id = $1 ORDER BY transaction_date`, account.AccountID)
	test.Require().NoError(err)
	test.Require().Len(rows, 3)
	test.Equal("2026-10-30", rows[0].Date)
	test.Equal("149.90", rows[0].Amount)
	test.Equal("debit", rows[1].Type, "both sides of a bill payment stay in one row")
	test.Equal("2026-12-09", rows[2].Date)
	test.Equal("credit", rows[2].Type)
	test.Equal("133.06", rows[2].Amount)
}
