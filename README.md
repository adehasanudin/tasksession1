# Task Session 1 - API Kategori + Dashboard Testing

Project sederhana berbasis Go untuk CRUD kategori tanpa database (in-memory) dan halaman dashboard untuk mencoba endpoint langsung dari browser.

## Fitur
- CRUD kategori: list, detail, tambah, update, delete
- Seed data awal (15 kategori)
- Health check endpoint
- Dashboard testing di root `/` untuk mencoba semua endpoint

## Menjalankan Aplikasi
```
go run main.go
```
Server berjalan di `http://localhost:8080`.

## Endpoint
- GET `/health`
- GET `/api/categories`
- POST `/api/categories`
- GET `/api/categories/{id}`
- PUT `/api/categories/{id}`
- DELETE `/api/categories/{id}`

## Dashboard Testing
Buka `http://localhost:8080` lalu gunakan tombol untuk mencoba endpoint. Base URL otomatis mengikuti domain/host saat diakses.

## Contoh Payload GET by ID
GET `/api/categories/1`
```json
{
  "id": 1,
  "name": "Peralatan Dapur",
  "description": "Kebutuhan memasak harian seperti panci, wajan, dan alat masak."
}
```
