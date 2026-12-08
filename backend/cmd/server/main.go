package main

import (
	"database/sql"
	"log"
	"net/http"
	"os"
	"path/filepath"
	"time"

	deliveryHttp "antrean-rs/internal/delivery/http"
	"antrean-rs/internal/repository"
	"antrean-rs/internal/usecase"

	_ "modernc.org/sqlite" // <-- PASTIKAN BARIS INI ADA
)

func main() {
	// Buka koneksi SQLite dengan mode WAL & timeout 5 detik
	db, err := sql.Open("sqlite", "./database.db?_pragma=journal_mode(WAL)&_pragma=synchronous(NORMAL)&_pragma=busy_timeout(5000)&_pragma=foreign_keys(1)")
	if err != nil {
		log.Fatalf("Gagal terhubung ke database SQLite: %v", err)
	}
	defer db.Close()
	db.SetMaxOpenConns(1)

	if err := db.Ping(); err != nil {
		log.Fatalf("Gagal mengakses database SQLite: %v", err)
	}

	// Inisialisasi Clean Architecture Layers
	repo := repository.NewSqliteQueueRepo(db)
	hub := deliveryHttp.NewHub()
	go hub.Run()

	uc := usecase.NewQueueUseCase(repo, hub)
	masterDataUC := usecase.NewMasterDataUseCase(repo)
	distDir := resolveFrontendDist()
	router := deliveryHttp.NewRouterWithFrontend(uc, masterDataUC, hub, distDir)

	server := &http.Server{
		Addr:              ":8080",
		Handler:           router,
		ReadHeaderTimeout: 5 * time.Second,
		IdleTimeout:       60 * time.Second,
	}

	if distDir != "" {
		log.Printf("🌐 Menyajikan frontend build dari: %s", distDir)
	} else {
		log.Println("⚠️ Folder frontend/dist tidak ditemukan; hanya API & WebSocket yang aktif")
	}
	log.Println("🚀 Backend Go Berjalan di port :8080 (SQLite WAL Mode + In-Memory Cache Active)")
	if err := server.ListenAndServe(); err != nil {
		log.Fatalf("Server berhenti: %v", err)
	}
}

func resolveFrontendDist() string {
	candidates := []string{
		os.Getenv("FRONTEND_DIST"),
		filepath.Join("..", "frontend", "dist"),
		filepath.Join("frontend", "dist"),
	}
	for _, dir := range candidates {
		if dir == "" {
			continue
		}
		if info, err := os.Stat(filepath.Join(dir, "index.html")); err == nil && !info.IsDir() {
			return dir
		}
	}
	return ""
}
