package fmp

type IncomeStatement struct {
	Date            string  `json:"date"`
	EBIT            float64 `json:"ebit"`
	EBITDA          float64 `json:"ebitda"`
	EPS             float64 `json:"eps"`
	InterestExp     float64 `json:"interestExpense"`
	NetIncome       float64 `json:"netIncome"`
	OperatingIncome float64 `json:"operatingIncome"`
}

type BalanceStatement struct {
	Date                    string  `json:"date"`
	CashAndEquiv            float64 `json:"cashAndCashEquivalents"`
	TotalAssets             float64 `json:"totalAssets"`
	TotalDebt               float64 `json:"totalDebt"`
	TotalLiabilities        float64 `json:"totalLiabilities"`
	TotalStockholdersEquity float64 `json:"totalStockholdersEquity"`
}

type CashFlowStatement struct {
	Date              string  `json:"date"`
	CapitalExp        float64 `json:"capitalExpenditure"`
	FreeCashFlow      float64 `json:"freeCashFlow"`
	Dividend          float64 `json:"commonDividendsPaid"`
	OperatingCashFlow float64 `json:"operatingCashFlow"`
}

type CompanyProfile struct {
	Ticker       string  `json:"symbol"`
	ISIN         string  `json:"isin"`
	MarketCap    float64 `json:"marketCap"`
	Price        float64 `json:"price"`
	LastDividend float64 `json:"lastDividend"`
}

type ShareFloat struct {
	FloatShares       float64 `json:"floatShares"`
	OutstandingShares float64 `json:"outstandingShares"`
}
