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

type FamilyService interface {
	Create(ctx context.Context, f *domain.FamilyMember) (int64, error)
	GetByID(ctx context.Context, id int64) (*domain.FamilyMember, error)
	ListByCustomer(ctx context.Context, customerID int64, limit, offset int) ([]domain.FamilyMember, int, error)
	Update(ctx context.Context, f *domain.FamilyMember) error
	Delete(ctx context.Context, id int64) error
}

type FamilyHandler struct{ svc FamilyService }

func NewFamilyHandler(svc FamilyService) *FamilyHandler { return &FamilyHandler{svc: svc} }

type familyRequest struct {
	Relation string `json:"relation"`
	Name     string `json:"name"`
	DOB      string `json:"dob"` // YYYY-MM-DD
}

func (h *FamilyHandler) Create(w http.ResponseWriter, r *http.Request) {
	cid, _ := strconv.ParseInt(mux.Vars(r)["customer_id"], 10, 64)
	var req familyRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		badRequest(w, "invalid json")
		return
	}
	dob, err := time.Parse("2006-01-02", req.DOB)
	if err != nil {
		badRequest(w, "invalid dob format, use YYYY-MM-DD")
		return
	}
	id, err := h.svc.Create(r.Context(), &domain.FamilyMember{
		CustomerID: cid,
		Relation:   req.Relation,
		Name:       req.Name,
		DOB:        dob,
	})
	if err != nil {
		writeErr(w, err)
		return
	}
	writeJSON(w, http.StatusCreated, map[string]any{"id": id})
}

func (h *FamilyHandler) GetByID(w http.ResponseWriter, r *http.Request) {
	id, _ := strconv.ParseInt(mux.Vars(r)["id"], 10, 64)
	f, err := h.svc.GetByID(r.Context(), id)
	if err != nil {
		writeErr(w, err)
		return
	}
	writeJSON(w, http.StatusOK, f)
}

func (h *FamilyHandler) ListByCustomer(w http.ResponseWriter, r *http.Request) {
	cid, _ := strconv.ParseInt(mux.Vars(r)["customer_id"], 10, 64)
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

	list, total, err := h.svc.ListByCustomer(r.Context(), cid, limit, offset)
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

func (h *FamilyHandler) Update(w http.ResponseWriter, r *http.Request) {
	id, _ := strconv.ParseInt(mux.Vars(r)["id"], 10, 64)
	var req familyRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		badRequest(w, "invalid json")
		return
	}
	dob, err := time.Parse("2006-01-02", req.DOB)
	if err != nil {
		badRequest(w, "invalid dob format, use YYYY-MM-DD")
		return
	}
	if err := h.svc.Update(r.Context(), &domain.FamilyMember{
		ID:       id,
		Relation: req.Relation,
		Name:     req.Name,
		DOB:      dob,
	}); err != nil {
		writeErr(w, err)
		return
	}
	writeJSON(w, http.StatusOK, map[string]string{"status": "updated"})
}

func (h *FamilyHandler) Delete(w http.ResponseWriter, r *http.Request) {
	id, _ := strconv.ParseInt(mux.Vars(r)["id"], 10, 64)
	if err := h.svc.Delete(r.Context(), id); err != nil {
		writeErr(w, err)
		return
	}
	w.WriteHeader(http.StatusNoContent)
}