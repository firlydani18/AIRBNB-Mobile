package handler

import (
	"context"
	"net/http"
	"strconv"

	"github.com/aku/mobile-airbnb/backend/internal/domain"
	"github.com/aku/mobile-airbnb/backend/internal/helper"
	"github.com/aku/mobile-airbnb/backend/internal/infrastructure/queue"
	"github.com/gin-gonic/gin"
	"gorm.io/gorm"
)

type AdminHandler struct {
	db  *gorm.DB
	pub queue.Publisher
}

func NewAdminHandler(db *gorm.DB, pub queue.Publisher) *AdminHandler {
	return &AdminHandler{db: db, pub: pub}
}

// QueueStats mengembalikan statistik queue main/retry/dlq.
func (h *AdminHandler) QueueStats(c *gin.Context) {
	stats, err := h.pub.QueueStats(context.Background())
	if err != nil {
		helper.Error(c, http.StatusServiceUnavailable, err.Error())
		return
	}
	helper.Success(c, http.StatusOK, stats)
}

// ListJobs menampilkan job async yang tercatat di database.
func (h *AdminHandler) ListJobs(c *gin.Context) {
	limit, _ := strconv.Atoi(c.DefaultQuery("limit", "50"))
	offset, _ := strconv.Atoi(c.DefaultQuery("offset", "0"))
	if limit <= 0 || limit > 200 {
		limit = 50
	}
	if offset < 0 {
		offset = 0
	}
	status := c.Query("status")

	q := h.db.Model(&domain.BackgroundJob{}).Order("created_at DESC").Limit(limit).Offset(offset)
	if status != "" {
		q = q.Where("status = ?", status)
	}

	var items []domain.BackgroundJob
	if err := q.Find(&items).Error; err != nil {
		helper.Error(c, http.StatusInternalServerError, err.Error())
		return
	}
	helper.Success(c, http.StatusOK, items)
}

// GetJob menampilkan detail satu job berdasarkan idempotency key.
func (h *AdminHandler) GetJob(c *gin.Context) {
	key := c.Param("idempotencyKey")
	if key == "" {
		helper.Error(c, http.StatusBadRequest, "idempotencyKey is required")
		return
	}
	var item domain.BackgroundJob
	if err := h.db.Where("idempotency_key = ?", key).First(&item).Error; err != nil {
		helper.Error(c, http.StatusNotFound, "job not found")
		return
	}
	helper.Success(c, http.StatusOK, item)
}

// RetryJob mem-publish ulang job failed/dead ke queue utama.
func (h *AdminHandler) RetryJob(c *gin.Context) {
	key := c.Param("idempotencyKey")
	if key == "" {
		helper.Error(c, http.StatusBadRequest, "idempotencyKey is required")
		return
	}

	var item domain.BackgroundJob
	if err := h.db.Where("idempotency_key = ?", key).First(&item).Error; err != nil {
		helper.Error(c, http.StatusNotFound, "job not found")
		return
	}
	if item.Status != queue.JobStatusFailed && item.Status != queue.JobStatusDead {
		helper.Error(c, http.StatusBadRequest, "only failed/dead jobs can be retried")
		return
	}

	if err := h.pub.ReplayJob(context.Background(), item.JobType, item.IdempotencyKey, []byte(item.Payload)); err != nil {
		helper.Error(c, http.StatusServiceUnavailable, err.Error())
		return
	}
	helper.Success(c, http.StatusAccepted, gin.H{
		"message":         "job requeued",
		"idempotency_key": item.IdempotencyKey,
		"job_type":        item.JobType,
	})
}
