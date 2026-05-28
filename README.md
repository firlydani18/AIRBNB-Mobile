# Mobile Airbnb

Monorepo aplikasi mobile booking properti ala Airbnb dengan backend Go dan aplikasi Flutter.

## Detail Project

### Stack Utama
- **Backend**: Go, Gin, GORM, PostgreSQL, JWT, WebSocket
- **Mobile App**: Flutter, Riverpod, Dio, Go Router, Hive
- **Infra pendukung**: Redis (rate limiting + idempotency), RabbitMQ (queue worker + retry + DLQ)

### Fitur Inti
- Autentikasi: register, login, refresh token, logout
- Property: list, detail, create, update, delete
- Booking: create booking dan riwayat booking
- Payment: mock payment, checkout flow, invoice, history
- Chat real-time: REST + WebSocket
- User area: profile, settings, wishlist, notifications
- Upload gambar properti: Cloudinary (jika dikonfigurasi) atau fallback local `/uploads`
- Admin queue monitor: statistik queue, daftar job, detail job, retry job

### Reliability & Observability
- DB connection pooling
- HTTP timeout dan graceful shutdown
- Request ID + structured request log
- Prometheus metrics endpoint
- Distributed rate limiter berbasis Redis (fallback in-memory)
- Queue worker end-to-end dengan retry, DLQ, idempotency key

### Struktur Folder

```txt
backend/
|- cmd/api
|- internal
|  |- config
|  |- delivery
|  |- domain
|  |- infrastructure
|  |- middleware
|  |- repository
|  `- usecase
|- docs
|- migrations
`- scripts

mobile/lib/
|- config
|- core
|- models
|- providers
|- repository
|- routes
|- screens
|- services
|- shared
|- theme
`- widgets
```

## Guide Menjalankan Project

### 1) Jalankan dengan Docker (disarankan)

```bash
docker compose up --build
```

Service utama:
- Backend API: `http://localhost:8080`
- RabbitMQ UI: `http://localhost:15672`

Health & metrics endpoint:
- `GET /health`
- `GET /ready`
- `GET /metrics`

### 2) Jalankan Backend secara lokal

```bash
cd backend
cp .env.example .env
go mod tidy
go run ./cmd/api
```

### 3) Jalankan Mobile Flutter

```bash
cd mobile
flutter pub get
flutter run --dart-define=BASE_URL=http://10.0.2.2:8080/api/v1
```

> Untuk emulator Android gunakan `10.0.2.2`. Jika pakai device fisik, ganti `BASE_URL` ke IP lokal laptop.

## Konfigurasi Environment

Copy dari `backend/.env.example` lalu sesuaikan nilai di `backend/.env`.

### Wajib untuk local/dev
- `APP_ENV`
- `APP_PORT`
- `DATABASE_URL`
- `JWT_SECRET`

### Queue, limiter, dan reliability
- `REDIS_URL`
- `RABBITMQ_URL`
- `RATE_LIMIT_PER_MIN`
- `QUEUE_WORKER_PREFETCH`
- `QUEUE_MAX_RETRIES`
- `QUEUE_RETRY_DELAY_MS`
- `IDEMPOTENCY_TTL_HOURS`
- `JOB_RETENTION_DAYS`
- `DB_MAX_OPEN_CONNS`
- `DB_MAX_IDLE_CONNS`
- `DB_CONN_MAX_LIFETIME_MIN`
- `DB_CONN_MAX_IDLE_TIME_MIN`
- `HTTP_READ_TIMEOUT_SEC`
- `HTTP_WRITE_TIMEOUT_SEC`
- `HTTP_IDLE_TIMEOUT_SEC`

### Integrasi eksternal (opsional)
- Midtrans: `MIDTRANS_SERVER_KEY`, `MIDTRANS_CLIENT_KEY`, `MIDTRANS_MERCHANT_ID`
- Cloudinary: `CLOUDINARY_CLOUD_NAME`, `CLOUDINARY_UPLOAD_PRESET` (opsional key/secret)
- Firebase: `FIREBASE_PROJECT_ID`, `FIREBASE_API_KEY`

Jika belum diisi:
- Payment tetap bisa lewat mode mock
- Upload image pakai local storage
- Notifikasi tetap tersimpan di database (in-app)

## Akun Dummy

- Host: `host@demo.com` / `password123`
- Guest: `guest@demo.com` / `password123`

## Dokumentasi API

- OpenAPI: `backend/docs/openapi.yaml`

## Troubleshooting Singkat

- Jika backend gagal konek database, cek `DATABASE_URL` dan service `db` di Docker.
- Jika queue tidak jalan, cek `RABBITMQ_URL` dan status service RabbitMQ.
- Jika kena rate limit terlalu cepat, sesuaikan `RATE_LIMIT_PER_MIN`.
