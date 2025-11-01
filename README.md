# Backend
## Article Service (Golang + Gin + GORM)

## Deskripsi
Aplikasi ini adalah REST API sederhana untuk mengelola artikel (Post Article) menggunakan Golang, Gin, dan GORM dengan database MySQL.
Fitur utama meliputi pembuatan, pembacaan, pembaruan, dan penghapusan artikel.

## 1. Persyaratan
Sebelum menjalankan aplikasi, pastikan hal berikut sudah terpasang di sistem Anda:
- Go versi 1.20 atau lebih baru
- MySQL versi 5.7 atau lebih baru
- (Opsional) Postman untuk pengujian API

## 2. Struktur Folder
```
article_service/
│
├── main.go
├── go.mod
├── config/config.go
├── database/database.go
├── handlers/post_handler.go
├── models/post.go
├── utils/validator.go
├── migration/create_table.sql
└── postman_collection.json
```

## 3. Setup Database
1. Buat database baru di MySQL dengan nama `article`:
   ```sql
   CREATE DATABASE article;
   ```
2. Jika ingin membuat tabel secara manual, jalankan file SQL berikut:
   ```bash
   mysql -u root -p < migration/create_table.sql
   ```
3. Secara default, aplikasi juga akan membuat tabel otomatis menggunakan GORM AutoMigrate saat dijalankan pertama kali.

## 4. Konfigurasi Koneksi Database
Aplikasi menggunakan environment variable `DSN` untuk koneksi ke MySQL.

Format DSN:
```
user:password@tcp(host:port)/database?charset=utf8mb4&parseTime=True&loc=Local
```
Contoh:
```bash
export DSN="root:password@tcp(127.0.0.1:3306)/article?charset=utf8mb4&parseTime=True&loc=Local"
```
Jika tidak diatur, aplikasi menggunakan default:
```
root:@tcp(127.0.0.1:3306)/article?charset=utf8mb4&parseTime=True&loc=Local
```

## 5. Menjalankan Aplikasi
1. Masuk ke folder project:
   ```bash
   cd article_service
   ```
2. Unduh dependency:
   ```bash
   go mod tidy
   ```
3. Jalankan server:
   ```bash
   go run main.go
   ```
4. Server akan berjalan di port 8080:
   ```
   http://localhost:8080
   ```

## 6. Endpoint API
| Method | Endpoint | Deskripsi |
|--------|-----------|-----------|
| POST | `/article/` | Membuat artikel baru |
| GET | `/article/{limit}/{offset}` | Mendapatkan semua artikel dengan pagination |
| GET | `/article/{id}` | Mendapatkan artikel berdasarkan ID |
| PUT / PATCH | `/article/{id}` | Memperbarui artikel berdasarkan ID |
| DELETE | `/article/{id}` | Menghapus artikel berdasarkan ID |

## 7. Validasi Input
| Field | Aturan | Keterangan |
|--------|--------|------------|
| title | required, min=20 | Minimal 20 karakter |
| content | required, min=200 | Minimal 200 karakter |
| category | required, min=3 | Minimal 3 karakter |
| status | required, oneof=publish draft thrash | Hanya boleh salah satu |

## 8. Contoh Request
### POST `/article/`
```json
{
  "title": "Belajar Golang untuk Backend Developer",
  "content": "Ini adalah artikel panjang dengan minimal 200 karakter. Lorem ipsum dolor sit amet, consectetur adipiscing elit. Sed non risus. Suspendisse lectus tortor, dignissim sit amet, adipiscing nec, ultricies sed, dolor.",
  "category": "programming",
  "status": "publish"
}
```

## 9. Contoh Response
**201 Created**
```json
{
  "id": 1,
  "title": "Belajar Golang untuk Backend Developer",
  "content": "Ini adalah artikel panjang...",
  "category": "programming",
  "created_date": "2025-11-01T15:00:00Z",
  "updated_date": "2025-11-01T15:00:00Z",
  "status": "publish"
}
```

## 10. Testing dengan Postman
Gunakan file:
```
postman_collection.json
```
Lalu import ke Postman untuk mencoba semua endpoint (Create, Read, Update, Delete).

## 11. Catatan Tambahan
- Aplikasi akan otomatis membuat tabel `posts` jika belum ada.
- Pastikan MySQL aktif dan dapat diakses sesuai konfigurasi DSN.
- Jika ingin men-deploy dengan Docker, Anda bisa menambahkan file `Dockerfile` dan `docker-compose.yml`.

## 12. Lisensi
MIT License – 2025
