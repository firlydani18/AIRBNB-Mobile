package queue

import (
	"time"

	"github.com/aku/mobile-airbnb/backend/internal/domain"
	"gorm.io/gorm"
	"gorm.io/gorm/clause"
)

const (
	JobStatusQueued     = "queued"
	JobStatusProcessing = "processing"
	JobStatusSucceeded  = "succeeded"
	JobStatusFailed     = "failed"
	JobStatusDead       = "dead"
)

type jobTracker struct {
	db *gorm.DB
}

func newJobTracker(db *gorm.DB) *jobTracker {
	if db == nil {
		return nil
	}
	return &jobTracker{db: db}
}

func (t *jobTracker) upsertQueued(idem, jobType, queueName string, payload []byte) {
	if t == nil || idem == "" {
		return
	}
	item := domain.BackgroundJob{
		IdempotencyKey: idem,
		JobType:        jobType,
		QueueName:      queueName,
		Status:         JobStatusQueued,
		Payload:        string(payload),
	}
	_ = t.db.Clauses(clause.OnConflict{
		Columns:   []clause.Column{{Name: "idempotency_key"}},
		DoUpdates: clause.AssignmentColumns([]string{"status", "job_type", "queue_name", "payload", "updated_at"}),
	}).Create(&item).Error
}

func (t *jobTracker) markProcessing(idem string, attempts int) {
	if t == nil || idem == "" {
		return
	}
	_ = t.db.Model(&domain.BackgroundJob{}).
		Where("idempotency_key = ?", idem).
		Updates(map[string]any{
			"status":   JobStatusProcessing,
			"attempts": attempts,
		}).Error
}

func (t *jobTracker) markSucceeded(idem string) {
	if t == nil || idem == "" {
		return
	}
	now := time.Now()
	_ = t.db.Model(&domain.BackgroundJob{}).
		Where("idempotency_key = ?", idem).
		Updates(map[string]any{
			"status":       JobStatusSucceeded,
			"last_error":   "",
			"processed_at": &now,
		}).Error
}

func (t *jobTracker) markFailed(idem string, attempts int, err error) {
	if t == nil || idem == "" {
		return
	}
	_ = t.db.Model(&domain.BackgroundJob{}).
		Where("idempotency_key = ?", idem).
		Updates(map[string]any{
			"status":     JobStatusFailed,
			"attempts":   attempts,
			"last_error": errString(err),
		}).Error
}

func (t *jobTracker) markDead(idem string, attempts int, err error) {
	if t == nil || idem == "" {
		return
	}
	_ = t.db.Model(&domain.BackgroundJob{}).
		Where("idempotency_key = ?", idem).
		Updates(map[string]any{
			"status":     JobStatusDead,
			"attempts":   attempts,
			"last_error": errString(err),
		}).Error
}

func errString(err error) string {
	if err == nil {
		return ""
	}
	return err.Error()
}
