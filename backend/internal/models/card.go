package models

import (
	"errors"
	"time"
)

type Card struct {
	ID        string    `json:"id"`
	UserID    string    `json:"user_id"`
	AccountID string    `json:"account_id"`
	CreatedAt time.Time `json:"created_at"`
}

type CardDetails struct {
	ID        string    `json:"id"`
	AccountID string    `json:"account_id"`
	Number    string    `json:"number"`
	Expiry    string    `json:"expiry"`
	CVV       string    `json:"cvv,omitempty"`
	CreatedAt time.Time `json:"created_at"`
}

type CreateCardRequest struct {
	AccountID string `json:"account_id"`
}

type CardPaymentRequest struct {
	Amount      float64 `json:"amount"`
	CVV         string  `json:"cvv"`
	Description string  `json:"description"`
}

func (r *CreateCardRequest) Validate() error {
	if r.AccountID == "" {
		return errors.New("account_id is required")
	}
	return nil
}

func (r *CardPaymentRequest) Validate() error {
	if err := ValidateAmount(r.Amount); err != nil {
		return err
	}
	if len(r.CVV) != 3 {
		return errors.New("cvv must be 3 digits")
	}
	return nil
}

type CardRecord struct {
	ID              string
	UserID          string
	AccountID       string
	EncryptedNumber string
	EncryptedExpiry string
	CVVHash         string
	HMACSignature   string
	CreatedAt       time.Time
}
