package handler



import (

	"net/http"



	"github.com/gorilla/mux"



	"stepabank/internal/models"

	"stepabank/internal/requestctx"

	"stepabank/internal/service"

)



type AccountHandler struct {

	accounts *service.AccountService

}



func NewAccountHandler(accounts *service.AccountService) *AccountHandler {

	return &AccountHandler{accounts: accounts}

}



func (h *AccountHandler) Create(w http.ResponseWriter, r *http.Request) {

	userID := requestctx.UserID(r.Context())

	var req models.CreateAccountRequest

	if err := DecodeJSON(r, &req); err != nil {

		WriteError(w, err)

		return

	}

	acc, err := h.accounts.Create(userID, &req)

	if err != nil {

		WriteError(w, err)

		return

	}

	WriteJSON(w, http.StatusCreated, acc)

}



func (h *AccountHandler) List(w http.ResponseWriter, r *http.Request) {

	userID := requestctx.UserID(r.Context())

	accounts, err := h.accounts.List(userID)

	if err != nil {

		WriteError(w, err)

		return

	}

	if accounts == nil {

		accounts = []models.Account{}

	}

	WriteJSON(w, http.StatusOK, accounts)

}



func (h *AccountHandler) Get(w http.ResponseWriter, r *http.Request) {

	userID := requestctx.UserID(r.Context())

	accountID := mux.Vars(r)["accountId"]

	acc, err := h.accounts.Get(userID, accountID)

	if err != nil {

		WriteError(w, err)

		return

	}

	WriteJSON(w, http.StatusOK, acc)

}



func (h *AccountHandler) Deposit(w http.ResponseWriter, r *http.Request) {

	userID := requestctx.UserID(r.Context())

	accountID := mux.Vars(r)["accountId"]

	var req models.DepositRequest

	if err := DecodeJSON(r, &req); err != nil {

		WriteError(w, err)

		return

	}

	acc, err := h.accounts.Deposit(userID, accountID, &req)

	if err != nil {

		WriteError(w, err)

		return

	}

	WriteJSON(w, http.StatusOK, acc)

}



func (h *AccountHandler) Withdraw(w http.ResponseWriter, r *http.Request) {

	userID := requestctx.UserID(r.Context())

	accountID := mux.Vars(r)["accountId"]

	var req models.WithdrawRequest

	if err := DecodeJSON(r, &req); err != nil {

		WriteError(w, err)

		return

	}

	acc, err := h.accounts.Withdraw(userID, accountID, &req)

	if err != nil {

		WriteError(w, err)

		return

	}

	WriteJSON(w, http.StatusOK, acc)

}



func (h *AccountHandler) Transactions(w http.ResponseWriter, r *http.Request) {

	userID := requestctx.UserID(r.Context())

	accountID := mux.Vars(r)["accountId"]

	txs, err := h.accounts.GetTransactions(userID, accountID)

	if err != nil {

		WriteError(w, err)

		return

	}

	if txs == nil {

		txs = []models.Transaction{}

	}

	WriteJSON(w, http.StatusOK, txs)

}

