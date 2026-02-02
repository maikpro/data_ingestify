package api

import (
	"net/http"
	"strconv"

	"github.com/maik.proba/data_ingestify/backend/internal/domain/repositories"
)

type AnalyticsHandler struct {
	analyticsRepo repositories.AnalyticsRepository
}

func NewAnalyticsHandler(analyticsRepo repositories.AnalyticsRepository) *AnalyticsHandler {
	return &AnalyticsHandler{
		analyticsRepo: analyticsRepo,
	}
}

// GetSummary returns overall analytics summary
func (h *AnalyticsHandler) GetSummary(w http.ResponseWriter, r *http.Request) {
	summary, err := h.analyticsRepo.GetAnalyticsSummary(r.Context())
	if err != nil {
		respondError(w, http.StatusInternalServerError, "Failed to fetch analytics summary")
		return
	}

	respondJSON(w, http.StatusOK, summary)
}

// GetMonthlySpending returns monthly spending data
func (h *AnalyticsHandler) GetMonthlySpending(w http.ResponseWriter, r *http.Request) {
	limit, _ := strconv.Atoi(r.URL.Query().Get("limit"))
	if limit <= 0 || limit > 24 {
		limit = 12
	}

	data, err := h.analyticsRepo.GetMonthlySpending(r.Context(), limit)
	if err != nil {
		respondError(w, http.StatusInternalServerError, "Failed to fetch monthly spending")
		return
	}

	respondJSON(w, http.StatusOK, data)
}

// GetTopProducts returns most purchased products
func (h *AnalyticsHandler) GetTopProducts(w http.ResponseWriter, r *http.Request) {
	limit, _ := strconv.Atoi(r.URL.Query().Get("limit"))
	if limit <= 0 || limit > 100 {
		limit = 20
	}

	data, err := h.analyticsRepo.GetProductStats(r.Context(), limit)
	if err != nil {
		respondError(w, http.StatusInternalServerError, "Failed to fetch product stats")
		return
	}

	respondJSON(w, http.StatusOK, data)
}

// GetCategorySpending returns spending by category
func (h *AnalyticsHandler) GetCategorySpending(w http.ResponseWriter, r *http.Request) {
	data, err := h.analyticsRepo.GetCategorySpending(r.Context())
	if err != nil {
		respondError(w, http.StatusInternalServerError, "Failed to fetch category spending")
		return
	}

	respondJSON(w, http.StatusOK, data)
}

// GetStoreStats returns store statistics
func (h *AnalyticsHandler) GetStoreStats(w http.ResponseWriter, r *http.Request) {
	data, err := h.analyticsRepo.GetStoreStats(r.Context())
	if err != nil {
		respondError(w, http.StatusInternalServerError, "Failed to fetch store stats")
		return
	}

	respondJSON(w, http.StatusOK, data)
}

// GetDailySpending returns daily spending data
func (h *AnalyticsHandler) GetDailySpending(w http.ResponseWriter, r *http.Request) {
	limit, _ := strconv.Atoi(r.URL.Query().Get("limit"))
	if limit <= 0 || limit > 365 {
		limit = 30
	}

	data, err := h.analyticsRepo.GetDailySpending(r.Context(), limit)
	if err != nil {
		respondError(w, http.StatusInternalServerError, "Failed to fetch daily spending")
		return
	}

	respondJSON(w, http.StatusOK, data)
}

// GetExpensiveItems returns most expensive purchases
func (h *AnalyticsHandler) GetExpensiveItems(w http.ResponseWriter, r *http.Request) {
	limit, _ := strconv.Atoi(r.URL.Query().Get("limit"))
	if limit <= 0 || limit > 100 {
		limit = 20
	}

	data, err := h.analyticsRepo.GetExpensiveItems(r.Context(), limit)
	if err != nil {
		respondError(w, http.StatusInternalServerError, "Failed to fetch expensive items")
		return
	}

	respondJSON(w, http.StatusOK, data)
}
