package handler

import (
	"encoding/json"
	"go-mifos-demo/internal/portfolio/savings/dto"
	"go-mifos-demo/internal/portfolio/savings/service"
	"net/http"
)

type Handler struct {
	service *service.Service
}

func NewHandler() *Handler {

	return &Handler{
		service: service.NewService(),
	}
}

func (h *Handler) CreateSavings(
	w http.ResponseWriter,
	r *http.Request,
) {

	var req dto.CreateSavingsRequest

	err := json.NewDecoder(r.Body).Decode(&req)
	if err != nil {
		http.Error(w, err.Error(), 400)
		return
	}

	response, err := h.service.CreateSavings(req)
	if err != nil {
		http.Error(w, err.Error(), 500)
		return
	}

	w.Header().Set(
		"Content-Type",
		"application/json",
	)

	w.Write(response)
}

func (h *Handler) GetAllSavings(
	w http.ResponseWriter,
	r *http.Request,
) {

	response, err := h.service.GetAllSavings()
	if err != nil {
		http.Error(w, err.Error(), 500)
		return
	}

	w.Header().Set(
		"Content-Type",
		"application/json",
	)

	w.Write(response)
}

func (h *Handler) GetSavingsByID(
	w http.ResponseWriter,
	r *http.Request,
) {

	id := r.PathValue("id")

	response, err := h.service.GetSavingsByID(id)
	if err != nil {
		http.Error(w, err.Error(), 500)
		return
	}

	w.Header().Set(
		"Content-Type",
		"application/json",
	)

	w.Write(response)
}
