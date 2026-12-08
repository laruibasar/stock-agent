package fmp

import decimal "github.com/alpacahq/alpacadecimal"

type IncomeStatement struct {
	Date            string          `json:"date"`
	EBIT            decimal.Decimal `json:"ebit"`
	EBITDA          decimal.Decimal `json:"ebitda"`
	EPS             decimal.Decimal `json:"eps"`
	InterestExp     decimal.Decimal `json:"interestExpense"`
	NetIncome       decimal.Decimal `json:"netIncome"`
	OperatingIncome decimal.Decimal `json:"operatingIncome"`
}

type BalanceStatement struct {
	Date                    string          `json:"date"`
	CashAndEquiv            decimal.Decimal `json:"cashAndCashEquivalents"`
	TotalAssets             decimal.Decimal `json:"totalAssets"`
	TotalDebt               decimal.Decimal `json:"totalDebt"`
	TotalLiabilities        decimal.Decimal `json:"totalLiabilities"`
	TotalStockholdersEquity decimal.Decimal `json:"totalStockholdersEquity"`
}

type CashFlowStatement struct {
	Date              string          `json:"date"`
	CapitalExp        decimal.Decimal `json:"capitalExpenditure"`
	FreeCashFlow      decimal.Decimal `json:"freeCashFlow"`
	Dividend          decimal.Decimal `json:"commonDividendsPaid"`
	OperatingCashFlow decimal.Decimal `json:"operatingCashFlow"`
}

type CompanyProfile struct {
	Ticker       string          `json:"symbol"`
	ISIN         string          `json:"isin"`
	MarketCap    decimal.Decimal `json:"marketCap"`
	Price        decimal.Decimal `json:"price"`
	LastDividend decimal.Decimal `json:"lastDividend"`
}

type ShareFloat struct {
	FloatShares       decimal.Decimal `json:"floatShares"`
	OutstandingShares decimal.Decimal `json:"outstandingShares"`
}
