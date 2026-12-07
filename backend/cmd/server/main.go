package main

import (
	"database/sql"
	"log"
	"net/http"

	deliveryHttp "antrean-rs/internal/delivery/http"
	"antrean-rs/internal/repository"
	"antrean-rs/internal/usecase"

	_ "modernc.org/sqlite" // <-- PASTIKAN BARIS INI ADA
)

func main() {
	// Buka koneksi SQLite dengan mode WAL & timeout 5 detik
	db, err := sql.Open("sqlite", "./database.db?_pragma=journal_mode(WAL)&_pragma=busy_timeout(5000)&_pragma=foreign_keys(1)")
	if err != nil {
		log.Fatalf("Gagal terhubung ke database SQLite: %v", err)
	}
	defer db.Close()

	if err := db.Ping(); err != nil {
		log.Fatalf("Gagal mengakses database SQLite: %v", err)
	}

	// Inisialisasi Clean Architecture Layers
	repo := repository.NewSqliteQueueRepo(db)
	hub := deliveryHttp.NewHub()
	go hub.Run()

	uc := usecase.NewQueueUseCase(repo, hub)
	masterDataUC := usecase.NewMasterDataUseCase(repo)
	router := deliveryHttp.NewRouter(uc, masterDataUC, hub)

	log.Println("🚀 Backend Go Berjalan di port :8080 (SQLite WAL Mode Active)")
	if err := http.ListenAndServe(":8080", router); err != nil {
		log.Fatalf("Server berhenti: %v", err)
	}
}
