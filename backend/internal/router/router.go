package router

import (
	"net/http"

	"stepabank/internal/handler"
	"stepabank/internal/middleware"
	"stepabank/internal/service"

	"github.com/gorilla/mux"
	"github.com/sirupsen/logrus"
)

func New(
	auth *service.AuthService,
	authH *handler.AuthHandler,
	accountH *handler.AccountHandler,
	cardH *handler.CardHandler,
	transferH *handler.TransferHandler,
	creditH *handler.CreditHandler,
	analyticsH *handler.AnalyticsHandler,
	log *logrus.Logger,
) *mux.Router {
	r := mux.NewRouter()
	r.Use(middleware.CORS)
	r.Use(middleware.LoggingMiddleware(log))

	r.HandleFunc("/health", health).Methods(http.MethodGet)
	r.HandleFunc("/register", authH.Register).Methods(http.MethodPost)
	r.HandleFunc("/login", authH.Login).Methods(http.MethodPost)

	protected := r.PathPrefix("/").Subrouter()
	protected.Use(middleware.AuthMiddleware(auth))

	protected.HandleFunc("/accounts", accountH.Create).Methods(http.MethodPost)
	protected.HandleFunc("/accounts", accountH.List).Methods(http.MethodGet)
	protected.HandleFunc("/accounts/{accountId}", accountH.Get).Methods(http.MethodGet)
	protected.HandleFunc("/accounts/{accountId}/deposit", accountH.Deposit).Methods(http.MethodPost)
	protected.HandleFunc("/accounts/{accountId}/withdraw", accountH.Withdraw).Methods(http.MethodPost)
	protected.HandleFunc("/accounts/{accountId}/transactions", accountH.Transactions).Methods(http.MethodGet)
	protected.HandleFunc("/accounts/{accountId}/predict", analyticsH.Predict).Methods(http.MethodGet)

	protected.HandleFunc("/cards", cardH.Create).Methods(http.MethodPost)
	protected.HandleFunc("/cards", cardH.List).Methods(http.MethodGet)
	protected.HandleFunc("/cards/{cardId}", cardH.Get).Methods(http.MethodGet)
	protected.HandleFunc("/cards/{cardId}/pay", cardH.Pay).Methods(http.MethodPost)

	protected.HandleFunc("/transfer", transferH.Transfer).Methods(http.MethodPost)

	protected.HandleFunc("/credits", creditH.Create).Methods(http.MethodPost)
	protected.HandleFunc("/credits", creditH.List).Methods(http.MethodGet)
	protected.HandleFunc("/credits/{creditId}/schedule", creditH.Schedule).Methods(http.MethodGet)

	protected.HandleFunc("/analytics", analyticsH.Get).Methods(http.MethodGet)

	return r
}

func health(w http.ResponseWriter, _ *http.Request) {
	handler.WriteJSON(w, http.StatusOK, map[string]string{"status": "ok"})
}
