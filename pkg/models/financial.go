// Package models contains the agent data models to use through different layers.
package models

import decimal "github.com/alpacahq/alpacadecimal"

type FinancialData struct {
	Ticker            string          `json:"ticker"`
	Price             decimal.Decimal `json:"price"`
	SharesOutstanding decimal.Decimal `json:"shares_outstanding"`

	// Financial data.
	FreeCashFlow    decimal.Decimal `json:"free_cash_flow"`
	NetIncome       decimal.Decimal `json:"net_income"`
	EBIT            decimal.Decimal `json:"ebit"`
	EBITDA          decimal.Decimal `json:"ebitda"`
	InterestExpense decimal.Decimal `json:"interest_expense"`
	EPS             decimal.Decimal `json:"eps"`
	Dividend        decimal.Decimal `json:"dividend"`

	// Balance data.
	TotalDebt       decimal.Decimal `json:"total_debt"`
	Cash            decimal.Decimal `json:"cash"`
	NetDebt         decimal.Decimal `json:"net_debt"`
	BVPS            decimal.Decimal `json:"bvps"`
	InvestedCapital decimal.Decimal `json:"invested_capital"`
}
