// Package models contains the agent data models to use through different layers.
package models

type FinancialData struct {
	Ticker            string  `json:"ticker"`
	Price             float64 `json:"price"`
	SharesOutstanding float64 `json:"shares_outstanding"`

	// Financial data.
	FreeCashFlow    float64 `json:"free_cash_flow"`
	NetIncome       float64 `json:"net_income"`
	EBIT            float64 `json:"ebit"`
	EBITDA          float64 `json:"ebitda"`
	InterestExpense float64 `json:"interest_expense"`
	EPS             float64 `json:"eps"`
	Dividend        float64 `json:"dividend"`

	// Balance data.
	TotalDebt       float64 `json:"total_debt"`
	Cash            float64 `json:"cash"`
	NetDebt         float64 `json:"net_debt"`
	BVPS            float64 `json:"bvps"`
	InvestedCapital float64 `json:"invested_capital"`
}
