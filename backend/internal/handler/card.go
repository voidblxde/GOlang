package handler

import (
	"net/http"

	"github.com/gorilla/mux"

	"stepabank/internal/requestctx"
	"stepabank/internal/models"
	"stepabank/internal/service"
)

type CardHandler struct {
	cards *service.CardService
}

func NewCardHandler(cards *service.CardService) *CardHandler {
	return &CardHandler{cards: cards}
}

func (h *CardHandler) Create(w http.ResponseWriter, r *http.Request) {
	userID := requestctx.UserID(r.Context())
	var req models.CreateCardRequest
	if err := DecodeJSON(r, &req); err != nil {
		WriteError(w, err)
		return
	}
	card, err := h.cards.Create(userID, &req)
	if err != nil {
		WriteError(w, err)
		return
	}
	WriteJSON(w, http.StatusCreated, card)
}

func (h *CardHandler) List(w http.ResponseWriter, r *http.Request) {
	userID := requestctx.UserID(r.Context())
	cards, err := h.cards.List(userID)
	if err != nil {
		WriteError(w, err)
		return
	}
	if cards == nil {
		cards = []models.Card{}
	}
	WriteJSON(w, http.StatusOK, cards)
}

func (h *CardHandler) Get(w http.ResponseWriter, r *http.Request) {
	userID := requestctx.UserID(r.Context())
	cardID := mux.Vars(r)["cardId"]
	card, err := h.cards.GetDetails(userID, cardID)
	if err != nil {
		WriteError(w, err)
		return
	}
	WriteJSON(w, http.StatusOK, card)
}

func (h *CardHandler) Pay(w http.ResponseWriter, r *http.Request) {
	userID := requestctx.UserID(r.Context())
	cardID := mux.Vars(r)["cardId"]
	var req models.CardPaymentRequest
	if err := DecodeJSON(r, &req); err != nil {
		WriteError(w, err)
		return
	}
	if err := h.cards.Pay(userID, cardID, &req); err != nil {
		WriteError(w, err)
		return
	}
	WriteJSON(w, http.StatusOK, map[string]string{"status": "ok"})
}
