package http

import (
	"context"
	"encoding/json"
	"net/http"
	"strconv"
	"time"

	"github.com/hajir-muhajir/customers-service-api/internal/domain"

	"github.com/gorilla/mux"
)

type CustomerService interface {
	Create(ctx context.Context, c *domain.Customer) (int64, error)
	GetByID(ctx context.Context, id int64) (*domain.Customer, error)
	List(ctx context.Context, q string, limit, offset int) ([]domain.Customer, int, error)
	Update(ctx context.Context, c *domain.Customer) error
	Delete(ctx context.Context, id int64) error
}

type CustomerHandler struct{ svc CustomerService }

func NewCustomerHandler(svc CustomerService) *CustomerHandler { return &CustomerHandler{svc: svc} }

type createCustomerRequest struct {
	NationalityID int64  `json:"nationality_id"`
	Name          string `json:"name"`
	DOB           string `json:"dob"` // YYYY-MM-DD
	PhoneNumber   string `json:"phone_number"`
	Email         string `json:"email"`
}

func (h *CustomerHandler) Create(w http.ResponseWriter, r *http.Request) {
	var req createCustomerRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		badRequest(w, "invalid json")
		return
	}
	dob, err := time.Parse("2006-01-02", req.DOB)
	if err != nil {
		badRequest(w, "invalid dob format, use YYYY-MM-DD")
		return
	}
	id, err := h.svc.Create(r.Context(), &domain.Customer{
		NationalityID: req.NationalityID,
		Name:          req.Name,
		DOB:           dob,
		PhoneNumber:   req.PhoneNumber,
		Email:         req.Email,
	})
	if err != nil {
		writeErr(w, err)
		return
	}
	writeJSON(w, http.StatusCreated, map[string]any{"id": id})
}

func (h *CustomerHandler) GetByID(w http.ResponseWriter, r *http.Request) {
	id, _ := strconv.ParseInt(mux.Vars(r)["id"], 10, 64)
	c, err := h.svc.GetByID(r.Context(), id)
	if err != nil {
		writeErr(w, err)
		return
	}
	writeJSON(w, http.StatusOK, c)
}

func (h *CustomerHandler) List(w http.ResponseWriter, r *http.Request) {
	q := r.URL.Query().Get("q")
	page := parseInt(r.URL.Query().Get("page"), 1)
	perPage := parseInt(r.URL.Query().Get("per_page"), 20)
	if perPage <= 0 || perPage > 1000 {
		perPage = 20
	}
	if page <= 0 {
		page = 1
	}
	limit := perPage
	offset := (page - 1) * perPage

	list, total, err := h.svc.List(r.Context(), q, limit, offset)
	if err != nil {
		writeErr(w, err)
		return
	}
	writeJSON(w, http.StatusOK, map[string]any{
		"data": list,
		"meta": map[string]any{
			"total":    total,
			"page":     page,
			"per_page": perPage,
		},
	})
}

func (h *CustomerHandler) Update(w http.ResponseWriter, r *http.Request) {
	id, _ := strconv.ParseInt(mux.Vars(r)["id"], 10, 64)
	var req createCustomerRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		badRequest(w, "invalid json")
		return
	}
	dob, err := time.Parse("2006-01-02", req.DOB)
	if err != nil {
		badRequest(w, "invalid dob format, use YYYY-MM-DD")
		return
	}
	if err := h.svc.Update(r.Context(), &domain.Customer{
		ID:            id,
		NationalityID: req.NationalityID,
		Name:          req.Name,
		DOB:           dob,
		PhoneNumber:   req.PhoneNumber,
		Email:         req.Email,
	}); err != nil {
		writeErr(w, err)
		return
	}
	writeJSON(w, http.StatusOK, map[string]string{"status": "updated"})
}

func (h *CustomerHandler) Delete(w http.ResponseWriter, r *http.Request) {
	id, _ := strconv.ParseInt(mux.Vars(r)["id"], 10, 64)
	if err := h.svc.Delete(r.Context(), id); err != nil {
		writeErr(w, err)
		return
	}
	w.WriteHeader(http.StatusNoContent)
}

func parseInt(s string, def int) int {
	if v, err := strconv.Atoi(s); err == nil {
		return v
	}
	return def
}