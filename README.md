# Mobile Airbnb (Portfolio Fullstack)

Monorepo ini berisi:
- `backend`: Golang + Gin + GORM + JWT + PostgreSQL + WebSocket
- `mobile`: Flutter + Riverpod + Dio + Go Router + Hive

## Fitur yang sudah disiapkan

- Auth: register, login, refresh, logout
- Property: list, detail, create, update, delete
- Booking: create booking + list booking saya
- Payment: mock pay + invoice + transaction history
- Checkout gateway: mock + Midtrans config-based redirect
- Review: create + list by property
- Chat: send message + get conversation + WebSocket push
- User profile: me/update/change password/settings
- Wishlist + notifications endpoint
- Upload property image (Cloudinary jika config ada, fallback local `/uploads`)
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
- Midtrans webhook finalization
- Firebase push notification delivery real send
- Admin dashboard (web/Flutter web)
- Upload media transform (Cloudinary eager transformation)
- CI/CD deploy ke Railway/Render/Fly.io

## Endpoint tambahan fase 2

- `GET /api/v1/users/me`
- `PUT /api/v1/users/me`
- `PUT /api/v1/users/me/password`
- `GET /api/v1/users/me/settings`
- `PUT /api/v1/users/me/settings`
- `GET /api/v1/users/me/wishlist`
- `POST /api/v1/users/me/wishlist/:propertyId`
- `DELETE /api/v1/users/me/wishlist/:propertyId`
- `GET /api/v1/users/me/notifications`
- `PUT /api/v1/users/me/notifications/:notificationId/read`
- `POST /api/v1/payments/mock/pay`
- `POST /api/v1/payments/checkout`
- `GET /api/v1/payments/history`
- `GET /api/v1/payments/invoice/:bookingId`
- `POST /api/v1/files/upload/property-image`

## Manual Config Integrations

Isi file `backend/.env` (lihat `backend/.env.example`) untuk mengaktifkan provider eksternal:

- **Midtrans**: `MIDTRANS_SERVER_KEY`, `MIDTRANS_CLIENT_KEY`, `MIDTRANS_MERCHANT_ID`
- **Cloudinary**: `CLOUDINARY_CLOUD_NAME`, `CLOUDINARY_UPLOAD_PRESET` (opsional API key/secret)
- **Firebase**: `FIREBASE_PROJECT_ID`, `FIREBASE_API_KEY`

Jika config belum diisi:
- Payment tetap jalan via `mock payment`
- Upload image fallback ke local storage (`/uploads`)
- Notification tetap tersimpan di database (in-app), push external bisa diaktifkan nanti
