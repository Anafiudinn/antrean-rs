package usecase

import (
	"database/sql"
	"errors"
	"fmt"
	"strings"
	"time"

	deliveryHttp "antrean-rs/internal/delivery/http"
	"antrean-rs/internal/domain"
)

type queueUseCase struct {
	repo domain.QueueRepository
	hub  *deliveryHttp.Hub
}

func NewQueueUseCase(repo domain.QueueRepository, hub *deliveryHttp.Hub) domain.QueueUseCase {
	return &queueUseCase{repo: repo, hub: hub}
}

func (u *queueUseCase) CreateQueue(categoryID int, prefix string) (*domain.Queue, error) {
	if categoryID <= 0 {
		return nil, domain.ValidationError("Kategori layanan tidak valid")
	}
	category, err := u.repo.GetCategoryByID(categoryID)
	if err != nil {
		return nil, err
	}
	if !category.IsActive {
		return nil, domain.ValidationError("Kategori layanan sedang nonaktif")
	}
	queueCount, err := u.repo.CountQueuesToday(categoryID)
	if err != nil {
		return nil, err
	}
	if queueCount >= category.DailyQuota {
		return nil, domain.ValidationError("Kuota layanan hari ini sudah habis")
	}

	lastSeq, err := u.repo.GetLatestSequenceToday(categoryID)
	if err != nil {
		return nil, err
	}

	nextSeq := lastSeq + 1
	queueNumber := fmt.Sprintf("%s-%03d", category.Prefix, nextSeq)

	queue := &domain.Queue{
		CategoryID:     categoryID,
		QueueNumber:    queueNumber,
		SequenceNumber: nextSeq,
		Status:         "waiting",
		CreatedAt:      time.Now(),
	}

	if err := u.repo.Create(queue); err != nil {
		return nil, err
	}

	// Broadcast ke WebSocket klien (PC Petugas & Display)
	u.hub.BroadcastMessage("NEW_QUEUE", map[string]interface{}{
		"id":           queue.ID,
		"queue_number": queue.QueueNumber,
		"category_id":  queue.CategoryID,
		"created_at":   queue.CreatedAt.Format("2006-01-02 15:04:05"),
	})

	return queue, nil
}

func (u *queueUseCase) ListWaitingQueuesToday() ([]*domain.Queue, error) {
	return u.repo.ListWaitingQueuesToday()
}

func (u *queueUseCase) ListCalledQueuesToday() ([]*domain.Queue, error) {
	return u.repo.ListCalledQueuesToday()
}

func (u *queueUseCase) ListRecentCalledQueuesToday() ([]*domain.Queue, error) {
	return u.repo.ListRecentCalledQueuesToday()
}

func (u *queueUseCase) CallQueue(id int64, loket string) error {
	queue, err := u.repo.GetQueueByID(id)
	if err != nil {
		return err
	}
	loket = strings.TrimSpace(loket)
	if err := u.validateDeskCategory(loket, queue.CategoryID); err != nil {
		return err
	}
	if err := u.repo.UpdateStatus(id, "called", loket); err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return domain.ValidationError("Antrean sudah dipanggil petugas lain atau tidak lagi menunggu")
		}
		return err
	}
	now := time.Now()
	queue.Status = "called"
	queue.CalledAt = &now
	u.broadcastCall(queue, loket)
	return nil
}

func (u *queueUseCase) CallNextQueue(loket string) (*domain.Queue, error) {
	loket = strings.TrimSpace(loket)
	desks, err := u.repo.ListDesks()
	if err != nil {
		return nil, err
	}
	var activeDesk *domain.Desk
	for _, desk := range desks {
		if desk.Name == loket && desk.IsActive {
			activeDesk = desk
			break
		}
	}
	if activeDesk == nil || len(activeDesk.CategoryIDs) == 0 {
		return nil, domain.ValidationError("Loket tidak aktif atau belum memiliki layanan")
	}
	queue, completedQueues, err := u.repo.ClaimNextQueue(loket)
	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return nil, domain.ValidationError("Tidak ada antrean menunggu untuk layanan loket ini")
		}
		return nil, err
	}
	for _, completedQueue := range completedQueues {
		u.hub.BroadcastMessage("UPDATE_QUEUE_STATUS", map[string]interface{}{
			"id":     completedQueue.ID,
			"status": "completed",
		})
	}
	u.broadcastCall(queue, loket)
	return queue, nil
}

func (u *queueUseCase) validateDeskCategory(loket string, categoryID int) error {
	desks, err := u.repo.ListDesks()
	if err != nil {
		return err
	}
	for _, desk := range desks {
		if desk.Name != loket || !desk.IsActive {
			continue
		}
		for _, allowedCategoryID := range desk.CategoryIDs {
			if allowedCategoryID == categoryID {
				return nil
			}
		}
		break
	}
	return domain.ValidationError("loket tidak menangani kategori antrean ini")
}

func (u *queueUseCase) broadcastCall(queue *domain.Queue, loket string) {
	u.hub.BroadcastMessage("CALL_QUEUE", map[string]interface{}{
		"id":           queue.ID,
		"queue_number": queue.QueueNumber,
		"category_id":  queue.CategoryID,
		"loket":        loket,
		"called_at":    queue.CalledAt,
		"created_at":   queue.CreatedAt,
		"status":       "called",
	})
}

func (u *queueUseCase) UpdateQueueStatus(id int64, status string) error {
	if status != "completed" && status != "skipped" {
		return fmt.Errorf("status antrean tidak valid: %s", status)
	}
	if err := u.repo.UpdateStatus(id, status, ""); err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return domain.ValidationError("Antrean tidak sedang dipanggil atau sudah diperbarui")
		}
		return err
	}
	u.hub.BroadcastMessage("UPDATE_QUEUE_STATUS", map[string]interface{}{
		"id":     id,
		"status": status,
	})
	return nil
}
