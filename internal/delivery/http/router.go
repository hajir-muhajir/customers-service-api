package http

import (
	"net/http"

	"github.com/gorilla/mux"
)

func NewRouter(custUC CustomerService, famUC FamilyService, natUC NationalityService, apiKey string) *mux.Router {
	r := mux.NewRouter()

	// Health Check
	r.HandleFunc("/healthz", func(w http.ResponseWriter, _ *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(http.StatusOK)
		_, _ = w.Write([]byte(`{"status":"ok"}`))
	}).Methods(http.MethodGet)

	// API v1 (with API key)
	api := r.PathPrefix("/api/v1").Subrouter()
	api.Use(func(next http.Handler) http.Handler { return ApiKeyMiddleware(apiKey, next) })

	// Customers
	ch := NewCustomerHandler(custUC)
	api.HandleFunc("/customers", ch.Create).Methods(http.MethodPost)
	api.HandleFunc("/customers", ch.List).Methods(http.MethodGet)
	api.HandleFunc("/customers/{id:[0-9]+}", ch.GetByID).Methods(http.MethodGet)
	api.HandleFunc("/customers/{id:[0-9]+}", ch.Update).Methods(http.MethodPut)
	api.HandleFunc("/customers/{id:[0-9]+}", ch.Delete).Methods(http.MethodDelete)

	// Family (per customer)
	fh := NewFamilyHandler(famUC)
	api.HandleFunc("/customers/{customer_id:[0-9]+}/families", fh.Create).Methods(http.MethodPost)
	api.HandleFunc("/customers/{customer_id:[0-9]+}/families", fh.ListByCustomer).Methods(http.MethodGet)
	api.HandleFunc("/customers/{customer_id:[0-9]+}/families/{id:[0-9]+}", fh.GetByID).Methods(http.MethodGet)
	api.HandleFunc("/customers/{customer_id:[0-9]+}/families/{id:[0-9]+}", fh.Update).Methods(http.MethodPut)
	api.HandleFunc("/customers/{customer_id:[0-9]+}/families/{id:[0-9]+}", fh.Delete).Methods(http.MethodDelete)

	// Nationality
	nh := NewNationalityHandler(natUC)
    api.HandleFunc("/nationalities", nh.List).Methods(http.MethodGet)

	return r
}