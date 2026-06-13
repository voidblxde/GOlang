package models

import (
	"errors"
	"time"
)

const (
	CreditStatusActive    = "active"
	CreditStatusClosed    = "closed"
	CreditStatusDefaulted = "defaulted"

	PaymentStatusPending = "pending"
	PaymentStatusPaid    = "paid"
	PaymentStatusOverdue = "overdue"
)

type Credit struct {
	ID             string    `json:"id"`
	UserID         string    `json:"user_id"`
	AccountID      string    `json:"account_id"`
	Principal      float64   `json:"principal"`
	InterestRate   float64   `json:"interest_rate"`
	TermMonths     int       `json:"term_months"`
	MonthlyPayment float64   `json:"monthly_payment"`
	Remaining      float64   `json:"remaining"`
	Status         string    `json:"status"`
	CreatedAt      time.Time `json:"created_at"`
}

type PaymentSchedule struct {
	ID       string     `json:"id"`
	CreditID string     `json:"credit_id"`
	DueDate  time.Time  `json:"due_date"`
	Amount   float64    `json:"amount"`
	Penalty  float64    `json:"penalty"`
	Status   string     `json:"status"`
	PaidAt   *time.Time `json:"paid_at,omitempty"`
}

type CreateCreditRequest struct {
	AccountID  string  `json:"account_id"`
	Principal  float64 `json:"principal"`
	TermMonths int     `json:"term_months"`
}

func (r *CreateCreditRequest) Validate() error {
	if r.AccountID == "" {
		return errors.New("account_id is required")
	}
	if r.Principal <= 0 {
		return errors.New("principal must be positive")
	}
	if r.TermMonths <= 0 || r.TermMonths > 360 {
		return errors.New("term_months must be between 1 and 360")
	}
	return nil
}

type AnalyticsResponse struct {
	MonthlyIncome        float64 `json:"monthly_income"`
	MonthlyExpenses      float64 `json:"monthly_expenses"`
	CreditLoad           float64 `json:"credit_load"`
	ActiveCredits        int     `json:"active_credits"`
	TotalCreditRemaining float64 `json:"total_credit_remaining"`
	CentralBankRate      float64 `json:"central_bank_rate"`
	EffectiveCreditRate  float64 `json:"effective_credit_rate"`
}

type BalancePrediction struct {
	AccountID   string              `json:"account_id"`
	Days        int                 `json:"days"`
	Predictions []DailyBalancePoint `json:"predictions"`
}

type DailyBalancePoint struct {
	Date    time.Time `json:"date"`
	Balance float64   `json:"balance"`
}
