package financial

import (
	"fmt"
	"strings"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

type ofxRow struct{ trnType, date, amount, fitID, memo string }

func parseOFXRows(t *testing.T, rows ...ofxRow) map[string]string {
	t.Helper()
	var file strings.Builder
	for _, row := range rows {
		fmt.Fprintf(&file, "<STMTTRN>\n<TRNTYPE>%s</TRNTYPE>\n<DTPOSTED>%s</DTPOSTED>\n<TRNAMT>%s</TRNAMT>\n<FITID>%s</FITID>\n<MEMO>%s</MEMO>\n</STMTTRN>\n",
			row.trnType, row.date, row.amount, row.fitID, row.memo)
	}
	transactions, err := NewOFXParser().ParseOFX([]byte(file.String()))
	require.NoError(t, err)
	memoByFITID := make(map[string]string, len(transactions))
	for _, tx := range transactions {
		memoByFITID[tx.FITID] = tx.Memo
	}
	require.Len(t, memoByFITID, len(transactions), "every transaction needs its own FITID")
	return memoByFITID
}

// Nubank gives a purchase, its IOF and its refund the same FITID. The import upserts by
// FITID, so without distinct ids the last row of the file overwrites the others.
func TestOFXParser_SeparatesTransactionsThatShareFITID(t *testing.T) {
	purchase := ofxRow{"DEBIT", "20261111", "-543.38", "id-1", "Openai *Chatgpt Subscr"}
	iof := ofxRow{"DEBIT", "20261111", "-19.01", "id-1", `IOF de "Openai *Chatgpt Subscr"`}
	refund := ofxRow{"CREDIT", "20261113", "543.38", "id-1", "Estorno de compra (Openai)"}
	want := map[string]string{"id-1": purchase.memo, "id-1#iof": iof.memo, "id-1#credit": refund.memo}

	assert.Equal(t, want, parseOFXRows(t, purchase, iof, refund))
	assert.Equal(t, want, parseOFXRows(t, refund, iof, purchase), "ids must not depend on file order")
}

func TestOFXParser_KeepsFITIDWhenItIsUnique(t *testing.T) {
	got := parseOFXRows(t,
		ofxRow{"CREDIT", "20261111", "13.14", "id-1", "IOF de volta de Sumup"},
		ofxRow{"DEBIT", "20261111", "-10.00", "id-2", "Padaria"},
	)

	assert.Equal(t, map[string]string{"id-1": "IOF de volta de Sumup", "id-2": "Padaria"}, got)
}

func TestOFXParser_CollapsesIdenticalRows(t *testing.T) {
	row := ofxRow{"DEBIT", "20261111", "-10.00", "id-1", "Padaria"}

	assert.Equal(t, map[string]string{"id-1": "Padaria"}, parseOFXRows(t, row, row))
}
