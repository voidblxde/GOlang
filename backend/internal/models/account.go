package models

import (
	"errors"
	"time"
)

type Account struct {
	ID        string    `json:"id"`
	UserID    string    `json:"user_id"`
	Balance   float64   `json:"balance"`
	Currency  string    `json:"currency"`
	CreatedAt time.Time `json:"created_at"`
}

type CreateAccountRequest struct {
	InitialBalance float64 `json:"initial_balance"`
}

func (r *CreateAccountRequest) Validate() error {
	if r.InitialBalance < 0 {
		return errors.New("initial balance cannot be negative")
	}
	return nil
}

type DepositRequest struct {
	Amount float64 `json:"amount"`
}

type WithdrawRequest struct {
	Amount float64 `json:"amount"`
}

func ValidateAmount(amount float64) error {
	if amount <= 0 {
		return errors.New("amount must be positive")
	}
	return nil
}
