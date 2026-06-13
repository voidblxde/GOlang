package repository

import (
	"database/sql"
	"errors"

	"stepabank/internal/apperrors"
	"stepabank/internal/models"
)

type CardRepository struct {
	db *DB
}

func NewCardRepository(db *DB) *CardRepository {
	return &CardRepository{db: db}
}

func (r *CardRepository) Create(card *models.CardRecord) error {
	query := `INSERT INTO cards (user_id, account_id, encrypted_number, encrypted_expiry, cvv_hash, hmac_signature)
		VALUES ($1, $2, $3, $4, $5, $6) RETURNING id, created_at`
	return r.db.QueryRow(query,
		card.UserID, card.AccountID, card.EncryptedNumber, card.EncryptedExpiry,
		card.CVVHash, card.HMACSignature,
	).Scan(&card.ID, &card.CreatedAt)
}

func (r *CardRepository) GetByID(id string) (*models.CardRecord, error) {
	card := &models.CardRecord{}
	query := `SELECT id, user_id, account_id, encrypted_number, encrypted_expiry, cvv_hash, hmac_signature, created_at
		FROM cards WHERE id = $1`
	err := r.db.QueryRow(query, id).Scan(
		&card.ID, &card.UserID, &card.AccountID, &card.EncryptedNumber, &card.EncryptedExpiry,
		&card.CVVHash, &card.HMACSignature, &card.CreatedAt,
	)
	if errors.Is(err, sql.ErrNoRows) {
		return nil, apperrors.ErrNotFound
	}
	return card, err
}

func (r *CardRepository) GetByUserID(userID string) ([]models.Card, error) {
	query := `SELECT id, user_id, account_id, created_at FROM cards WHERE user_id = $1 ORDER BY created_at`
	rows, err := r.db.Query(query, userID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var cards []models.Card
	for rows.Next() {
		var c models.Card
		if err := rows.Scan(&c.ID, &c.UserID, &c.AccountID, &c.CreatedAt); err != nil {
			return nil, err
		}
		cards = append(cards, c)
	}
	return cards, rows.Err()
}
