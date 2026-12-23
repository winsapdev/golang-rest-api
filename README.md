# Golang REST API dengan Gin dan GORM

REST API sederhana untuk mengelola data Todo. Project ini dibangun dengan [Gin](https://gin-gonic.com/) sebagai HTTP framework dan [GORM](https://gorm.io/) sebagai ORM untuk koneksi ke MySQL.

> Project ini menggunakan database MySQL dan secara otomatis menjalankan `AutoMigrate` pada tabel Todo saat aplikasi dijalankan.

## Daftar Isi

- [Fitur](#fitur)
- [Teknologi](#teknologi)
- [Struktur Project](#struktur-project)
- [Prasyarat](#prasyarat)
- [Instalasi](#instalasi)
- [Konfigurasi Environment](#konfigurasi-environment)
- [Menjalankan Aplikasi](#menjalankan-aplikasi)
- [API Reference](#api-reference)
- [Contoh Request](#contoh-request)
- [Contoh Response](#contoh-response)
- [Database](#database)
- [Pengembangan](#pengembangan)
- [Troubleshooting](#troubleshooting)

## Fitur

- Membuat Todo
- Melihat seluruh Todo
- Melihat Todo berdasarkan ID
- Memperbarui Todo
- Menghapus Todo
- Validasi payload request
- Konfigurasi aplikasi melalui environment variable
- Migrasi tabel database otomatis
- Konfigurasi MySQL dengan karakter `utf8mb4`

## Teknologi

| Komponen | Teknologi |
| --- | --- |
| Bahasa | Go 1.27.5 |
| HTTP Framework | Gin |
| ORM | GORM |
| Database | MySQL |
| Environment Loader | godotenv |

## Struktur Project

```text
learn-gin/
├── cmd/
│   └── api/
│       └── main.go     # Entry point aplikasi
├── internal/
│   ├── config/
│   │   ├── config.go       # Pembacaan dan validasi environment variable
│   │   └── database.go     # Inisialisasi koneksi MySQL dengan GORM
│   ├── todo/
│   │   ├── entity.go
│   │   ├── repository.go
│   │   ├── dto.go
│   │   └── service.go
│   ├── repository/
│   │   └── todo_gorm.go
│   └── http/
│       ├── routes.go
│       └── handler/
│           └── todo_handler.go
├── .env.example
├── .gitignore
├── go.mod
├── go.sum
└── test.http           # Contoh request untuk VS Code REST Client
```

## Prasyarat

Pastikan perangkat telah memiliki:

- Go 1.27.5 atau versi yang kompatibel
- MySQL 8 atau versi MySQL yang kompatibel
- Git

## Instalasi

### 1. Clone repository

```bash
git clone https://github.com/winsapdev/golang-rest-api.git
cd golang-rest-api
```

### 2. Buat database MySQL

Contoh:

```sql
CREATE DATABASE learn_golang
  CHARACTER SET utf8mb4
  COLLATE utf8mb4_unicode_ci;
```

### 3. Buat file environment

Salin `.env.example` menjadi `.env`:

```powershell
Copy-Item .env.example .env
```

Sesuaikan nilai variabel di dalam file `.env`.

### 4. Unduh dependency

```bash
go mod download
```

## Konfigurasi Environment

Contoh `.env.example`:

```env
APP_PORT=8080
GIN_MODE=debug

DB_HOST=127.0.0.1
DB_PORT=3306
DB_USER=
DB_PASSWORD=
DB_NAME=
```

| Variable | Wajib | Default | Deskripsi |
| --- | :---: | --- | --- |
| `APP_PORT` | Tidak | `8080` | Port HTTP server; harus bernilai `1-65535` |
| `GIN_MODE` | Tidak | `debug` | Mode Gin: `debug`, `release`, atau `test` |
| `DB_HOST` | Ya | - | Host server MySQL |
| `DB_PORT` | Tidak | `3306` | Port MySQL; harus bernilai `1-65535` |
| `DB_USER` | Ya | - | Username MySQL |
| `DB_PASSWORD` | Tidak | kosong | Password MySQL |
| `DB_NAME` | Ya | - | Nama database MySQL |

Environment variable dari sistem dapat digunakan sebagai pengganti atau pelengkap nilai yang ada di `.env`.

## Menjalankan Aplikasi

Jalankan aplikasi dengan:

```bash
go run ./cmd/api
```

Aplikasi akan:

1. Memuat dan memvalidasi konfigurasi.
2. Membuka koneksi ke MySQL.
3. Menjalankan migrasi GORM model `Todo`.
4. Menjalankan server pada `http://localhost:<APP_PORT>`.

Contoh output dengan konfigurasi default:

```text
http://localhost:8080
```

## API Reference

Base URL:

```text
http://localhost:8080
```

| Method | Endpoint | Deskripsi |
| --- | --- | --- |
| `GET` | `/todo` | Mendapatkan seluruh Todo |
| `GET` | `/todo/:id` | Mendapatkan satu Todo berdasarkan ID |
| `POST` | `/todo` | Membuat Todo baru |
| `PUT` | `/todo/:id` | Memperbarui seluruh field Todo |
| `DELETE` | `/todo/:id` | Menghapus Todo berdasarkan ID |

### Payload `Todo`

| Field | Tipe | Wajib saat Create/Update | Aturan |
| --- | --- | :---: | --- |
| `task` | `string` | Ya | Tidak boleh kosong setelah dipotong spasi; maksimal 120 karakter |
| `description` | `string` | Tidak | Maksimal 1000 karakter |
| `done` | `boolean` | Tidak | Nilai default dari JSON adalah `false` |

## Contoh Request

### Membuat Todo

```bash
curl.exe -X POST "http://localhost:8080/todo" ^
  -H "Content-Type: application/json" ^
  -d "{\"task\":\"Belajar Gin\",\"description\":\"Membuat REST API\",\"done\":false}"
```

### Mendapatkan seluruh Todo

```bash
curl.exe "http://localhost:8080/todo"
```

### Mendapatkan Todo berdasarkan ID

```bash
curl.exe "http://localhost:8080/todo/1"
```

### Memperbarui Todo

```bash
curl.exe -X PUT "http://localhost:8080/todo/1" ^
  -H "Content-Type: application/json" ^
  -d "{\"task\":\"Belajar Gin dan GORM\",\"description\":\"REST API sudah selesai\",\"done\":true}"
```

### Menghapus Todo

```bash
curl.exe -X DELETE "http://localhost:8080/todo/1"
```

## Contoh Response

### `POST /todo`

Status: `201 Created`

```json
{
  "ID": 1,
  "CreatedAt": "2026-12-23T14:22:06+07:00",
  "UpdatedAt": "2026-12-23T14:22:06+07:00",
  "DeletedAt": null,
  "task": "Belajar Gin",
  "description": "Membuat REST API",
  "done": false
}
```

### `GET /todo`

Status: `200 OK`

```json
[
  {
    "task": "Belajar Gin",
    "description": "Membuat REST API",
    "done": false,
    "created_at": "2026-12-23T14:22:06+07:00"
  }
]
```

### `GET /todo/:id`

Status: `200 OK`

```json
{
  "task": "Belajar Gin",
  "description": "Membuat REST API",
  "done": false,
  "created_at": "2026-12-23T14:22:06+07:00"
}
```

### `DELETE /todo/:id`

Status: `200 OK`

```json
{
  "message": "todo deleted"
}
```

### Contoh Error

Task kosong:

```json
{
  "error": "task must not be blank"
}
```

Todo tidak ditemukan:

```json
{
  "message": "not found"
}
```

## Database

Model `Todo` menggunakan `gorm.Model`, sehingga tabel akan memiliki kolom berikut:

| Kolom | Tipe | Keterangan |
| --- | --- | --- |
| `id` | unsigned bigint | Primary key |
| `created_at` | datetime | Waktu pembuatan |
| `updated_at` | datetime | Waktu pembaruan terakhir |
| `deleted_at` | datetime | Nullable; digunakan untuk soft delete |
| `task` | varchar | Nama atau isi Todo |
| `description` | varchar | Deskripsi Todo |
| `done` | boolean | Status penyelesaian |

GORM melakukan soft delete. Data yang dihapus tidak benar-benar hilang dari database dan diberi nilai pada `deleted_at`.

## Pengembangan

Format source code:

```bash
gofmt -w .
```

Periksa dependency dan build aplikasi:

```bash
go mod tidy
go test ./...
go build ./cmd/api
```

File `test.http` dapat digunakan bersama ekstensi REST Client di VS Code untuk mencoba endpoint API secara cepat.

## Troubleshooting

### Required environment variable belum diset

Pastikan nilai berikut tersedia di `.env` atau environment sistem:

- `DB_HOST`
- `DB_USER`
- `DB_NAME`

### Koneksi MySQL gagal

Periksa hal berikut:

- Service MySQL sedang berjalan.
- `DB_HOST`, `DB_PORT`, `DB_USER`, dan `DB_PASSWORD` sudah benar.
- Database pada `DB_NAME` sudah dibuat.
- User MySQL memiliki akses ke database.

### Port aplikasi tidak dapat digunakan

Ubah `APP_PORT` pada `.env`, lalu jalankan ulang aplikasi:

```env
APP_PORT=8081
```

## Lisensi

Tambahkan lisensi project bila repository akan dipublikasikan.
