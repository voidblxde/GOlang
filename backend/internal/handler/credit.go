package handler

import (
	"net/http"
	"strconv"

	"github.com/gorilla/mux"

	"stepabank/internal/requestctx"
	"stepabank/internal/models"
	"stepabank/internal/service"
)

type CreditHandler struct {
	credits *service.CreditService
}

func NewCreditHandler(credits *service.CreditService) *CreditHandler {
	return &CreditHandler{credits: credits}
}

func (h *CreditHandler) Create(w http.ResponseWriter, r *http.Request) {
	userID := requestctx.UserID(r.Context())
	var req models.CreateCreditRequest
	if err := DecodeJSON(r, &req); err != nil {
		WriteError(w, err)
		return
	}
	credit, err := h.credits.Create(r.Context(), userID, &req)
	if err != nil {
		WriteError(w, err)
		return
	}
	WriteJSON(w, http.StatusCreated, credit)
}

func (h *CreditHandler) List(w http.ResponseWriter, r *http.Request) {
	userID := requestctx.UserID(r.Context())
	credits, err := h.credits.List(userID)
	if err != nil {
		WriteError(w, err)
		return
	}
	if credits == nil {
		credits = []models.Credit{}
	}
	WriteJSON(w, http.StatusOK, credits)
}

func (h *CreditHandler) Schedule(w http.ResponseWriter, r *http.Request) {
	userID := requestctx.UserID(r.Context())
	creditID := mux.Vars(r)["creditId"]
	schedule, err := h.credits.GetSchedule(userID, creditID)
	if err != nil {
		WriteError(w, err)
		return
	}
	if schedule == nil {
		schedule = []models.PaymentSchedule{}
	}
	WriteJSON(w, http.StatusOK, schedule)
}

type AnalyticsHandler struct {
	analytics *service.AnalyticsService
}

func NewAnalyticsHandler(analytics *service.AnalyticsService) *AnalyticsHandler {
	return &AnalyticsHandler{analytics: analytics}
}

func (h *AnalyticsHandler) Get(w http.ResponseWriter, r *http.Request) {
	userID := requestctx.UserID(r.Context())
	data, err := h.analytics.GetAnalytics(userID)
	if err != nil {
		WriteError(w, err)
		return
	}
	WriteJSON(w, http.StatusOK, data)
}

func (h *AnalyticsHandler) Predict(w http.ResponseWriter, r *http.Request) {
	userID := requestctx.UserID(r.Context())
	accountID := mux.Vars(r)["accountId"]

	daysStr := r.URL.Query().Get("days")
	days := 30
	if daysStr != "" {
		var err error
		days, err = strconv.Atoi(daysStr)
		if err != nil {
			WriteError(w, err)
			return
		}
	}

	prediction, err := h.analytics.PredictBalance(userID, accountID, days)
	if err != nil {
		WriteError(w, err)
		return
	}
	WriteJSON(w, http.StatusOK, prediction)
}
