package http

import (
	"context"
	"net/http"

	"github.com/hajir-muhajir/customers-service-api/internal/domain"
)

type NationalityService interface {
	List(ctx context.Context) ([]domain.Nationality, error)
}

type NationalityHandler struct {
	svc NationalityService
}

func NewNationalityHandler(svc NationalityService) *NationalityHandler {
	return &NationalityHandler{svc: svc}
}

func (h *NationalityHandler) List(w http.ResponseWriter, r *http.Request) {
	items, err := h.svc.List(r.Context())
	if err != nil {
		writeErr(w, err)
		return
	}
	writeJSON(w, http.StatusOK, items)
}