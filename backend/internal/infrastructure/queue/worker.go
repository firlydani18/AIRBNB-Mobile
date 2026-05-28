package queue

import (
	"context"
	"encoding/json"
	"fmt"
	"log"
	"time"

	"github.com/aku/mobile-airbnb/backend/internal/config"
	"github.com/aku/mobile-airbnb/backend/internal/domain"
	"github.com/aku/mobile-airbnb/backend/internal/infrastructure/idempotency"
	amqp "github.com/rabbitmq/amqp091-go"
	"gorm.io/gorm"
)

type Workers struct {
	cfg     config.Config
	conn    *amqp.Connection
	channel *amqp.Channel
	pub     Publisher
	guard   idempotency.Guard
	db      *gorm.DB
	tracker *jobTracker
	enabled bool
}

func NewWorkers(cfg config.Config, db *gorm.DB, pub Publisher, guard idempotency.Guard) (*Workers, error) {
	if cfg.RabbitMQURL == "" {
		return &Workers{enabled: false}, nil
	}
	conn, err := amqp.Dial(cfg.RabbitMQURL)
	if err != nil {
		return nil, fmt.Errorf("worker dial rabbitmq: %w", err)
	}
	ch, err := conn.Channel()
	if err != nil {
		conn.Close()
		return nil, fmt.Errorf("worker channel: %w", err)
	}
	if err := ch.Qos(cfg.QueueWorkerPrefetch, 0, false); err != nil {
		ch.Close()
		conn.Close()
		return nil, fmt.Errorf("set qos: %w", err)
	}
	return &Workers{
		cfg:     cfg,
		conn:    conn,
		channel: ch,
		pub:     pub,
		guard:   guard,
		db:      db,
		tracker: newJobTracker(db),
		enabled: true,
	}, nil
}

func (w *Workers) Enabled() bool { return w.enabled }

func (w *Workers) Start(ctx context.Context) error {
	if !w.enabled {
		return nil
	}
	go w.cleanupLoop(ctx)
	for _, q := range []string{QueueBooking, QueuePayment, QueueNotification} {
		deliveries, err := w.channel.Consume(q, "", false, false, false, false, nil)
		if err != nil {
			return fmt.Errorf("consume %s: %w", q, err)
		}
		go w.consumeLoop(ctx, q, deliveries)
	}
	log.Printf("queue workers started")
	return nil
}

func (w *Workers) cleanupLoop(ctx context.Context) {
	if w.cfg.JobRetentionDays <= 0 || w.tracker == nil {
		return
	}
	ticker := time.NewTicker(1 * time.Hour)
	defer ticker.Stop()
	for {
		select {
		case <-ctx.Done():
			return
		case <-ticker.C:
			cutoff := time.Now().AddDate(0, 0, -w.cfg.JobRetentionDays)
			if err := w.db.Where("status IN ?", []string{JobStatusSucceeded, JobStatusDead}).
				Where("updated_at < ?", cutoff).
				Delete(&domain.BackgroundJob{}).Error; err != nil {
				log.Printf("background job cleanup failed: %v", err)
			}
		}
	}
}

func (w *Workers) consumeLoop(ctx context.Context, queueName string, deliveries <-chan amqp.Delivery) {
	for {
		select {
		case <-ctx.Done():
			return
		case d, ok := <-deliveries:
			if !ok {
				return
			}
			if err := w.processDelivery(ctx, queueName, d); err != nil {
				w.handleFailure(queueName, d, err)
				continue
			}
			_ = d.Ack(false)
		}
	}
}

func (w *Workers) processDelivery(ctx context.Context, queueName string, d amqp.Delivery) error {
	var env Envelope
	if err := json.Unmarshal(d.Body, &env); err != nil {
		return err
	}
	retries := RetryCountFromHeaders(d.Headers)
	w.tracker.markProcessing(env.IdempotencyKey, retries)
	err := w.guard.Run(ctx, env.IdempotencyKey, func() error {
		switch env.Type {
		case JobBookingCreated:
			return w.handleBookingCreated(ctx, env)
		case JobPaymentProcess:
			return w.handlePaymentProcess(ctx, env)
		case JobNotificationSend:
			return w.handleNotificationSend(env)
		default:
			return fmt.Errorf("unknown job type: %s", env.Type)
		}
	})
	if err == nil {
		w.tracker.markSucceeded(env.IdempotencyKey)
	}
	return err
}

func (w *Workers) handleFailure(queueName string, d amqp.Delivery, err error) {
	retries := RetryCountFromHeaders(d.Headers)
	if retries >= w.cfg.QueueMaxRetries {
		var env Envelope
		_ = json.Unmarshal(d.Body, &env)
		w.tracker.markDead(env.IdempotencyKey, retries, err)
		LogDLQ(queueName, retries, err)
		_ = d.Reject(false)
		return
	}
	nextRetry := retries + 1
	var env Envelope
	_ = json.Unmarshal(d.Body, &env)
	w.tracker.markFailed(env.IdempotencyKey, nextRetry, err)
	if publishErr := PublishToRetry(w.channel, queueName, d.Body, nextRetry); publishErr != nil {
		// Jika gagal publish retry, requeue delivery asli agar tidak hilang.
		_ = d.Nack(false, true)
		return
	}
	_ = d.Ack(false)
}

func (w *Workers) handleBookingCreated(ctx context.Context, env Envelope) error {
	var payload BookingCreatedPayload
	if err := json.Unmarshal(env.Payload, &payload); err != nil {
		return err
	}
	idem := fmt.Sprintf("notif-booking-%d", payload.BookingID)
	return w.pub.PublishNotification(ctx, NotificationPayload{
		UserID: payload.UserID,
		Type:   "booking",
		Title:  "Booking Created",
		Body:   "Booking kamu berhasil dibuat dan menunggu pembayaran.",
	}, idem)
}

func (w *Workers) handlePaymentProcess(ctx context.Context, env Envelope) error {
	var payload PaymentProcessPayload
	if err := json.Unmarshal(env.Payload, &payload); err != nil {
		return err
	}

	var booking domain.Booking
	if err := w.db.Where("id = ? AND user_id = ? AND deleted_at IS NULL", payload.BookingID, payload.UserID).First(&booking).Error; err != nil {
		return err
	}
	if booking.Status == "paid" {
		return nil
	}

	ref := fmt.Sprintf("ASYNC-%d-%d", booking.ID, time.Now().UnixNano())
	if err := w.db.Transaction(func(tx *gorm.DB) error {
		if err := tx.Where("booking_id = ?", booking.ID).Delete(&domain.Payment{}).Error; err != nil {
			return err
		}
		payment := &domain.Payment{
			BookingID:   booking.ID,
			Provider:    payload.Provider,
			Status:      "paid",
			ReferenceNo: ref,
			Amount:      booking.TotalAmount,
			PaidAt:      time.Now(),
		}
		if err := tx.Create(payment).Error; err != nil {
			return err
		}
		return tx.Model(&booking).Update("status", "paid").Error
	}); err != nil {
		return err
	}

	idem := fmt.Sprintf("notif-payment-%d", booking.ID)
	return w.pub.PublishNotification(ctx, NotificationPayload{
		UserID: payload.UserID,
		Type:   "payment",
		Title:  "Payment Success",
		Body:   fmt.Sprintf("Booking #%d berhasil dibayar.", booking.ID),
	}, idem)
}

func (w *Workers) handleNotificationSend(env Envelope) error {
	var payload NotificationPayload
	if err := json.Unmarshal(env.Payload, &payload); err != nil {
		return err
	}
	item := &domain.Notification{
		UserID: payload.UserID,
		Type:   payload.Type,
		Title:  payload.Title,
		Body:   payload.Body,
	}
	return w.db.Create(item).Error
}

func (w *Workers) Close() error {
	if !w.enabled {
		return nil
	}
	if w.channel != nil {
		_ = w.channel.Close()
	}
	if w.conn != nil {
		return w.conn.Close()
	}
	return nil
}
