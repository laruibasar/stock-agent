package fmp

import "git.sr.ht/~laruibasar/stock-agent/pkg/models"

// Map maps the data received from financial modelling prep into the internal agent model.
func Map(
	income []IncomeStatement,
	balance []BalanceStatement,
	cash []CashFlowStatement,
	profile []CompanyProfile,
	shares []ShareFloat,
) *models.FinancialData {
	bvps := calcBookValuePerShare(
		balance[0].TotalStockholdersEquity,
		shares[0].OutstandingShares,
		balance[0].TotalAssets,
		balance[0].TotalLiabilities,
	)

	data := &models.FinancialData{
		Ticker:            profile[0].Ticker,
		Price:             profile[0].Price,
		SharesOutstanding: shares[0].OutstandingShares,
		// Balance data.
		TotalDebt:       balance[0].TotalDebt,
		Cash:            balance[0].CashAndEquiv,
		NetDebt:         balance[0].TotalDebt - balance[0].CashAndEquiv,
		BVPS:            bvps,
		InvestedCapital: balance[0].TotalStockholdersEquity + balance[0].TotalDebt - balance[0].CashAndEquiv,
	}

	for i := range calls {
		data.FreeCashFlow += cash[i].FreeCashFlow
		data.NetIncome += income[i].NetIncome
		data.EBIT += income[i].EBIT
		data.EBITDA += income[i].EBITDA
		data.InterestExpense += income[i].InterestExp
		data.EPS += income[i].EPS
		data.Dividend += cash[i].Dividend / shares[0].OutstandingShares
	}

	return data
}

func calcBookValuePerShare(equity, shares, assets, liabilities float64) float64 {
	if equity == 0 {
		equity = assets - liabilities
	}

	var bvps float64
	if shares > 0 {
		bvps = equity / shares
	}

	return bvps
}
