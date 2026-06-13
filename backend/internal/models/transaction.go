package models

import (
	"errors"
	"time"
)

const (
	TxTypeDeposit            = "deposit"
	TxTypeWithdraw           = "withdraw"
	TxTypeTransferOut        = "transfer_out"
	TxTypeTransferIn         = "transfer_in"
	TxTypeCardPayment        = "card_payment"
	TxTypeCreditDisbursement = "credit_disbursement"
	TxTypeCreditPayment      = "credit_payment"
	TxTypeCreditPenalty      = "credit_penalty"
)

type Transaction struct {
	ID             string    `json:"id"`
	AccountID      string    `json:"account_id"`
	Type           string    `json:"type"`
	Amount         float64   `json:"amount"`
	Description    string    `json:"description,omitempty"`
	RelatedAccount *string   `json:"related_account,omitempty"`
	CreatedAt      time.Time `json:"created_at"`
}

type TransferRequest struct {
	FromAccountID string  `json:"from_account_id"`
	ToAccountID   string  `json:"to_account_id"`
	Amount        float64 `json:"amount"`
	Description   string  `json:"description"`
}

func (r *TransferRequest) Validate() error {
	if r.FromAccountID == "" || r.ToAccountID == "" {
		return errors.New("from_account_id and to_account_id are required")
	}
	if r.FromAccountID == r.ToAccountID {
		return errors.New("cannot transfer to the same account")
	}
	return ValidateAmount(r.Amount)
}
