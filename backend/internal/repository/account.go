package repository

import (
	"database/sql"
	"errors"
	"fmt"

	"stepabank/internal/apperrors"
	"stepabank/internal/models"
)

type AccountRepository struct {
	db *DB
}

func NewAccountRepository(db *DB) *AccountRepository {
	return &AccountRepository{db: db}
}

func (r *AccountRepository) Create(account *models.Account) error {
	query := `INSERT INTO accounts (user_id, balance, currency) VALUES ($1, $2, 'RUB')
		RETURNING id, created_at`
	err := r.db.QueryRow(query, account.UserID, account.Balance).
		Scan(&account.ID, &account.CreatedAt)
	return err
}

func (r *AccountRepository) GetByID(id string) (*models.Account, error) {
	acc := &models.Account{}
	query := `SELECT id, user_id, balance, currency, created_at FROM accounts WHERE id = $1`
	err := r.db.QueryRow(query, id).Scan(
		&acc.ID, &acc.UserID, &acc.Balance, &acc.Currency, &acc.CreatedAt,
	)
	if errors.Is(err, sql.ErrNoRows) {
		return nil, apperrors.ErrNotFound
	}
	if err != nil {
		return nil, err
	}
	return acc, nil
}

func (r *AccountRepository) GetByUserID(userID string) ([]models.Account, error) {
	query := `SELECT id, user_id, balance, currency, created_at FROM accounts WHERE user_id = $1 ORDER BY created_at`
	rows, err := r.db.Query(query, userID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var accounts []models.Account
	for rows.Next() {
		var a models.Account
		if err := rows.Scan(&a.ID, &a.UserID, &a.Balance, &a.Currency, &a.CreatedAt); err != nil {
			return nil, err
		}
		accounts = append(accounts, a)
	}
	return accounts, rows.Err()
}

func (r *AccountRepository) UpdateBalance(tx *sql.Tx, accountID string, delta float64) error {
	var execer interface {
		Exec(query string, args ...interface{}) (sql.Result, error)
	} = r.db
	if tx != nil {
		execer = tx
	}

	query := `UPDATE accounts SET balance = balance + $1 WHERE id = $2 AND balance + $1 >= 0`
	result, err := execer.Exec(query, delta, accountID)
	if err != nil {
		return err
	}
	rows, err := result.RowsAffected()
	if err != nil {
		return err
	}
	if rows == 0 {
		return apperrors.ErrInsufficient
	}
	return nil
}

func (r *AccountRepository) GetBalance(tx *sql.Tx, accountID string) (float64, error) {
	var queryer interface {
		QueryRow(query string, args ...interface{}) *sql.Row
	} = r.db
	if tx != nil {
		queryer = tx
	}

	var balance float64
	err := queryer.QueryRow(`SELECT balance FROM accounts WHERE id = $1`, accountID).Scan(&balance)
	if errors.Is(err, sql.ErrNoRows) {
		return 0, apperrors.ErrNotFound
	}
	return balance, err
}

func (r *AccountRepository) BeginTx() (*sql.Tx, error) {
	return r.db.Begin()
}

func (r *AccountRepository) LockAccount(tx *sql.Tx, accountID string) error {
	var id string
	err := tx.QueryRow(`SELECT id FROM accounts WHERE id = $1 FOR UPDATE`, accountID).Scan(&id)
	if errors.Is(err, sql.ErrNoRows) {
		return apperrors.ErrNotFound
	}
	return err
}

func (r *AccountRepository) CreateTransaction(tx *sql.Tx, t *models.Transaction) error {
	var execer interface {
		QueryRow(query string, args ...interface{}) *sql.Row
	} = r.db
	if tx != nil {
		execer = tx
	}

	query := `INSERT INTO transactions (account_id, type, amount, description, related_account)
		VALUES ($1, $2, $3, $4, $5) RETURNING id, created_at`
	err := execer.QueryRow(query, t.AccountID, t.Type, t.Amount, t.Description, t.RelatedAccount).
		Scan(&t.ID, &t.CreatedAt)
	if err != nil {
		return fmt.Errorf("create transaction: %w", err)
	}
	return nil
}

func (r *AccountRepository) GetTransactions(accountID string, limit int) ([]models.Transaction, error) {
	if limit <= 0 {
		limit = 100
	}
	query := `SELECT id, account_id, type, amount, description, related_account, created_at
		FROM transactions WHERE account_id = $1 ORDER BY created_at DESC LIMIT $2`
	rows, err := r.db.Query(query, accountID, limit)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var txs []models.Transaction
	for rows.Next() {
		var t models.Transaction
		var related sql.NullString
		if err := rows.Scan(&t.ID, &t.AccountID, &t.Type, &t.Amount, &t.Description, &related, &t.CreatedAt); err != nil {
			return nil, err
		}
		if related.Valid {
			t.RelatedAccount = &related.String
		}
		txs = append(txs, t)
	}
	return txs, rows.Err()
}

func (r *AccountRepository) GetMonthlyStats(accountID string, year, month int) (income, expenses float64, err error) {
	query := `
		SELECT
			COALESCE(SUM(CASE WHEN type IN ('deposit', 'transfer_in', 'credit_disbursement') THEN amount ELSE 0 END), 0),
			COALESCE(SUM(CASE WHEN type IN ('withdraw', 'transfer_out', 'card_payment', 'credit_payment', 'credit_penalty') THEN amount ELSE 0 END), 0)
		FROM transactions
		WHERE account_id = $1
		  AND EXTRACT(YEAR FROM created_at) = $2
		  AND EXTRACT(MONTH FROM created_at) = $3`
	err = r.db.QueryRow(query, accountID, year, month).Scan(&income, &expenses)
	return
}
