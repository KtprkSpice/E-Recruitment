package main

import (
	"erec/m/cmd/api/config"
	"erec/m/internal/migration"
	"erec/m/internal/routes"
	"log"
	"net/http"
)

func main() {
	db, err := config.ConnectDB()
	if err != nil {
		log.Fatalf("gagal membuka koneksi database: %v", err)
	}
	defer func() {
		if err := db.Close(); err != nil {
			log.Printf("gagal menutup koneksi database: %v", err)
		}
	}()

	if err := db.Ping(); err != nil {
		log.Fatalf("database tidak bisa dihubungi: %v", err)
	}

	if err := migration.Apply(db); err != nil {
		log.Fatalf("gagal menjalankan migration: %v", err)
	}

	const address = ":8080"
	log.Printf("API berjalan di %s", address)
	if err := http.ListenAndServe(address, routes.NewRouter(db)); err != nil {
		log.Fatalf("server berhenti: %v", err)
	}
}
