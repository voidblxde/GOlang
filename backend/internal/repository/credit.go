package repository

import (
	"database/sql"
	"errors"
	"time"

	"stepabank/internal/apperrors"
	"stepabank/internal/models"
)

type CreditRepository struct {
	db *DB
}

func NewCreditRepository(db *DB) *CreditRepository {
	return &CreditRepository{db: db}
}

func (r *CreditRepository) Create(tx *sql.Tx, credit *models.Credit) error {
	query := `INSERT INTO credits (user_id, account_id, principal, interest_rate, term_months, monthly_payment, remaining, status)
		VALUES ($1, $2, $3, $4, $5, $6, $7, $8) RETURNING id, created_at`
	var err error
	if tx != nil {
		err = tx.QueryRow(query, credit.UserID, credit.AccountID, credit.Principal, credit.InterestRate,
			credit.TermMonths, credit.MonthlyPayment, credit.Remaining, credit.Status).
			Scan(&credit.ID, &credit.CreatedAt)
	} else {
		err = r.db.QueryRow(query, credit.UserID, credit.AccountID, credit.Principal, credit.InterestRate,
			credit.TermMonths, credit.MonthlyPayment, credit.Remaining, credit.Status).
			Scan(&credit.ID, &credit.CreatedAt)
	}
	return err
}

func (r *CreditRepository) CreateSchedule(tx *sql.Tx, schedule *models.PaymentSchedule) error {
	query := `INSERT INTO payment_schedules (credit_id, due_date, amount, penalty, status)
		VALUES ($1, $2, $3, $4, $5) RETURNING id`
	var err error
	if tx != nil {
		err = tx.QueryRow(query, schedule.CreditID, schedule.DueDate, schedule.Amount, schedule.Penalty, schedule.Status).
			Scan(&schedule.ID)
	} else {
		err = r.db.QueryRow(query, schedule.CreditID, schedule.DueDate, schedule.Amount, schedule.Penalty, schedule.Status).
			Scan(&schedule.ID)
	}
	return err
}

func (r *CreditRepository) GetByID(id string) (*models.Credit, error) {
	c := &models.Credit{}
	query := `SELECT id, user_id, account_id, principal, interest_rate, term_months, monthly_payment, remaining, status, created_at
		FROM credits WHERE id = $1`
	err := r.db.QueryRow(query, id).Scan(
		&c.ID, &c.UserID, &c.AccountID, &c.Principal, &c.InterestRate, &c.TermMonths,
		&c.MonthlyPayment, &c.Remaining, &c.Status, &c.CreatedAt,
	)
	if errors.Is(err, sql.ErrNoRows) {
		return nil, apperrors.ErrNotFound
	}
	return c, err
}

func (r *CreditRepository) GetByUserID(userID string) ([]models.Credit, error) {
	query := `SELECT id, user_id, account_id, principal, interest_rate, term_months, monthly_payment, remaining, status, created_at
		FROM credits WHERE user_id = $1 ORDER BY created_at`
	rows, err := r.db.Query(query, userID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var credits []models.Credit
	for rows.Next() {
		var c models.Credit
		if err := rows.Scan(&c.ID, &c.UserID, &c.AccountID, &c.Principal, &c.InterestRate, &c.TermMonths,
			&c.MonthlyPayment, &c.Remaining, &c.Status, &c.CreatedAt); err != nil {
			return nil, err
		}
		credits = append(credits, c)
	}
	return credits, rows.Err()
}

func (r *CreditRepository) GetSchedule(creditID string) ([]models.PaymentSchedule, error) {
	query := `SELECT id, credit_id, due_date, amount, penalty, status, paid_at
		FROM payment_schedules WHERE credit_id = $1 ORDER BY due_date`
	rows, err := r.db.Query(query, creditID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var schedules []models.PaymentSchedule
	for rows.Next() {
		var s models.PaymentSchedule
		var paidAt sql.NullTime
		if err := rows.Scan(&s.ID, &s.CreditID, &s.DueDate, &s.Amount, &s.Penalty, &s.Status, &paidAt); err != nil {
			return nil, err
		}
		if paidAt.Valid {
			s.PaidAt = &paidAt.Time
		}
		schedules = append(schedules, s)
	}
	return schedules, rows.Err()
}

func (r *CreditRepository) GetOverduePayments(before time.Time) ([]models.PaymentSchedule, error) {
	query := `SELECT ps.id, ps.credit_id, ps.due_date, ps.amount, ps.penalty, ps.status, ps.paid_at
		FROM payment_schedules ps
		JOIN credits c ON c.id = ps.credit_id
		WHERE ps.status = 'pending' AND ps.due_date < $1 AND c.status = 'active'
		ORDER BY ps.due_date`
	rows, err := r.db.Query(query, before)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	return scanSchedules(rows)
}

func (r *CreditRepository) GetDuePayments(before time.Time) ([]models.PaymentSchedule, error) {
	query := `SELECT ps.id, ps.credit_id, ps.due_date, ps.amount, ps.penalty, ps.status, ps.paid_at
		FROM payment_schedules ps
		JOIN credits c ON c.id = ps.credit_id
		WHERE ps.status IN ('pending', 'overdue') AND ps.due_date <= $1 AND c.status = 'active'
		ORDER BY ps.due_date`
	rows, err := r.db.Query(query, before)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	return scanSchedules(rows)
}

func scanSchedules(rows *sql.Rows) ([]models.PaymentSchedule, error) {
	var schedules []models.PaymentSchedule
	for rows.Next() {
		var s models.PaymentSchedule
		var paidAt sql.NullTime
		if err := rows.Scan(&s.ID, &s.CreditID, &s.DueDate, &s.Amount, &s.Penalty, &s.Status, &paidAt); err != nil {
			return nil, err
		}
		if paidAt.Valid {
			s.PaidAt = &paidAt.Time
		}
		schedules = append(schedules, s)
	}
	return schedules, rows.Err()
}

func (r *CreditRepository) MarkPaymentPaid(tx *sql.Tx, paymentID string, penalty float64) error {
	query := `UPDATE payment_schedules SET status = 'paid', penalty = $2, paid_at = NOW() WHERE id = $1`
	var err error
	if tx != nil {
		_, err = tx.Exec(query, paymentID, penalty)
	} else {
		_, err = r.db.Exec(query, paymentID, penalty)
	}
	return err
}

func (r *CreditRepository) MarkPaymentOverdue(paymentID string, penalty float64) error {
	_, err := r.db.Exec(`UPDATE payment_schedules SET status = 'overdue', penalty = $2 WHERE id = $1`, paymentID, penalty)
	return err
}

func (r *CreditRepository) UpdateRemaining(tx *sql.Tx, creditID string, paid float64) error {
	query := `UPDATE credits SET remaining = GREATEST(remaining - $1, 0),
		status = CASE WHEN remaining - $1 <= 0 THEN 'closed'::credit_status ELSE status END
		WHERE id = $2`
	var err error
	if tx != nil {
		_, err = tx.Exec(query, paid, creditID)
	} else {
		_, err = r.db.Exec(query, paid, creditID)
	}
	return err
}

func (r *CreditRepository) GetUpcomingPayments(accountID string, until time.Time) ([]models.PaymentSchedule, error) {
	query := `SELECT ps.id, ps.credit_id, ps.due_date, ps.amount, ps.penalty, ps.status, ps.paid_at
		FROM payment_schedules ps
		JOIN credits c ON c.id = ps.credit_id
		WHERE c.account_id = $1 AND ps.status IN ('pending', 'overdue') AND ps.due_date <= $2
		ORDER BY ps.due_date`
	rows, err := r.db.Query(query, accountID, until)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	return scanSchedules(rows)
}
