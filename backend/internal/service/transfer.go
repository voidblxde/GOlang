package service

import (
	"fmt"

	"stepabank/internal/apperrors"
	"stepabank/internal/models"
	"stepabank/internal/repository"
)

type TransferService struct {
	accounts *repository.AccountRepository
}

func NewTransferService(accounts *repository.AccountRepository) *TransferService {
	return &TransferService{accounts: accounts}
}

func (s *TransferService) Transfer(userID string, req *models.TransferRequest) error {
	if err := req.Validate(); err != nil {
		return fmt.Errorf("%w: %v", apperrors.ErrInvalidInput, err)
	}

	from, err := s.accounts.GetByID(req.FromAccountID)
	if err != nil {
		return err
	}
	if from.UserID != userID {
		return apperrors.ErrForbidden
	}

	if _, err := s.accounts.GetByID(req.ToAccountID); err != nil {
		return err
	}

	tx, err := s.accounts.BeginTx()
	if err != nil {
		return err
	}
	defer tx.Rollback()

	if err := s.accounts.LockAccount(tx, req.FromAccountID); err != nil {
		return err
	}
	if err := s.accounts.LockAccount(tx, req.ToAccountID); err != nil {
		return err
	}

	if err := s.accounts.UpdateBalance(tx, req.FromAccountID, -req.Amount); err != nil {
		return err
	}
	if err := s.accounts.UpdateBalance(tx, req.ToAccountID, req.Amount); err != nil {
		return err
	}

	desc := req.Description
	if desc == "" {
		desc = "Transfer"
	}

	toID := req.ToAccountID
	fromTx := &models.Transaction{
		AccountID:      req.FromAccountID,
		Type:           models.TxTypeTransferOut,
		Amount:         req.Amount,
		Description:    desc + " (outgoing)",
		RelatedAccount: &toID,
	}
	if err := s.accounts.CreateTransaction(tx, fromTx); err != nil {
		return err
	}

	fromID := req.FromAccountID
	toTx := &models.Transaction{
		AccountID:      req.ToAccountID,
		Type:           models.TxTypeTransferIn,
		Amount:         req.Amount,
		Description:    desc + " (incoming)",
		RelatedAccount: &fromID,
	}
	if err := s.accounts.CreateTransaction(tx, toTx); err != nil {
		return err
	}

	return tx.Commit()
}
