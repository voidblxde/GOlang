package service

import (
	"context"
	"fmt"
	"math"
	"time"

	"github.com/sirupsen/logrus"

	"stepabank/internal/apperrors"
	"stepabank/internal/models"
	"stepabank/internal/repository"
)

type CreditService struct {
	credits  *repository.CreditRepository
	accounts *repository.AccountRepository
	users    *repository.UserRepository
	cbr      *CBRService
	email    *EmailService
	log      *logrus.Logger
}

func NewCreditService(
	credits *repository.CreditRepository,
	accounts *repository.AccountRepository,
	users *repository.UserRepository,
	cbr *CBRService,
	email *EmailService,
	log *logrus.Logger,
) *CreditService {
	return &CreditService{
		credits:  credits,
		accounts: accounts,
		users:    users,
		cbr:      cbr,
		email:    email,
		log:      log,
	}
}

func (s *CreditService) Create(ctx context.Context, userID string, req *models.CreateCreditRequest) (*models.Credit, error) {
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

	rate, err := s.cbr.GetKeyRate(ctx)
	if err != nil {
		s.log.WithError(err).Warn("CBR rate fetch failed, using fallback 20%")
		rate = 20
	}

	monthlyRate := rate / 100 / 12
	monthlyPayment := calcAnnuityPayment(req.Principal, monthlyRate, req.TermMonths)

	credit := &models.Credit{
		UserID:         userID,
		AccountID:      req.AccountID,
		Principal:      req.Principal,
		InterestRate:   rate,
		TermMonths:     req.TermMonths,
		MonthlyPayment: monthlyPayment,
		Remaining:      req.Principal,
		Status:         models.CreditStatusActive,
	}

	tx, err := s.accounts.BeginTx()
	if err != nil {
		return nil, err
	}
	defer tx.Rollback()

	if err := s.credits.Create(tx, credit); err != nil {
		return nil, err
	}

	if err := s.accounts.UpdateBalance(tx, req.AccountID, req.Principal); err != nil {
		return nil, err
	}
	t := &models.Transaction{
		AccountID:   req.AccountID,
		Type:        models.TxTypeCreditDisbursement,
		Amount:      req.Principal,
		Description: "Credit disbursement",
	}
	if err := s.accounts.CreateTransaction(tx, t); err != nil {
		return nil, err
	}

	now := time.Now()
	for i := 1; i <= req.TermMonths; i++ {
		schedule := &models.PaymentSchedule{
			CreditID: credit.ID,
			DueDate:  now.AddDate(0, i, 0),
			Amount:   monthlyPayment,
			Status:   models.PaymentStatusPending,
		}
		if err := s.credits.CreateSchedule(tx, schedule); err != nil {
			return nil, err
		}
	}

	if err := tx.Commit(); err != nil {
		return nil, err
	}

	return credit, nil
}

func calcAnnuityPayment(principal, monthlyRate float64, months int) float64 {
	if monthlyRate == 0 {
		return principal / float64(months)
	}
	pow := math.Pow(1+monthlyRate, float64(months))
	return principal * (monthlyRate * pow) / (pow - 1)
}

func (s *CreditService) GetSchedule(userID, creditID string) ([]models.PaymentSchedule, error) {
	credit, err := s.credits.GetByID(creditID)
	if err != nil {
		return nil, err
	}
	if credit.UserID != userID {
		return nil, apperrors.ErrForbidden
	}
	return s.credits.GetSchedule(creditID)
}

func (s *CreditService) List(userID string) ([]models.Credit, error) {
	return s.credits.GetByUserID(userID)
}

func (s *CreditService) ProcessDuePayments() {
	now := time.Now()
	payments, err := s.credits.GetDuePayments(now)
	if err != nil {
		s.log.WithError(err).Error("fetch due payments")
		return
	}

	for _, payment := range payments {
		s.processPayment(payment)
	}
}

func (s *CreditService) ProcessOverduePayments() {
	now := time.Now()
	payments, err := s.credits.GetOverduePayments(now)
	if err != nil {
		s.log.WithError(err).Error("fetch overdue payments")
		return
	}

	for _, payment := range payments {
		penalty := payment.Amount * 0.10
		newAmount := payment.Amount + penalty
		if err := s.credits.MarkPaymentOverdue(payment.ID, penalty); err != nil {
			s.log.WithError(err).Error("mark overdue")
			continue
		}
		payment.Amount = newAmount
		payment.Penalty = penalty
		payment.Status = models.PaymentStatusOverdue
		s.processPayment(payment)
	}
}

func (s *CreditService) processPayment(payment models.PaymentSchedule) {
	credit, err := s.credits.GetByID(payment.CreditID)
	if err != nil {
		s.log.WithError(err).Error("get credit")
		return
	}

	totalDue := payment.Amount + payment.Penalty

	tx, err := s.accounts.BeginTx()
	if err != nil {
		s.log.WithError(err).Error("begin tx")
		return
	}
	defer tx.Rollback()

	if err := s.accounts.LockAccount(tx, credit.AccountID); err != nil {
		s.log.WithError(err).Error("lock account")
		return
	}

	balance, err := s.accounts.GetBalance(tx, credit.AccountID)
	if err != nil {
		s.log.WithError(err).Error("get balance")
		return
	}

	if balance < totalDue {
		if payment.Status != models.PaymentStatusOverdue {
			penalty := payment.Amount * 0.10
			_ = s.credits.MarkPaymentOverdue(payment.ID, penalty)
			s.log.Infof("Insufficient funds for credit payment %s, penalty applied", payment.ID)
		}
		return
	}

	if err := s.accounts.UpdateBalance(tx, credit.AccountID, -totalDue); err != nil {
		s.log.WithError(err).Error("deduct payment")
		return
	}

	t := &models.Transaction{
		AccountID:   credit.AccountID,
		Type:        models.TxTypeCreditPayment,
		Amount:      totalDue,
		Description: fmt.Sprintf("Credit payment (credit %s)", credit.ID),
	}
	if err := s.accounts.CreateTransaction(tx, t); err != nil {
		s.log.WithError(err).Error("create tx")
		return
	}

	if err := s.credits.MarkPaymentPaid(tx, payment.ID, payment.Penalty); err != nil {
		s.log.WithError(err).Error("mark paid")
		return
	}
	if err := s.credits.UpdateRemaining(tx, credit.ID, payment.Amount); err != nil {
		s.log.WithError(err).Error("update remaining")
		return
	}

	if err := tx.Commit(); err != nil {
		s.log.WithError(err).Error("commit")
		return
	}

	user, err := s.users.GetByID(credit.UserID)
	if err == nil {
		_ = s.email.SendCreditPaymentEmail(user.Email, payment.Amount, payment.Penalty)
	}

	s.log.Infof("Processed credit payment %s for credit %s", payment.ID, credit.ID)
}
