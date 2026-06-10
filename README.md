# Backend TCL

Backend TCL adalah REST API sederhana untuk autentikasi dan manajemen task. Project ini dibuat dengan Go, Gin, GORM, MySQL, dan JWT.

## Prasyarat

Pastikan sudah terpasang:

- Go
- MySQL
- `migrate` CLI, opsional tetapi direkomendasikan untuk menjalankan file migration

Install `migrate` CLI jika belum ada:

```bash
go install -tags 'mysql' github.com/golang-migrate/migrate/v4/cmd/migrate@latest
```

Pastikan binary Go dapat dipanggil dari terminal. Biasanya path-nya ada di `$(go env GOPATH)/bin`.

## Konfigurasi Environment

Salin file contoh environment:

```bash
cp .env.example .env
```

Isi `.env` sesuai konfigurasi lokal:

```env
APP_HOST=0.0.0.0
APP_PORT=8080

DB_HOST=127.0.0.1
DB_PORT=3306
DB_USER=root
DB_PASSWORD=
DB_NAME=backend_tcl

JWT_SECRET=change-this-secret
JWT_ACCESS_EXPIRED_MINUTE=60
JWT_REFRESH_EXPIRED_DAY=7
```

## Siapkan Database

Buat database MySQL sesuai nilai `DB_NAME` di `.env`:

```sql
CREATE DATABASE backend_tcl CHARACTER SET utf8mb4 COLLATE utf8mb4_unicode_ci;
```

Atau lewat terminal:

```bash
mysql -u root -p -e "CREATE DATABASE backend_tcl CHARACTER SET utf8mb4 COLLATE utf8mb4_unicode_ci;"
```

## Jalankan Migration

Migration berada di folder `migrations/` dan memiliki pasangan file `.up.sql` dan `.down.sql`.

Jalankan migration dengan `migrate` CLI:

```bash
migrate -path migrations -database "mysql://root:password@tcp(127.0.0.1:3306)/backend_tcl?multiStatements=true" up
```

Sesuaikan `root`, `password`, host, port, dan nama database dengan isi `.env`.

Untuk rollback 1 migration terakhir:

```bash
migrate -path migrations -database "mysql://root:password@tcp(127.0.0.1:3306)/backend_tcl?multiStatements=true" down 1
```

Jika tidak memakai `migrate` CLI, jalankan file SQL secara manual sesuai urutan nomor:

```bash
mysql -u root -p backend_tcl < migrations/000001_create_users_table.up.sql
mysql -u root -p backend_tcl < migrations/000002_create_tasks_table.up.sql
mysql -u root -p backend_tcl < migrations/000003_create_refresh_token_table.up.sql
mysql -u root -p backend_tcl < migrations/000004_create_blacklisted_tokens_table.up.sql
```

## Jalankan Seeder

Seeder akan membuat user awal dan contoh data task.

```bash
go run ./cmd/seed
```

Data login bawaan:

| Role | Email | Password |
| --- | --- | --- |
| admin | `admin@example.com` | `password123` |
| user | `user@example.com` | `password123` |

Task contoh dibuat untuk user `user@example.com`.

## Jalankan Project

Rapikan dependency terlebih dahulu:

```bash
go mod tidy
```

Jalankan server:

```bash
go run .
```

Secara default aplikasi berjalan di:

```text
http://localhost:8080
```

Jika `APP_PORT` di `.env` diubah, gunakan port tersebut.

## Dokumentasi Postman

Dokumentasi API untuk Postman tersedia di folder `document-postman/`:

- `document-postman/Task App - TCL.postman_collection.json`
- `document-postman/Task App -TCL.postman_environment.json`

Cara menggunakan:

1. Buka Postman.
2. Import file collection `Task App - TCL.postman_collection.json`.
3. Import file environment `Task App -TCL.postman_environment.json`.
4. Pilih environment tersebut di Postman.
5. Pastikan server sudah berjalan, lalu jalankan request dari collection.

## Endpoint Utama

Prefix semua endpoint adalah `/api`.

### Auth

- `POST /api/auth/register`
- `POST /api/auth/login`
- `POST /api/auth/refresh`
- `POST /api/auth/logout`, wajib Bearer token

Contoh login:

```bash
curl -X POST http://localhost:8080/api/auth/login \
  -H "Content-Type: application/json" \
  -d '{"email":"user@example.com","password":"password123"}'
```

### Profile

- `GET /api/profile`, wajib Bearer token

### Tasks

Semua endpoint task wajib Bearer token.

- `GET /api/tasks`
- `GET /api/tasks?page=1&limit=10&search=golang`
- `GET /api/tasks/:id`
- `POST /api/tasks`
- `PUT /api/tasks/:id`
- `DELETE /api/tasks/:id`

Contoh membuat task:

```bash
curl -X POST http://localhost:8080/api/tasks \
  -H "Content-Type: application/json" \
  -H "Authorization: Bearer ACCESS_TOKEN" \
  -d '{"title":"Belajar migration","description":"Menjalankan migration database","status":"Pending"}'
```

Nilai `status` yang valid adalah `Pending` atau `Done`.

## Perintah Development

```bash
go fmt ./...
go vet ./...
go test ./...
```
