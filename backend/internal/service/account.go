package service

import (
	"fmt"

	"stepabank/internal/apperrors"
	"stepabank/internal/models"
	"stepabank/internal/repository"
)

type AccountService struct {
	accounts *repository.AccountRepository
}

func NewAccountService(accounts *repository.AccountRepository) *AccountService {
	return &AccountService{accounts: accounts}
}

func (s *AccountService) Create(userID string, req *models.CreateAccountRequest) (*models.Account, error) {
	if err := req.Validate(); err != nil {
		return nil, fmt.Errorf("%w: %v", apperrors.ErrInvalidInput, err)
	}

	account := &models.Account{
		UserID:   userID,
		Balance:  req.InitialBalance,
		Currency: "RUB",
	}
	if err := s.accounts.Create(account); err != nil {
		return nil, err
	}

	if req.InitialBalance > 0 {
		tx := &models.Transaction{
			AccountID:   account.ID,
			Type:        models.TxTypeDeposit,
			Amount:      req.InitialBalance,
			Description: "Initial deposit",
		}
		_ = s.accounts.CreateTransaction(nil, tx)
	}

	return account, nil
}

func (s *AccountService) List(userID string) ([]models.Account, error) {
	return s.accounts.GetByUserID(userID)
}

func (s *AccountService) Get(userID, accountID string) (*models.Account, error) {
	acc, err := s.accounts.GetByID(accountID)
	if err != nil {
		return nil, err
	}
	if acc.UserID != userID {
		return nil, apperrors.ErrForbidden
	}
	return acc, nil
}

func (s *AccountService) Deposit(userID, accountID string, req *models.DepositRequest) (*models.Account, error) {
	if err := models.ValidateAmount(req.Amount); err != nil {
		return nil, fmt.Errorf("%w: %v", apperrors.ErrInvalidInput, err)
	}

	acc, err := s.Get(userID, accountID)
	if err != nil {
		return nil, err
	}

	tx, err := s.accounts.BeginTx()
	if err != nil {
		return nil, err
	}
	defer tx.Rollback()

	if err := s.accounts.LockAccount(tx, accountID); err != nil {
		return nil, err
	}
	if err := s.accounts.UpdateBalance(tx, accountID, req.Amount); err != nil {
		return nil, err
	}
	t := &models.Transaction{
		AccountID:   accountID,
		Type:        models.TxTypeDeposit,
		Amount:      req.Amount,
		Description: "Account deposit",
	}
	if err := s.accounts.CreateTransaction(tx, t); err != nil {
		return nil, err
	}
	if err := tx.Commit(); err != nil {
		return nil, err
	}

	acc.Balance += req.Amount
	return acc, nil
}

func (s *AccountService) Withdraw(userID, accountID string, req *models.WithdrawRequest) (*models.Account, error) {
	if err := models.ValidateAmount(req.Amount); err != nil {
		return nil, fmt.Errorf("%w: %v", apperrors.ErrInvalidInput, err)
	}

	acc, err := s.Get(userID, accountID)
	if err != nil {
		return nil, err
	}

	tx, err := s.accounts.BeginTx()
	if err != nil {
		return nil, err
	}
	defer tx.Rollback()

	if err := s.accounts.LockAccount(tx, accountID); err != nil {
		return nil, err
	}
	if err := s.accounts.UpdateBalance(tx, accountID, -req.Amount); err != nil {
		return nil, err
	}
	t := &models.Transaction{
		AccountID:   accountID,
		Type:        models.TxTypeWithdraw,
		Amount:      req.Amount,
		Description: "Account withdrawal",
	}
	if err := s.accounts.CreateTransaction(tx, t); err != nil {
		return nil, err
	}
	if err := tx.Commit(); err != nil {
		return nil, err
	}

	acc.Balance -= req.Amount
	return acc, nil
}

func (s *AccountService) GetTransactions(userID, accountID string) ([]models.Transaction, error) {
	if _, err := s.Get(userID, accountID); err != nil {
		return nil, err
	}
	return s.accounts.GetTransactions(accountID, 100)
}
