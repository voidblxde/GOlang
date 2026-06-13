package service

import (
	"context"
	"fmt"
	"time"

	"stepabank/internal/apperrors"
	"stepabank/internal/models"
	"stepabank/internal/repository"
)

const maxPredictionDays = 365

type AnalyticsService struct {
	accounts *repository.AccountRepository
	credits  *repository.CreditRepository
	cbr      *CBRService
}

func NewAnalyticsService(accounts *repository.AccountRepository, credits *repository.CreditRepository, cbr *CBRService) *AnalyticsService {
	return &AnalyticsService{accounts: accounts, credits: credits, cbr: cbr}
}

func (s *AnalyticsService) GetAnalytics(userID string) (*models.AnalyticsResponse, error) {
	accounts, err := s.accounts.GetByUserID(userID)
	if err != nil {
		return nil, err
	}

	now := time.Now()
	var totalIncome, totalExpenses float64

	for _, acc := range accounts {
		income, expenses, err := s.accounts.GetMonthlyStats(acc.ID, now.Year(), int(now.Month()))
		if err != nil {
			return nil, err
		}
		totalIncome += income
		totalExpenses += expenses
	}

	credits, err := s.credits.GetByUserID(userID)
	if err != nil {
		return nil, err
	}

	var activeCredits int
	var totalRemaining float64
	var creditLoad float64

	for _, c := range credits {
		if c.Status == models.CreditStatusActive {
			activeCredits++
			totalRemaining += c.Remaining
			creditLoad += c.MonthlyPayment
		}
	}

	return &models.AnalyticsResponse{
		MonthlyIncome:        totalIncome,
		MonthlyExpenses:      totalExpenses,
		CreditLoad:           creditLoad,
		ActiveCredits:        activeCredits,
		TotalCreditRemaining: totalRemaining,
		CentralBankRate:      s.cbrMarginBase(),
		EffectiveCreditRate:  s.cbrMarginEffective(),
	}, nil
}

func (s *AnalyticsService) cbrMarginBase() float64 {
	rate, err := s.cbr.GetKeyRate(context.Background())
	if err != nil {
		return 0
	}
	return rate - s.cbr.Margin
}

func (s *AnalyticsService) cbrMarginEffective() float64 {
	rate, err := s.cbr.GetKeyRate(context.Background())
	if err != nil {
		return 0
	}
	return rate
}

func (s *AnalyticsService) PredictBalance(userID, accountID string, days int) (*models.BalancePrediction, error) {
	if days <= 0 || days > maxPredictionDays {
		return nil, fmt.Errorf("%w: days must be between 1 and %d", apperrors.ErrInvalidInput, maxPredictionDays)
	}

	acc, err := s.accounts.GetByID(accountID)
	if err != nil {
		return nil, err
	}
	if acc.UserID != userID {
		return nil, apperrors.ErrForbidden
	}

	now := time.Now()
	until := now.AddDate(0, 0, days)

	upcoming, err := s.credits.GetUpcomingPayments(accountID, until)
	if err != nil {
		return nil, err
	}

	paymentsByDate := make(map[string]float64)
	for _, p := range upcoming {
		key := p.DueDate.Format("2006-01-02")
		paymentsByDate[key] += p.Amount + p.Penalty
	}

	balance := acc.Balance
	var predictions []models.DailyBalancePoint

	for d := 0; d <= days; d++ {
		date := now.AddDate(0, 0, d)
		key := date.Format("2006-01-02")
		if deduction, ok := paymentsByDate[key]; ok {
			balance -= deduction
			if balance < 0 {
				balance = 0
			}
		}
		predictions = append(predictions, models.DailyBalancePoint{
			Date:    date,
			Balance: balance,
		})
	}

	return &models.BalancePrediction{
		AccountID:   accountID,
		Days:        days,
		Predictions: predictions,
	}, nil
}
