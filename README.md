# Mobile Airbnb (Portfolio Fullstack)

Monorepo ini berisi:
- `backend`: Golang + Gin + GORM + JWT + PostgreSQL + WebSocket
- `mobile`: Flutter + Riverpod + Dio + Go Router + Hive

## Fitur yang sudah disiapkan

- Auth: register, login, refresh, logout
- Property: list, detail, create, update, delete
- Booking: create booking + list booking saya
- Review: create + list by property
- Chat: send message + get conversation + WebSocket push
- Schema PostgreSQL lengkap + index + relasi
- Docker backend + PostgreSQL
- OpenAPI starter docs

## Struktur Backend (Clean-style Monolith)

```txt
backend/
├── cmd/api
├── internal
│   ├── config
│   ├── delivery
│   │   ├── http
│   │   └── ws
│   ├── domain
│   ├── helper
│   ├── infrastructure
│   ├── middleware
│   ├── repository
│   └── usecase
├── migrations
├── docs
└── scripts
```

## Struktur Flutter

```txt
mobile/lib/
├── config
├── models
├── providers
├── repository
├── routes
├── screens
├── services
├── shared
├── theme
└── widgets
```

## Menjalankan dengan Docker

```bash
docker compose up --build
```

API akan tersedia di `http://localhost:8080`.

## Menjalankan Backend Lokal

```bash
cd backend
cp .env.example .env
go mod tidy
go run ./cmd/api
```

## Menjalankan Flutter

```bash
cd mobile
flutter pub get
flutter run --dart-define=BASE_URL=http://10.0.2.2:8080/api/v1
```

## Dummy Account

- Host: `host@demo.com` / `password123`
- Guest: `guest@demo.com` / `password123`

> Password hash dummy disiapkan di seed SQL untuk keperluan demo portfolio.

## Rencana Pengembangan Lanjut

- OTP, forgot/reset password, Google Sign-In
- Midtrans sandbox + invoice lengkap
- Firebase push notification
- Admin dashboard (web/Flutter web)
- Upload media ke Cloudinary/MinIO
- CI/CD deploy ke Railway/Render/Fly.io
