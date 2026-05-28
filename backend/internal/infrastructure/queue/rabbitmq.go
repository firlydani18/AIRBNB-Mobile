package queue

import (
	"context"
	"encoding/json"
	"fmt"
	"log"
	"time"

	"github.com/aku/mobile-airbnb/backend/internal/config"
	amqp "github.com/rabbitmq/amqp091-go"
	"gorm.io/gorm"
)

const (
	ExchangeMain  = "mobile_airbnb.events"
	ExchangeRetry = "mobile_airbnb.retry"
	ExchangeDLQ   = "mobile_airbnb.dlq"

	QueueBooking      = "booking.jobs"
	QueuePayment      = "payment.jobs"
	QueueNotification = "notification.jobs"

	JobBookingCreated   = "booking.created"
	JobPaymentProcess   = "payment.process"
	JobNotificationSend = "notification.send"
)

type Envelope struct {
	Type           string          `json:"type"`
	IdempotencyKey string          `json:"idempotency_key"`
	Payload        json.RawMessage `json:"payload"`
	CreatedAt      time.Time       `json:"created_at"`
}

type BookingCreatedPayload struct {
	BookingID uint `json:"booking_id"`
	UserID    uint `json:"user_id"`
}

type PaymentProcessPayload struct {
	BookingID uint   `json:"booking_id"`
	UserID    uint   `json:"user_id"`
	Provider  string `json:"provider"`
}

type NotificationPayload struct {
	UserID uint   `json:"user_id"`
	Type   string `json:"type"`
	Title  string `json:"title"`
	Body   string `json:"body"`
}

type Publisher interface {
	Enabled() bool
	Close() error
	PublishBookingCreated(ctx context.Context, payload BookingCreatedPayload, idempotencyKey string) error
	PublishPaymentProcess(ctx context.Context, payload PaymentProcessPayload, idempotencyKey string) error
	PublishNotification(ctx context.Context, payload NotificationPayload, idempotencyKey string) error
	ReplayJob(ctx context.Context, jobType, idempotencyKey string, payload []byte) error
	QueueStats(ctx context.Context) (map[string]QueueStat, error)
}

type QueueStat struct {
	Messages  int `json:"messages"`
	Consumers int `json:"consumers"`
}

type rabbitPublisher struct {
	cfg     config.Config
	conn    *amqp.Connection
	channel *amqp.Channel
	enabled bool
	tracker *jobTracker
}

type noopPublisher struct{}

func NewPublisher(cfg config.Config, db *gorm.DB) (Publisher, error) {
	if cfg.RabbitMQURL == "" {
		return &noopPublisher{}, nil
	}

	conn, err := amqp.Dial(cfg.RabbitMQURL)
	if err != nil {
		return nil, fmt.Errorf("dial rabbitmq: %w", err)
	}
	ch, err := conn.Channel()
	if err != nil {
		conn.Close()
		return nil, fmt.Errorf("rabbit channel: %w", err)
	}

	pub := &rabbitPublisher{
		cfg:     cfg,
		conn:    conn,
		channel: ch,
		enabled: true,
		tracker: newJobTracker(db),
	}
	if err := pub.declareTopology(); err != nil {
		pub.Close()
		return nil, err
	}
	return pub, nil
}

func (p *rabbitPublisher) Enabled() bool { return p.enabled }
func (n *noopPublisher) Enabled() bool   { return false }

func (p *rabbitPublisher) declareTopology() error {
	for _, ex := range []string{ExchangeMain, ExchangeRetry, ExchangeDLQ} {
		if err := p.channel.ExchangeDeclare(ex, "direct", true, false, false, false, nil); err != nil {
			return fmt.Errorf("declare exchange %s: %w", ex, err)
		}
	}
	for _, q := range []string{QueueBooking, QueuePayment, QueueNotification} {
		if err := p.declareQueueSet(q); err != nil {
			return err
		}
	}
	return nil
}

func (p *rabbitPublisher) declareQueueSet(name string) error {
	mainArgs := amqp.Table{
		"x-dead-letter-exchange":    ExchangeDLQ,
		"x-dead-letter-routing-key": name,
	}
	if _, err := p.channel.QueueDeclare(name, true, false, false, false, mainArgs); err != nil {
		return fmt.Errorf("declare queue %s: %w", name, err)
	}
	if err := p.channel.QueueBind(name, name, ExchangeMain, false, nil); err != nil {
		return fmt.Errorf("bind main queue %s: %w", name, err)
	}

	retryName := name + ".retry"
	retryArgs := amqp.Table{
		"x-message-ttl":             int32(p.cfg.QueueRetryDelayMs),
		"x-dead-letter-exchange":    ExchangeMain,
		"x-dead-letter-routing-key": name,
	}
	if _, err := p.channel.QueueDeclare(retryName, true, false, false, false, retryArgs); err != nil {
		return fmt.Errorf("declare retry queue %s: %w", retryName, err)
	}
	if err := p.channel.QueueBind(retryName, name, ExchangeRetry, false, nil); err != nil {
		return fmt.Errorf("bind retry queue %s: %w", retryName, err)
	}

	dlqName := name + ".dlq"
	if _, err := p.channel.QueueDeclare(dlqName, true, false, false, false, nil); err != nil {
		return fmt.Errorf("declare dlq %s: %w", dlqName, err)
	}
	if err := p.channel.QueueBind(dlqName, name, ExchangeDLQ, false, nil); err != nil {
		return fmt.Errorf("bind dlq %s: %w", dlqName, err)
	}
	return nil
}

func (p *rabbitPublisher) publish(ctx context.Context, queueName, jobType, idem string, payload any) error {
	bodyPayload, err := json.Marshal(payload)
	if err != nil {
		return err
	}
	env := Envelope{
		Type:           jobType,
		IdempotencyKey: idem,
		Payload:        bodyPayload,
		CreatedAt:      time.Now().UTC(),
	}
	body, err := json.Marshal(env)
	if err != nil {
		return err
	}
	p.tracker.upsertQueued(idem, jobType, queueName, bodyPayload)

	err = p.channel.PublishWithContext(ctx, ExchangeMain, queueName, false, false, amqp.Publishing{
		ContentType:  "application/json",
		DeliveryMode: amqp.Persistent,
		Body:         body,
		Timestamp:    time.Now(),
	})
	if err != nil {
		p.tracker.markFailed(idem, 0, err)
		return err
	}
	return nil
}

func (p *rabbitPublisher) PublishBookingCreated(ctx context.Context, payload BookingCreatedPayload, idem string) error {
	return p.publish(ctx, QueueBooking, JobBookingCreated, idem, payload)
}

func (p *rabbitPublisher) PublishPaymentProcess(ctx context.Context, payload PaymentProcessPayload, idem string) error {
	return p.publish(ctx, QueuePayment, JobPaymentProcess, idem, payload)
}

func (p *rabbitPublisher) PublishNotification(ctx context.Context, payload NotificationPayload, idem string) error {
	return p.publish(ctx, QueueNotification, JobNotificationSend, idem, payload)
}

func (p *rabbitPublisher) ReplayJob(ctx context.Context, jobType, idem string, payload []byte) error {
	var payloadAny any
	switch jobType {
	case JobBookingCreated:
		var pld BookingCreatedPayload
		if err := json.Unmarshal(payload, &pld); err != nil {
			return err
		}
		payloadAny = pld
	case JobPaymentProcess:
		var pld PaymentProcessPayload
		if err := json.Unmarshal(payload, &pld); err != nil {
			return err
		}
		payloadAny = pld
	case JobNotificationSend:
		var pld NotificationPayload
		if err := json.Unmarshal(payload, &pld); err != nil {
			return err
		}
		payloadAny = pld
	default:
		return fmt.Errorf("unknown job type for replay: %s", jobType)
	}

	queueName, err := queueByJobType(jobType)
	if err != nil {
		return err
	}
	return p.publish(ctx, queueName, jobType, idem, payloadAny)
}

func (p *rabbitPublisher) Close() error {
	if p.channel != nil {
		_ = p.channel.Close()
	}
	if p.conn != nil {
		return p.conn.Close()
	}
	return nil
}

func (n *noopPublisher) Close() error { return nil }

func (n *noopPublisher) PublishBookingCreated(context.Context, BookingCreatedPayload, string) error {
	return nil
}
func (n *noopPublisher) PublishPaymentProcess(context.Context, PaymentProcessPayload, string) error {
	return nil
}
func (n *noopPublisher) PublishNotification(context.Context, NotificationPayload, string) error {
	return nil
}
func (n *noopPublisher) ReplayJob(context.Context, string, string, []byte) error { return nil }

func (p *rabbitPublisher) QueueStats(ctx context.Context) (map[string]QueueStat, error) {
	stats := map[string]QueueStat{}
	for _, qn := range []string{
		QueueBooking, QueueBooking + ".retry", QueueBooking + ".dlq",
		QueuePayment, QueuePayment + ".retry", QueuePayment + ".dlq",
		QueueNotification, QueueNotification + ".retry", QueueNotification + ".dlq",
	} {
		q, err := p.channel.QueueInspect(qn)
		if err != nil {
			return nil, err
		}
		stats[qn] = QueueStat{
			Messages:  q.Messages,
			Consumers: q.Consumers,
		}
	}
	_ = ctx
	return stats, nil
}

func (n *noopPublisher) QueueStats(context.Context) (map[string]QueueStat, error) {
	return map[string]QueueStat{}, nil
}

func RetryCountFromHeaders(headers amqp.Table) int {
	if headers == nil {
		return 0
	}
	val, ok := headers["x-retry-count"]
	if !ok {
		return 0
	}
	switch t := val.(type) {
	case int32:
		return int(t)
	case int64:
		return int(t)
	case int:
		return t
	default:
		return 0
	}
}

func PublishToRetry(ch *amqp.Channel, queueName string, body []byte, nextRetry int) error {
	return ch.PublishWithContext(context.Background(), ExchangeRetry, queueName, false, false, amqp.Publishing{
		ContentType:  "application/json",
		DeliveryMode: amqp.Persistent,
		Headers: amqp.Table{
			"x-retry-count": int32(nextRetry),
		},
		Body:      body,
		Timestamp: time.Now(),
	})
}

func LogDLQ(queueName string, retries int, err error) {
	log.Printf("job moved to DLQ queue=%s retries=%d err=%v", queueName, retries, err)
}

func queueByJobType(jobType string) (string, error) {
	switch jobType {
	case JobBookingCreated:
		return QueueBooking, nil
	case JobPaymentProcess:
		return QueuePayment, nil
	case JobNotificationSend:
		return QueueNotification, nil
	default:
		return "", fmt.Errorf("unknown job type: %s", jobType)
	}
}
