package api

import (
	"github.com/go-chi/chi/v5"
	"github.com/go-chi/chi/v5/middleware"
	"github.com/go-chi/cors"
)

func NewRouter(handler *Handler, analyticsHandler *AnalyticsHandler) *chi.Mux {
	r := chi.NewRouter()

	// Middleware
	r.Use(middleware.Logger)
	r.Use(middleware.Recoverer)
	r.Use(middleware.RequestID)
	r.Use(middleware.RealIP)

	// CORS configuration
	r.Use(cors.Handler(cors.Options{
		AllowedOrigins:   []string{"http://localhost:5173", "http://localhost:3000"},
		AllowedMethods:   []string{"GET", "POST", "PUT", "DELETE", "OPTIONS"},
		AllowedHeaders:   []string{"Accept", "Authorization", "Content-Type", "X-CSRF-Token"},
		ExposedHeaders:   []string{"Link"},
		AllowCredentials: true,
		MaxAge:           300,
	}))

	// Routes
	r.Get("/health", handler.Health)

	r.Route("/api", func(r chi.Router) {
		// Transaction routes
		r.Route("/transactions", func(r chi.Router) {
			r.Get("/", handler.GetTransactions)
			r.Post("/", handler.CreateTransaction)
			r.Get("/{id}", handler.GetTransaction)
			r.Delete("/{id}", handler.DeleteTransaction)
		})

		// Analytics routes
		r.Route("/analytics", func(r chi.Router) {
			r.Get("/summary", analyticsHandler.GetSummary)
			r.Get("/monthly-spending", analyticsHandler.GetMonthlySpending)
			r.Get("/top-products", analyticsHandler.GetTopProducts)
			r.Get("/category-spending", analyticsHandler.GetCategorySpending)
			r.Get("/store-stats", analyticsHandler.GetStoreStats)
			r.Get("/daily-spending", analyticsHandler.GetDailySpending)
			r.Get("/expensive-items", analyticsHandler.GetExpensiveItems)
		})
	})

	return r
}
