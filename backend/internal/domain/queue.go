package domain

import (
	"time"
)

type Queue struct {
	ID             int64      `json:"id"`
	CategoryID     int        `json:"category_id"`
	QueueNumber    string     `json:"queue_number"`
	SequenceNumber int        `json:"sequence_number"`
	Status         string     `json:"status"` // waiting, called, completed, skipped
	LoketNumber    *string    `json:"loket_number"`
	CalledAt       *time.Time `json:"called_at"`
	CreatedAt      time.Time  `json:"created_at"`
}

type QueueRepository interface {
	MasterDataRepository
	Create(queue *Queue) error
	GetCategoryByID(id int) (*Category, error)
	CountQueuesToday(categoryID int) (int, error)
	ListWaitingQueuesToday() ([]*Queue, error)
	ListCalledQueuesToday() ([]*Queue, error)
	ListRecentCalledQueuesToday() ([]*Queue, error)
	GetLatestSequenceToday(categoryID int) (int, error)
	UpdateStatus(id int64, status string, loket string) error
	ClaimNextQueue(loket string) (*Queue, []*Queue, error)
	GetQueueByID(id int64) (*Queue, error)
}

type QueueUseCase interface {
	CreateQueue(categoryID int, prefix string) (*Queue, error)
	ListWaitingQueuesToday() ([]*Queue, error)
	ListCalledQueuesToday() ([]*Queue, error)
	ListRecentCalledQueuesToday() ([]*Queue, error)
	CallQueue(id int64, loket string) error
	CallNextQueue(loket string) (*Queue, error)
	UpdateQueueStatus(id int64, status string) error
}
