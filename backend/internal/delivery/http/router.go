package http

import (
	"database/sql"
	"encoding/json"
	"errors"
	"fmt"
	"net/http"
	"os"
	"path"
	"path/filepath"
	"strconv"
	"strings"

	"antrean-rs/internal/domain"
)

func NewRouter(useCase domain.QueueUseCase, masterData domain.MasterDataUseCase, hub *Hub) http.Handler {
	return NewRouterWithFrontend(useCase, masterData, hub, "")
}

func NewRouterWithFrontend(useCase domain.QueueUseCase, masterData domain.MasterDataUseCase, hub *Hub, distDir string) http.Handler {
	mux := http.NewServeMux()

	// WebSocket endpoint
	mux.HandleFunc("/ws", hub.ServeWs)

	// API Buat Antrean (Kiosk)
	mux.HandleFunc("/api/queues", func(w http.ResponseWriter, r *http.Request) {
		if r.Method == http.MethodGet {
			queues, err := useCase.ListWaitingQueuesToday()
			if err != nil {
				http.Error(w, err.Error(), http.StatusInternalServerError)
				return
			}
			w.Header().Set("Content-Type", "application/json")
			if err := json.NewEncoder(w).Encode(queues); err != nil {
				http.Error(w, err.Error(), http.StatusInternalServerError)
			}
			return
		}

		if r.Method != http.MethodPost {
			http.Error(w, "Method not allowed", http.StatusMethodNotAllowed)
			return
		}

		var req struct {
			CategoryID int    `json:"category_id"`
			Prefix     string `json:"prefix"`
		}

		if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
			http.Error(w, err.Error(), http.StatusBadRequest)
			return
		}

		queue, err := useCase.CreateQueue(req.CategoryID, req.Prefix)
		if err != nil {
			writeMasterDataError(w, err)
			return
		}

		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(http.StatusCreated)
		json.NewEncoder(w).Encode(queue)
	})

	mux.HandleFunc("/api/queues/recent", func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodGet {
			methodNotAllowed(w, http.MethodGet)
			return
		}
		queues, err := useCase.ListRecentCalledQueuesToday()
		writeResult(w, queues, err, http.StatusOK)
	})

	mux.HandleFunc("/api/queues/called", func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodGet {
			methodNotAllowed(w, http.MethodGet)
			return
		}
		queues, err := useCase.ListCalledQueuesToday()
		writeResult(w, queues, err, http.StatusOK)
	})

	// API Panggil Antrean (PC Petugas)
	mux.HandleFunc("/api/queues/call-next", func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodPost {
			methodNotAllowed(w, http.MethodPost)
			return
		}
		var req struct {
			Loket string `json:"loket"`
		}
		if err := decodeBody(r, &req); err != nil {
			writeAPIError(w, http.StatusBadRequest, err.Error())
			return
		}
		queue, err := useCase.CallNextQueue(req.Loket)
		if err != nil {
			writeMasterDataError(w, err)
			return
		}
		writeJSON(w, http.StatusOK, queue)
	})

	mux.HandleFunc("/api/queues/call", func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodPost {
			http.Error(w, "Method not allowed", http.StatusMethodNotAllowed)
			return
		}

		var req struct {
			ID    int64  `json:"id"`
			Loket string `json:"loket"`
		}

		if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
			http.Error(w, err.Error(), http.StatusBadRequest)
			return
		}

		if err := useCase.CallQueue(req.ID, req.Loket); err != nil {
			writeMasterDataError(w, err)
			return
		}

		w.Header().Set("Content-Type", "application/json")
		json.NewEncoder(w).Encode(map[string]interface{}{
			"message": "Antrean berhasil dipanggil",
		})
	})

	mux.HandleFunc("/api/queues/status", func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodPost {
			http.Error(w, "Method not allowed", http.StatusMethodNotAllowed)
			return
		}

		var req struct {
			ID     int64  `json:"id"`
			Status string `json:"status"`
		}
		if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
			http.Error(w, err.Error(), http.StatusBadRequest)
			return
		}
		if req.ID <= 0 {
			http.Error(w, "ID antrean tidak valid", http.StatusBadRequest)
			return
		}
		if req.Status != "completed" && req.Status != "skipped" {
			http.Error(w, "Status antrean tidak valid", http.StatusBadRequest)
			return
		}
		if err := useCase.UpdateQueueStatus(req.ID, req.Status); err != nil {
			http.Error(w, err.Error(), http.StatusInternalServerError)
			return
		}
		w.Header().Set("Content-Type", "application/json")
		if err := json.NewEncoder(w).Encode(map[string]string{"message": "Status antrean berhasil diperbarui"}); err != nil {
			http.Error(w, err.Error(), http.StatusInternalServerError)
		}
	})

	mux.HandleFunc("/api/categories", func(w http.ResponseWriter, r *http.Request) {
		handleCategories(masterData, w, r)
	})
	mux.HandleFunc("/api/categories/", func(w http.ResponseWriter, r *http.Request) {
		handleCategories(masterData, w, r)
	})
	mux.HandleFunc("/api/desks", func(w http.ResponseWriter, r *http.Request) {
		handleDesks(masterData, w, r)
	})
	mux.HandleFunc("/api/desks/", func(w http.ResponseWriter, r *http.Request) {
		handleDesks(masterData, w, r)
	})
	mux.HandleFunc("/api/vouchers", func(w http.ResponseWriter, r *http.Request) {
		handleVouchers(masterData, w, r)
	})
	mux.HandleFunc("/api/vouchers/", func(w http.ResponseWriter, r *http.Request) {
		handleVouchers(masterData, w, r)
	})
	mux.HandleFunc("/api/settings", func(w http.ResponseWriter, r *http.Request) {
		switch r.Method {
		case http.MethodGet:
			settings, err := masterData.GetSettings()
			writeResult(w, settings, err, http.StatusOK)
		case http.MethodPut:
			var settings domain.SystemSettings
			if err := decodeBody(r, &settings); err != nil {
				writeAPIError(w, http.StatusBadRequest, err.Error())
				return
			}
			if err := masterData.SaveSettings(&settings); err != nil {
				writeMasterDataError(w, err)
				return
			}
			writeJSON(w, http.StatusOK, settings)
		default:
			methodNotAllowed(w, "GET, PUT")
		}
	})

	// Endpoint tambahan untuk dummy seeder kategori pertama kali jika diperlukan
	mux.HandleFunc("/api/categories/seed", func(w http.ResponseWriter, r *http.Request) {
		// Bisa diisi helper insert kategori Umum, BPJS, Asuransi jika tabel kosong
		w.WriteHeader(http.StatusOK)
		w.Write([]byte(`{"message":"Endpoint siap"}`))
	})

	if distDir != "" {
		mux.Handle("/", spaFileHandler(distDir))
	}

	return corsMiddleware(mux)
}

func spaFileHandler(distDir string) http.Handler {
	cleanDist := filepath.Clean(distDir)
	indexPath := filepath.Join(cleanDist, "index.html")

	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodGet && r.Method != http.MethodHead {
			methodNotAllowed(w, "GET, HEAD")
			return
		}
		if strings.HasPrefix(r.URL.Path, "/api/") || r.URL.Path == "/ws" {
			http.NotFound(w, r)
			return
		}

		cleanURLPath := path.Clean("/" + r.URL.Path)
		relPath := strings.TrimPrefix(cleanURLPath, "/")
		if relPath != "" && relPath != "." {
			targetPath := filepath.Join(cleanDist, filepath.FromSlash(relPath))
			if info, err := os.Stat(targetPath); err == nil && !info.IsDir() {
				switch {
				case strings.HasPrefix(cleanURLPath, "/assets/"):
					w.Header().Set("Cache-Control", "public, max-age=31536000, immutable")
				case strings.HasPrefix(cleanURLPath, "/audio/") || cleanURLPath == "/favicon.svg" || cleanURLPath == "/icons.svg":
					w.Header().Set("Cache-Control", "public, max-age=86400")
				}
				http.ServeFile(w, r, targetPath)
				return
			}
			if strings.HasPrefix(cleanURLPath, "/assets/") || path.Ext(cleanURLPath) != "" {
				http.NotFound(w, r)
				return
			}
		}

		w.Header().Set("Cache-Control", "no-cache")
		http.ServeFile(w, r, indexPath)
	})
}

func handleCategories(useCase domain.MasterDataUseCase, w http.ResponseWriter, r *http.Request) {
	id, hasID, err := resourceID(r.URL.Path, "/api/categories")
	if err != nil {
		writeAPIError(w, http.StatusBadRequest, err.Error())
		return
	}
	if !hasID {
		switch r.Method {
		case http.MethodGet:
			items, err := useCase.ListCategories(r.URL.Query().Get("active") == "1")
			writeResult(w, items, err, http.StatusOK)
		case http.MethodPost:
			var item domain.Category
			if err := decodeBody(r, &item); err != nil {
				writeAPIError(w, http.StatusBadRequest, err.Error())
				return
			}
			if err := useCase.CreateCategory(&item); err != nil {
				writeMasterDataError(w, err)
				return
			}
			writeJSON(w, http.StatusCreated, item)
		default:
			methodNotAllowed(w, http.MethodGet+", "+http.MethodPost)
		}
		return
	}
	switch r.Method {
	case http.MethodPut:
		var item domain.Category
		if err := decodeBody(r, &item); err != nil {
			writeAPIError(w, http.StatusBadRequest, err.Error())
			return
		}
		item.ID = id
		writeResult(w, &item, useCase.UpdateCategory(&item), http.StatusOK)
	case http.MethodDelete:
		writeResult(w, map[string]string{"message": "Kategori dinonaktifkan"}, useCase.DeleteCategory(id), http.StatusOK)
	default:
		methodNotAllowed(w, http.MethodPut+", "+http.MethodDelete)
	}
}

func handleDesks(useCase domain.MasterDataUseCase, w http.ResponseWriter, r *http.Request) {
	id, hasID, err := resourceID(r.URL.Path, "/api/desks")
	if err != nil {
		writeAPIError(w, http.StatusBadRequest, err.Error())
		return
	}
	if !hasID {
		switch r.Method {
		case http.MethodGet:
			items, err := useCase.ListDesks()
			writeResult(w, items, err, http.StatusOK)
		case http.MethodPost:
			var item domain.Desk
			if err := decodeBody(r, &item); err != nil {
				writeAPIError(w, http.StatusBadRequest, err.Error())
				return
			}
			if err := useCase.CreateDesk(&item); err != nil {
				writeMasterDataError(w, err)
				return
			}
			writeJSON(w, http.StatusCreated, item)
		default:
			methodNotAllowed(w, http.MethodGet+", "+http.MethodPost)
		}
		return
	}
	switch r.Method {
	case http.MethodPut:
		var item domain.Desk
		if err := decodeBody(r, &item); err != nil {
			writeAPIError(w, http.StatusBadRequest, err.Error())
			return
		}
		item.ID = id
		writeResult(w, &item, useCase.UpdateDesk(&item), http.StatusOK)
	case http.MethodDelete:
		writeResult(w, map[string]string{"message": "Loket dinonaktifkan"}, useCase.DeleteDesk(id), http.StatusOK)
	default:
		methodNotAllowed(w, http.MethodPut+", "+http.MethodDelete)
	}
}

func handleVouchers(useCase domain.MasterDataUseCase, w http.ResponseWriter, r *http.Request) {
	id, hasID, err := resourceID(r.URL.Path, "/api/vouchers")
	if err != nil {
		writeAPIError(w, http.StatusBadRequest, err.Error())
		return
	}
	if !hasID {
		switch r.Method {
		case http.MethodGet:
			items, err := useCase.ListVouchers()
			writeResult(w, items, err, http.StatusOK)
		case http.MethodPost:
			var item domain.Voucher
			if err := decodeBody(r, &item); err != nil {
				writeAPIError(w, http.StatusBadRequest, err.Error())
				return
			}
			if err := useCase.CreateVoucher(&item); err != nil {
				writeMasterDataError(w, err)
				return
			}
			writeJSON(w, http.StatusCreated, item)
		default:
			methodNotAllowed(w, http.MethodGet+", "+http.MethodPost)
		}
		return
	}
	switch r.Method {
	case http.MethodPut:
		var item domain.Voucher
		if err := decodeBody(r, &item); err != nil {
			writeAPIError(w, http.StatusBadRequest, err.Error())
			return
		}
		item.ID = id
		writeResult(w, &item, useCase.UpdateVoucher(&item), http.StatusOK)
	case http.MethodDelete:
		writeResult(w, map[string]string{"message": "Penjamin dinonaktifkan"}, useCase.DeleteVoucher(id), http.StatusOK)
	default:
		methodNotAllowed(w, http.MethodPut+", "+http.MethodDelete)
	}
}

func resourceID(path, base string) (int, bool, error) {
	if path == base {
		return 0, false, nil
	}
	prefix := base + "/"
	if !strings.HasPrefix(path, prefix) || strings.Contains(strings.TrimPrefix(path, prefix), "/") {
		return 0, false, fmt.Errorf("path resource tidak valid")
	}
	id, err := strconv.Atoi(strings.TrimPrefix(path, prefix))
	if err != nil || id <= 0 {
		return 0, false, fmt.Errorf("ID resource tidak valid")
	}
	return id, true, nil
}

func decodeBody(r *http.Request, target interface{}) error {
	defer r.Body.Close()
	return json.NewDecoder(r.Body).Decode(target)
}

func writeResult(w http.ResponseWriter, result interface{}, err error, successStatus int) {
	if err != nil {
		writeMasterDataError(w, err)
		return
	}
	writeJSON(w, successStatus, result)
}

func writeMasterDataError(w http.ResponseWriter, err error) {
	var validationErr domain.ValidationError
	switch {
	case errors.As(err, &validationErr):
		writeAPIError(w, http.StatusBadRequest, err.Error())
	case errors.Is(err, sql.ErrNoRows):
		writeAPIError(w, http.StatusNotFound, "Data tidak ditemukan")
	case strings.Contains(err.Error(), "UNIQUE constraint failed"):
		writeAPIError(w, http.StatusConflict, "Nilai tersebut sudah digunakan")
	default:
		writeAPIError(w, http.StatusInternalServerError, err.Error())
	}
}

func writeJSON(w http.ResponseWriter, status int, value interface{}) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	if err := json.NewEncoder(w).Encode(value); err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
	}
}

func writeAPIError(w http.ResponseWriter, status int, message string) {
	writeJSON(w, status, map[string]string{"error": message})
}

func methodNotAllowed(w http.ResponseWriter, allowed string) {
	w.Header().Set("Allow", allowed)
	writeAPIError(w, http.StatusMethodNotAllowed, "Method not allowed")
}

func corsMiddleware(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		origin := r.Header.Get("Origin")
		if origin != "" {
			w.Header().Set("Access-Control-Allow-Origin", origin)
			w.Header().Set("Vary", "Origin")
		} else {
			w.Header().Set("Access-Control-Allow-Origin", "*")
		}
		w.Header().Set("Access-Control-Allow-Headers", "Content-Type")
		w.Header().Set("Access-Control-Allow-Methods", "GET, POST, PUT, DELETE, OPTIONS")

		if r.Method == http.MethodOptions {
			w.WriteHeader(http.StatusNoContent)
			return
		}

		next.ServeHTTP(w, r)
	})
}
