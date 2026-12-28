package routes

import (
	"encoding/json"
	"log"
	"net/http"

	"github.com/go-chi/chi/v5"
)

// NewRouter mendaftarkan semua route HTTP aplikasi.
func NewRouter() http.Handler {
	r := chi.NewRouter()

	// Route umum untuk mengecek apakah API hidup.
	r.Get("/health", healthHandler)

	// Route fitur dikelompokkan di bawah /api/v1.
	// Setelah handler tersedia, daftarkan route di dalam group ini, misalnya:
	// r.Route("/api/v1", func(r chi.Router) {
	//     r.Post("/auth/login", authHandler.Login)
	//     r.Get("/jobs", jobHandler.List)
	// })

	return r
}

func healthHandler(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusOK)

	if err := json.NewEncoder(w).Encode(map[string]string{"status": "ok"}); err != nil {
		log.Printf("gagal menulis respons health: %v", err)
	}
}
