package service

import (
	"fmt"

	"stepabank/internal/apperrors"
	"stepabank/internal/crypto"
	"stepabank/internal/models"
	"stepabank/internal/repository"
)

type CardService struct {
	cards      *repository.CardRepository
	accounts   *repository.AccountRepository
	users      *repository.UserRepository
	encryptor  *crypto.PGPEncryptor
	hmacSecret []byte
	email      *EmailService
}

func NewCardService(
	cards *repository.CardRepository,
	accounts *repository.AccountRepository,
	users *repository.UserRepository,
	encryptor *crypto.PGPEncryptor,
	hmacSecret string,
	email *EmailService,
) *CardService {
	return &CardService{
		cards:      cards,
		accounts:   accounts,
		users:      users,
		encryptor:  encryptor,
		hmacSecret: []byte(hmacSecret),
		email:      email,
	}
}

func (s *CardService) Create(userID string, req *models.CreateCardRequest) (*models.CardDetails, error) {
	if err := req.Validate(); err != nil {
		return nil, fmt.Errorf("%w: %v", apperrors.ErrInvalidInput, err)
	}

	acc, err := s.accounts.GetByID(req.AccountID)
	if err != nil {
		return nil, err
	}
	if acc.UserID != userID {
		return nil, apperrors.ErrForbidden
	}

	number, err := crypto.GenerateCardNumber()
	if err != nil {
		return nil, err
	}
	if !crypto.ValidateLuhn(number) {
		return nil, fmt.Errorf("generated invalid card number")
	}

	expiry := crypto.GenerateExpiry()
	cvv, err := crypto.GenerateCVV()
	if err != nil {
		return nil, err
	}

	encNumber, err := s.encryptor.Encrypt(number)
	if err != nil {
		return nil, fmt.Errorf("encrypt card number: %w", err)
	}
	encExpiry, err := s.encryptor.Encrypt(expiry)
	if err != nil {
		return nil, fmt.Errorf("encrypt card expiry: %w", err)
	}

	cvvHash, err := models.HashCVV(cvv)
	if err != nil {
		return nil, err
	}

	hmacSig := crypto.ComputeHMAC(crypto.CardHMACPayload(number, expiry), s.hmacSecret)

	record := &models.CardRecord{
		UserID:          userID,
		AccountID:       req.AccountID,
		EncryptedNumber: encNumber,
		EncryptedExpiry: encExpiry,
		CVVHash:         cvvHash,
		HMACSignature:   hmacSig,
	}
	if err := s.cards.Create(record); err != nil {
		return nil, err
	}

	return &models.CardDetails{
		ID:        record.ID,
		AccountID: record.AccountID,
		Number:    number,
		Expiry:    expiry,
		CVV:       cvv,
		CreatedAt: record.CreatedAt,
	}, nil
}

func (s *CardService) List(userID string) ([]models.Card, error) {
	return s.cards.GetByUserID(userID)
}

func (s *CardService) GetDetails(userID, cardID string) (*models.CardDetails, error) {
	record, err := s.cards.GetByID(cardID)
	if err != nil {
		return nil, err
	}
	if record.UserID != userID {
		return nil, apperrors.ErrForbidden
	}

	number, expiry, err := s.decryptAndVerify(record)
	if err != nil {
		return nil, err
	}

	return &models.CardDetails{
		ID:        record.ID,
		AccountID: record.AccountID,
		Number:    crypto.MaskCardNumber(number),
		Expiry:    expiry,
		CreatedAt: record.CreatedAt,
	}, nil
}

func (s *CardService) Pay(userID, cardID string, req *models.CardPaymentRequest) error {
	if err := req.Validate(); err != nil {
		return fmt.Errorf("%w: %v", apperrors.ErrInvalidInput, err)
	}

	record, err := s.cards.GetByID(cardID)
	if err != nil {
		return err
	}
	if record.UserID != userID {
		return apperrors.ErrForbidden
	}

	if err := models.CheckCVV(record.CVVHash, req.CVV); err != nil {
		return apperrors.ErrUnauthorized
	}

	if _, _, err := s.decryptAndVerify(record); err != nil {
		return err
	}

	tx, err := s.accounts.BeginTx()
	if err != nil {
		return err
	}
	defer tx.Rollback()

	if err := s.accounts.LockAccount(tx, record.AccountID); err != nil {
		return err
	}
	if err := s.accounts.UpdateBalance(tx, record.AccountID, -req.Amount); err != nil {
		return err
	}

	desc := req.Description
	if desc == "" {
		desc = "Card payment"
	}
	t := &models.Transaction{
		AccountID:   record.AccountID,
		Type:        models.TxTypeCardPayment,
		Amount:      req.Amount,
		Description: desc,
	}
	if err := s.accounts.CreateTransaction(tx, t); err != nil {
		return err
	}
	if err := tx.Commit(); err != nil {
		return err
	}

	user, err := s.users.GetByID(userID)
	if err == nil {
		_ = s.email.SendPaymentEmail(user.Email, req.Amount)
	}

	return nil
}

func (s *CardService) decryptAndVerify(record *models.CardRecord) (number, expiry string, err error) {
	number, err = s.encryptor.Decrypt(record.EncryptedNumber)
	if err != nil {
		return "", "", fmt.Errorf("decrypt card number: %w", err)
	}
	expiry, err = s.encryptor.Decrypt(record.EncryptedExpiry)
	if err != nil {
		return "", "", fmt.Errorf("decrypt card expiry: %w", err)
	}
	if !crypto.VerifyHMAC(crypto.CardHMACPayload(number, expiry), record.HMACSignature, s.hmacSecret) {
		return "", "", fmt.Errorf("%w: card data integrity check failed", apperrors.ErrForbidden)
	}
	return number, expiry, nil
}
