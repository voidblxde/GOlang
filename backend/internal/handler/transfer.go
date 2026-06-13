package handler

import (
	"net/http"

	"stepabank/internal/requestctx"
	"stepabank/internal/models"
	"stepabank/internal/service"
)

type TransferHandler struct {
	transfers *service.TransferService
}

func NewTransferHandler(transfers *service.TransferService) *TransferHandler {
	return &TransferHandler{transfers: transfers}
}

func (h *TransferHandler) Transfer(w http.ResponseWriter, r *http.Request) {
	userID := requestctx.UserID(r.Context())
	var req models.TransferRequest
	if err := DecodeJSON(r, &req); err != nil {
		WriteError(w, err)
		return
	}
	if err := h.transfers.Transfer(userID, &req); err != nil {
		WriteError(w, err)
		return
	}
	WriteJSON(w, http.StatusOK, map[string]string{"status": "ok"})
}
