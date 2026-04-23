package handler

import (
	"encoding/json"
	"log"
	"net/http"
	"subscription-service/internal/model"
	"subscription-service/internal/service"

	"github.com/gorilla/mux"
)

type SubscriptionHandler struct {
	service *service.SubscriptionService
}

func NewSubscriptionHandler(service *service.SubscriptionService) *SubscriptionHandler {
	return &SubscriptionHandler{service: service}
}

// CreateSubscription godoc
// @Summary Create a new subscription
// @Tags subscriptions
// @Accept json
// @Produce json
// @Param request body model.SubscriptionRequest true "Subscription data"
// @Success 201 {object} model.Subscription
// @Failure 400 {object} map[string]string
// @Router /subscriptions [post]
func (h *SubscriptionHandler) CreateSubscription(w http.ResponseWriter, r *http.Request) {
	var req model.SubscriptionRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		log.Printf("CreateSubscription: invalid body: %v", err)
		http.Error(w, "Invalid request body", http.StatusBadRequest)
		return
	}

	sub, err := h.service.Create(&req)
	if err != nil {
		log.Printf("CreateSubscription: service error: %v", err)
		http.Error(w, err.Error(), http.StatusBadRequest)
		return
	}

	log.Printf("CreateSubscription: created subscription id=%s", sub.ID)
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusCreated)
	json.NewEncoder(w).Encode(sub)
}

// GetSubscription godoc
// @Summary Get a subscription by ID
// @Tags subscriptions
// @Produce json
// @Param id path string true "Subscription ID"
// @Success 200 {object} model.Subscription
// @Failure 404 {object} map[string]string
// @Router /subscriptions/{id} [get]
func (h *SubscriptionHandler) GetSubscription(w http.ResponseWriter, r *http.Request) {
	vars := mux.Vars(r)
	id := vars["id"]
	sub, err := h.service.GetByID(id)
	if err != nil {
		log.Printf("GetSubscription: id=%s not found", id)
		http.Error(w, "Subscription not found", http.StatusNotFound)
		return
	}
	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(sub)
}

// GetAllSubscriptions godoc
// @Summary List subscriptions with optional filters
// @Tags subscriptions
// @Produce json
// @Param user_id query string false "User ID filter"
// @Param service_name query string false "Service name filter"
// @Success 200 {array} model.Subscription
// @Router /subscriptions [get]
func (h *SubscriptionHandler) GetAllSubscriptions(w http.ResponseWriter, r *http.Request) {
	userID := r.URL.Query().Get("user_id")
	serviceName := r.URL.Query().Get("service_name")
	subs, err := h.service.GetAll(userID, serviceName)
	if err != nil {
		log.Printf("GetAllSubscriptions error: %v", err)
		http.Error(w, "Failed to fetch subscriptions", http.StatusInternalServerError)
		return
	}
	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(subs)
}

// UpdateSubscription godoc
// @Summary Update a subscription
// @Tags subscriptions
// @Accept json
// @Produce json
// @Param id path string true "Subscription ID"
// @Param request body model.SubscriptionRequest true "Updated data"
// @Success 200 {object} model.Subscription
// @Failure 400 {object} map[string]string
// @Router /subscriptions/{id} [put]
func (h *SubscriptionHandler) UpdateSubscription(w http.ResponseWriter, r *http.Request) {
	vars := mux.Vars(r)
	id := vars["id"]
	var req model.SubscriptionRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		log.Printf("UpdateSubscription: invalid body: %v", err)
		http.Error(w, "Invalid request body", http.StatusBadRequest)
		return
	}

	sub, err := h.service.Update(id, &req)
	if err != nil {
		log.Printf("UpdateSubscription: id=%s error: %v", id, err)
		http.Error(w, err.Error(), http.StatusBadRequest)
		return
	}
	log.Printf("UpdateSubscription: updated id=%s", id)
	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(sub)
}

// DeleteSubscription godoc
// @Summary Delete a subscription
// @Tags subscriptions
// @Produce json
// @Param id path string true "Subscription ID"
// @Success 204 "No Content"
// @Failure 400 {object} map[string]string
// @Router /subscriptions/{id} [delete]
func (h *SubscriptionHandler) DeleteSubscription(w http.ResponseWriter, r *http.Request) {
	vars := mux.Vars(r)
	id := vars["id"]
	if err := h.service.Delete(id); err != nil {
		log.Printf("DeleteSubscription: id=%s error: %v", id, err)
		http.Error(w, err.Error(), http.StatusBadRequest)
		return
	}
	log.Printf("DeleteSubscription: deleted id=%s", id)
	w.WriteHeader(http.StatusNoContent)
}

// GetTotalSum godoc
// @Summary Get total sum of subscriptions in a period with filters
// @Tags subscriptions
// @Produce json
// @Param start_date query string true "Start date MM-YYYY"
// @Param end_date query string true "End date MM-YYYY"
// @Param user_id query string false "User ID filter"
// @Param service_name query string false "Service name filter"
// @Success 200 {object} model.TotalResponse
// @Failure 400 {object} map[string]string
// @Router /subscriptions/total [get]
func (h *SubscriptionHandler) GetTotalSum(w http.ResponseWriter, r *http.Request) {
	startDate := r.URL.Query().Get("start_date")
	endDate := r.URL.Query().Get("end_date")
	userID := r.URL.Query().Get("user_id")
	serviceName := r.URL.Query().Get("service_name")

	if startDate == "" || endDate == "" {
		log.Printf("GetTotalSum: missing start_date or end_date")
		http.Error(w, "start_date and end_date are required", http.StatusBadRequest)
		return
	}

	total, err := h.service.GetTotalSum(userID, serviceName, startDate, endDate)
	if err != nil {
		log.Printf("GetTotalSum error: %v", err)
		http.Error(w, err.Error(), http.StatusBadRequest)
		return
	}

	log.Printf("GetTotalSum: total=%d for period %s-%s", total, startDate, endDate)
	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(model.TotalResponse{Total: total})
}
