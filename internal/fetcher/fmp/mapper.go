package fmp

import (
	decimal "github.com/alpacahq/alpacadecimal"

	"git.sr.ht/~laruibasar/stock-agent/pkg/models"
)

const quarters = 4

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
		NetDebt:         balance[0].TotalDebt.Sub(balance[0].CashAndEquiv),
		BVPS:            bvps,
		InvestedCapital: balance[0].TotalStockholdersEquity.Add(balance[0].TotalDebt).Sub(balance[0].CashAndEquiv),
		Dividend:        profile[0].LastDividend,
	}

	for i := range quarters {
		data.FreeCashFlow = data.FreeCashFlow.Add(cash[i].FreeCashFlow)
		data.NetIncome = data.NetIncome.Add(income[i].NetIncome)
		data.EBIT = data.EBIT.Add(income[i].EBIT)
		data.EBITDA = data.EBITDA.Add(income[i].EBITDA)
		data.InterestExpense = data.InterestExpense.Add(income[i].InterestExp)
		data.EPS = data.EPS.Add(income[i].EPS)
	}

	return data
}

func calcBookValuePerShare(equity, shares, assets, liabilities decimal.Decimal) decimal.Decimal {
	if equity.IsZero() {
		equity = assets.Sub(liabilities)
	}

	var bvps decimal.Decimal
	if shares.GreaterThan(decimal.NewFromInt(0)) {
		bvps = equity.Div(shares)
	}

	return bvps
}
