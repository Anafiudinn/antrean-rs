package http_test

import (
	"bytes"
	"database/sql"
	"encoding/json"
	"fmt"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	deliveryHttp "antrean-rs/internal/delivery/http"
	"antrean-rs/internal/domain"
	"antrean-rs/internal/repository"
	"antrean-rs/internal/usecase"

	_ "modernc.org/sqlite"
)

func TestMasterDataAndQueueRoutes(t *testing.T) {
	db, err := sql.Open("sqlite", ":memory:")
	if err != nil {
		t.Fatal(err)
	}
	defer db.Close()
	db.SetMaxOpenConns(1)

	_, err = db.Exec(`
		CREATE TABLE categories (
			id INTEGER PRIMARY KEY AUTOINCREMENT,
			name TEXT NOT NULL,
			prefix TEXT NOT NULL,
			is_active INTEGER DEFAULT 1,
			created_at DATETIME DEFAULT CURRENT_TIMESTAMP
		);
		CREATE TABLE queues (
			id INTEGER PRIMARY KEY AUTOINCREMENT,
			category_id INTEGER NOT NULL,
			queue_number TEXT NOT NULL,
			sequence_number INTEGER NOT NULL,
			status TEXT DEFAULT 'waiting',
			loket_number TEXT NULL,
			called_at DATETIME NULL,
			created_at DATETIME DEFAULT CURRENT_TIMESTAMP
		);
	`)
	if err != nil {
		t.Fatal(err)
	}

	repo := repository.NewSqliteQueueRepo(db)
	hub := deliveryHttp.NewHub()
	go hub.Run()
	handler := deliveryHttp.NewRouter(usecase.NewQueueUseCase(repo, hub), usecase.NewMasterDataUseCase(repo), hub)

	response := requestJSON(t, handler, http.MethodGet, "/api/queues", nil)
	if response.Code != http.StatusOK {
		t.Fatalf("GET /api/queues status = %d, want %d: %s", response.Code, http.StatusOK, response.Body.String())
	}

	settingsResponse := requestJSON(t, handler, http.MethodGet, "/api/settings", nil)
	if settingsResponse.Code != http.StatusOK {
		t.Fatalf("GET /api/settings status = %d, want %d: %s", settingsResponse.Code, http.StatusOK, settingsResponse.Body.String())
	}
	settings := domain.SystemSettings{
		Name: "RSUD Contoh", Address: "Jl. Contoh", Video: "https://youtu.be/abcdefghijk",
		Running: "Selamat datang", Template: "Antrean {nomor}", Rate: 1.2, Pitch: 0.9,
		Header: "RSUD CONTOH", Footer: "Terima kasih", Open: "08:00", Close: "17:00", Reset: false,
	}
	saveSettingsResponse := requestJSON(t, handler, http.MethodPut, "/api/settings", settings)
	if saveSettingsResponse.Code != http.StatusOK {
		t.Fatalf("PUT /api/settings status = %d, want %d: %s", saveSettingsResponse.Code, http.StatusOK, saveSettingsResponse.Body.String())
	}
	settingsResponse = requestJSON(t, handler, http.MethodGet, "/api/settings", nil)
	var savedSettings domain.SystemSettings
	if err := json.Unmarshal(settingsResponse.Body.Bytes(), &savedSettings); err != nil {
		t.Fatal(err)
	}
	if savedSettings.Name != settings.Name || savedSettings.Video != settings.Video || savedSettings.Running != settings.Running || savedSettings.Reset != settings.Reset {
		t.Fatalf("saved settings = %+v, want %+v", savedSettings, settings)
	}

	categoryResponse := requestJSON(t, handler, http.MethodPost, "/api/categories", map[string]interface{}{
		"name": "Pemeriksaan Gigi", "prefix": "G", "daily_quota": 60, "is_active": true,
	})
	if categoryResponse.Code != http.StatusCreated {
		t.Fatalf("POST /api/categories status = %d, want %d: %s", categoryResponse.Code, http.StatusCreated, categoryResponse.Body.String())
	}
	var category domain.Category
	if err := json.Unmarshal(categoryResponse.Body.Bytes(), &category); err != nil {
		t.Fatal(err)
	}
	if category.ID == 0 || category.DailyQuota != 60 {
		t.Fatalf("created category = %+v, want persisted ID and quota", category)
	}
	category.Name = "Pemeriksaan Gigi Anak"
	category.DailyQuota = 1
	if response := requestJSON(t, handler, http.MethodPut, "/api/categories/"+jsonNumber(category.ID), category); response.Code != http.StatusOK {
		t.Fatalf("PUT /api/categories/{id} status = %d, want %d: %s", response.Code, http.StatusOK, response.Body.String())
	}

	deskResponse := requestJSON(t, handler, http.MethodPost, "/api/desks", map[string]interface{}{
		"name": "Loket Gigi", "number": "04", "category_ids": []int{category.ID}, "is_active": true,
	})
	if deskResponse.Code != http.StatusCreated {
		t.Fatalf("POST /api/desks status = %d, want %d: %s", deskResponse.Code, http.StatusCreated, deskResponse.Body.String())
	}
	var desk domain.Desk
	if err := json.Unmarshal(deskResponse.Body.Bytes(), &desk); err != nil {
		t.Fatal(err)
	}
	if desk.ID == 0 || len(desk.CategoryIDs) != 1 || desk.CategoryIDs[0] != category.ID {
		t.Fatalf("created desk = %+v, want persisted category relation", desk)
	}
	desk.Name = "Loket Gigi Anak"
	if response := requestJSON(t, handler, http.MethodPut, "/api/desks/"+jsonNumber(desk.ID), desk); response.Code != http.StatusOK {
		t.Fatalf("PUT /api/desks/{id} status = %d, want %d: %s", response.Code, http.StatusOK, response.Body.String())
	}

	voucherResponse := requestJSON(t, handler, http.MethodPost, "/api/vouchers", map[string]interface{}{
		"name": "Penjamin Tes", "code": "TEST", "priority": 2, "is_active": true,
	})
	if voucherResponse.Code != http.StatusCreated {
		t.Fatalf("POST /api/vouchers status = %d, want %d: %s", voucherResponse.Code, http.StatusCreated, voucherResponse.Body.String())
	}
	var voucher domain.Voucher
	if err := json.Unmarshal(voucherResponse.Body.Bytes(), &voucher); err != nil {
		t.Fatal(err)
	}
	voucher.Name = "Penjamin Tes Edit"
	if response := requestJSON(t, handler, http.MethodPut, "/api/vouchers/"+jsonNumber(voucher.ID), voucher); response.Code != http.StatusOK {
		t.Fatalf("PUT /api/vouchers/{id} status = %d, want %d: %s", response.Code, http.StatusOK, response.Body.String())
	}
	if response := requestJSON(t, handler, http.MethodDelete, "/api/vouchers/"+jsonNumber(voucher.ID), nil); response.Code != http.StatusOK {
		t.Fatalf("DELETE /api/vouchers/{id} status = %d, want %d: %s", response.Code, http.StatusOK, response.Body.String())
	}

	createdQueueResponse := requestJSON(t, handler, http.MethodPost, "/api/queues", map[string]interface{}{
		"category_id": category.ID, "prefix": "WRONG",
	})
	if createdQueueResponse.Code != http.StatusCreated {
		t.Fatalf("POST /api/queues status = %d, want %d: %s", createdQueueResponse.Code, http.StatusCreated, createdQueueResponse.Body.String())
	}
	var createdQueue domain.Queue
	if err := json.Unmarshal(createdQueueResponse.Body.Bytes(), &createdQueue); err != nil {
		t.Fatal(err)
	}
	if createdQueue.QueueNumber != "G-001" {
		t.Fatalf("queue number = %q, want category prefix G", createdQueue.QueueNumber)
	}
	quotaResponse := requestJSON(t, handler, http.MethodPost, "/api/queues", map[string]interface{}{
		"category_id": category.ID, "prefix": "G",
	})
	if quotaResponse.Code != http.StatusBadRequest {
		t.Fatalf("second queue status = %d, want quota error %d", quotaResponse.Code, http.StatusBadRequest)
	}

	if err := repo.Create(&domain.Queue{
		CategoryID: 1, QueueNumber: "A-001", SequenceNumber: 1, Status: "waiting", CreatedAt: time.Now(),
	}); err != nil {
		t.Fatal(err)
	}
	queueResponse := requestJSON(t, handler, http.MethodGet, "/api/queues", nil)
	if queueResponse.Code != http.StatusOK {
		t.Fatalf("GET /api/queues status = %d, want %d", queueResponse.Code, http.StatusOK)
	}
	var queues []domain.Queue
	if err := json.Unmarshal(queueResponse.Body.Bytes(), &queues); err != nil {
		t.Fatal(err)
	}
	if len(queues) != 2 {
		t.Fatalf("waiting queue count = %d, want 2", len(queues))
	}

	wrongDeskResponse := requestJSON(t, handler, http.MethodPost, "/api/queues/call", map[string]interface{}{
		"id": createdQueue.ID, "loket": "Loket 1",
	})
	if wrongDeskResponse.Code != http.StatusBadRequest {
		t.Fatalf("POST /api/queues/call with wrong desk status = %d, want %d: %s", wrongDeskResponse.Code, http.StatusBadRequest, wrongDeskResponse.Body.String())
	}
	callResponse := requestJSON(t, handler, http.MethodPost, "/api/queues/call", map[string]interface{}{
		"id": createdQueue.ID, "loket": "Loket Gigi Anak",
	})
	if callResponse.Code != http.StatusOK {
		t.Fatalf("POST /api/queues/call status = %d, want %d: %s", callResponse.Code, http.StatusOK, callResponse.Body.String())
	}
	statusResponse := requestJSON(t, handler, http.MethodPost, "/api/queues/status", map[string]interface{}{
		"id": createdQueue.ID, "status": "completed",
	})
	if statusResponse.Code != http.StatusOK {
		t.Fatalf("POST /api/queues/status status = %d, want %d: %s", statusResponse.Code, http.StatusOK, statusResponse.Body.String())
	}
	recentResponse := requestJSON(t, handler, http.MethodGet, "/api/queues/recent", nil)
	if recentResponse.Code != http.StatusOK {
		t.Fatalf("GET /api/queues/recent status = %d, want %d: %s", recentResponse.Code, http.StatusOK, recentResponse.Body.String())
	}
	var recentQueues []domain.Queue
	if err := json.Unmarshal(recentResponse.Body.Bytes(), &recentQueues); err != nil {
		t.Fatal(err)
	}
	if len(recentQueues) != 1 || recentQueues[0].QueueNumber != "G-001" {
		t.Fatalf("recent calls = %+v, want latest called queue G-001", recentQueues)
	}

	methodResponse := requestJSON(t, handler, http.MethodPut, "/api/queues", nil)
	if methodResponse.Code != http.StatusMethodNotAllowed {
		t.Fatalf("PUT /api/queues status = %d, want %d", methodResponse.Code, http.StatusMethodNotAllowed)
	}
	if response := requestJSON(t, handler, http.MethodDelete, "/api/desks/"+jsonNumber(desk.ID), nil); response.Code != http.StatusOK {
		t.Fatalf("DELETE /api/desks/{id} status = %d, want %d: %s", response.Code, http.StatusOK, response.Body.String())
	}
	if response := requestJSON(t, handler, http.MethodDelete, "/api/categories/"+jsonNumber(category.ID), nil); response.Code != http.StatusOK {
		t.Fatalf("DELETE /api/categories/{id} status = %d, want %d: %s", response.Code, http.StatusOK, response.Body.String())
	}
}

func TestConcurrentCallNextClaimsDifferentQueuesForOverlappingDesks(t *testing.T) {
	db, err := sql.Open("sqlite", ":memory:")
	if err != nil {
		t.Fatal(err)
	}
	defer db.Close()
	db.SetMaxOpenConns(1)

	repo := repository.NewSqliteQueueRepo(db)
	if _, err := db.Exec(`
		INSERT OR IGNORE INTO desk_categories (desk_id, category_id)
		SELECT desks.id, categories.id FROM desks, categories
		WHERE desks.number IN ('01', '02') AND categories.id IN (1, 2)
	`); err != nil {
		t.Fatal(err)
	}
	for i, categoryID := range []int{1, 2, 1} {
		if err := repo.Create(&domain.Queue{
			CategoryID: categoryID, QueueNumber: fmt.Sprintf("Q-%03d", i+1),
			SequenceNumber: i + 1, Status: "waiting", CreatedAt: time.Now(),
		}); err != nil {
			t.Fatal(err)
		}
	}

	hub := deliveryHttp.NewHub()
	go hub.Run()
	handler := deliveryHttp.NewRouter(usecase.NewQueueUseCase(repo, hub), usecase.NewMasterDataUseCase(repo), hub)
	start := make(chan struct{})
	responses := make(chan *httptest.ResponseRecorder, 2)
	for _, loket := range []string{"Loket 1", "Loket 2"} {
		go func(loket string) {
			<-start
			responses <- requestJSON(t, handler, http.MethodPost, "/api/queues/call-next", map[string]string{"loket": loket})
		}(loket)
	}
	close(start)

	claimedIDs := make(map[int64]bool)
	claimedQueues := make([]domain.Queue, 0, 2)
	for range 2 {
		response := <-responses
		if response.Code != http.StatusOK {
			t.Fatalf("POST /api/queues/call-next status = %d, want %d: %s", response.Code, http.StatusOK, response.Body.String())
		}
		var queue domain.Queue
		if err := json.Unmarshal(response.Body.Bytes(), &queue); err != nil {
			t.Fatal(err)
		}
		if claimedIDs[queue.ID] {
			t.Fatalf("concurrent call-next claimed queue ID %d more than once", queue.ID)
		}
		claimedIDs[queue.ID] = true
		claimedQueues = append(claimedQueues, queue)
	}
	if len(claimedIDs) != 2 {
		t.Fatalf("claimed queue count = %d, want 2 distinct queues", len(claimedIDs))
	}

	loket := *claimedQueues[0].LoketNumber
	nextResponse := requestJSON(t, handler, http.MethodPost, "/api/queues/call-next", map[string]string{"loket": loket})
	if nextResponse.Code != http.StatusOK {
		t.Fatalf("second call-next status = %d, want %d: %s", nextResponse.Code, http.StatusOK, nextResponse.Body.String())
	}
	var nextQueue domain.Queue
	if err := json.Unmarshal(nextResponse.Body.Bytes(), &nextQueue); err != nil {
		t.Fatal(err)
	}
	previousQueue, err := repo.GetQueueByID(claimedQueues[0].ID)
	if err != nil {
		t.Fatal(err)
	}
	if previousQueue.Status != "completed" {
		t.Fatalf("previous queue status = %q, want completed after call-next", previousQueue.Status)
	}
}

func TestFrontendDistServing(t *testing.T) {
	distDir := t.TempDir()
	assetsDir := filepath.Join(distDir, "assets")
	if err := os.MkdirAll(assetsDir, 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(distDir, "index.html"), []byte("<!doctype html><html><body>SPA</body></html>"), 0o644); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(assetsDir, "app.js"), []byte("console.log('ok');"), 0o644); err != nil {
		t.Fatal(err)
	}

	db, err := sql.Open("sqlite", ":memory:")
	if err != nil {
		t.Fatal(err)
	}
	defer db.Close()
	db.SetMaxOpenConns(1)

	repo := repository.NewSqliteQueueRepo(db)
	hub := deliveryHttp.NewHub()
	go hub.Run()
	handler := deliveryHttp.NewRouterWithFrontend(usecase.NewQueueUseCase(repo, hub), usecase.NewMasterDataUseCase(repo), hub, distDir)

	// SPA routes return index.html
	for _, route := range []string{"/", "/display", "/petugas/antrean"} {
		res := httptest.NewRecorder()
		handler.ServeHTTP(res, httptest.NewRequest(http.MethodGet, route, nil))
		if res.Code != http.StatusOK || !strings.Contains(res.Body.String(), "SPA") {
			t.Fatalf("GET %s = %d %q, want 200 SPA", route, res.Code, res.Body.String())
		}
		if got := res.Header().Get("Cache-Control"); got != "no-cache" {
			t.Fatalf("GET %s Cache-Control = %q, want no-cache", route, got)
		}
	}

	// Hashed assets return immutable cache header
	assetRes := httptest.NewRecorder()
	handler.ServeHTTP(assetRes, httptest.NewRequest(http.MethodGet, "/assets/app.js", nil))
	if assetRes.Code != http.StatusOK || !strings.Contains(assetRes.Body.String(), "console.log") {
		t.Fatalf("GET /assets/app.js = %d %q", assetRes.Code, assetRes.Body.String())
	}
	if got := assetRes.Header().Get("Cache-Control"); got != "public, max-age=31536000, immutable" {
		t.Fatalf("GET /assets/app.js Cache-Control = %q", got)
	}

	// Missing asset returns 404 (not index.html)
	missingRes := httptest.NewRecorder()
	handler.ServeHTTP(missingRes, httptest.NewRequest(http.MethodGet, "/assets/missing.js", nil))
	if missingRes.Code != http.StatusNotFound {
		t.Fatalf("GET /assets/missing.js = %d, want 404", missingRes.Code)
	}

	// API routes still work
	apiRes := requestJSON(t, handler, http.MethodGet, "/api/settings", nil)
	if apiRes.Code != http.StatusOK {
		t.Fatalf("GET /api/settings = %d, want 200", apiRes.Code)
	}
}

func jsonNumber(value int) string {
	return fmt.Sprintf("%d", value)
}

func requestJSON(t *testing.T, handler http.Handler, method, path string, body interface{}) *httptest.ResponseRecorder {
	t.Helper()
	var encoded bytes.Buffer
	if body != nil {
		if err := json.NewEncoder(&encoded).Encode(body); err != nil {
			t.Fatal(err)
		}
	}
	request := httptest.NewRequest(method, path, &encoded)
	request.Header.Set("Content-Type", "application/json")
	request.Header.Set("Origin", "http://localhost:3000")
	response := httptest.NewRecorder()
	handler.ServeHTTP(response, request)
	return response
}
