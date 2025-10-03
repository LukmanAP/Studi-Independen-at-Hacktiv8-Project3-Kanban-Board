# Kanban Board Golang – REST API

Proyek ini adalah backend REST API untuk aplikasi Kanban Board yang dibangun menggunakan Golang, Gin (HTTP framework), GORM (ORM), PostgreSQL, JWT untuk autentikasi, bcrypt untuk hashing password, dan godotenv untuk konfigurasi environment.

## Arsitektur & Teknologi
- HTTP Framework: Gin
- ORM: GORM (Driver: postgres)
- Database: PostgreSQL
- Auth: JWT (JSON Web Token)
- Password hashing: bcrypt
- Validasi payload: go-playground/validator
- Konfigurasi env: godotenv
- Pola arsitektur: Handler (Controller) → Service (Business Logic) → Repository (Data Access) → Database + Middleware

Struktur folder utama:
- `handler/` – mendefinisikan endpoints dan mengelola HTTP request/response
- `service/` – business logic, validasi payload, generate token, dll
- `repository/` – akses database menggunakan GORM
- `entity/` – model entitas (User, Category, Task)
- `dto/` – data transfer objects untuk request/response
- `pkg/middlewares/` – Authentication & Authorization middleware
- `infrastructure/config/` – load configuration (.env)
- `infrastructure/database/` – koneksi DB dan seed data

## Prasyarat
- Golang 1.21+
- PostgreSQL berjalan dan memiliki database sesuai konfigurasi
- Mengisi file `.env`

## Konfigurasi Environment (.env)
Aplikasi membaca environment dari file `.env`. Contoh:
```
DB_HOST=localhost
DB_PORT=5432
DB_USER=postgres
DB_PASSWORD=your_password
DB_NAME=project3
DB_DIALECT=postgres
JWT_SECRET_KEY=your_jwt_secret
PORT=8080
```
Catatan:
- `DB_NAME` diset ke `project3` (lihat file .env).
- `DB_DIALECT` gunakan `postgres`.
- `JWT_SECRET_KEY` wajib diisi untuk generasi/validasi JWT.

## Database & Migrasi
- Saat aplikasi start, GORM akan `AutoMigrate` untuk tabel `User`, `Category`, dan `Task`.
- Terdapat seeding admin otomatis: jika belum ada, dibuat user admin dengan:
  - FullName: `admin`
  - Email: `admin@mail.com`
  - Password: `admin123` (akan di-hash sebelum tersimpan)
  - Role: `admin`

## Menjalankan Aplikasi
1. Pastikan PostgreSQL berjalan dan database sesuai `.env` tersedia.
2. Isi file `.env` seperti contoh di atas.
3. Jalankan aplikasi:
   ```bash
   go run .
   ```
4. Server akan listen pada port dari env, misal: `http://localhost:8080`.

## Autentikasi
Gunakan header:
```
Authorization: Bearer <token>
```
Token didapat dari endpoint `/users/login`.

## Aturan Otorisasi
- Endpoint kategori (POST/PATCH/DELETE) hanya bisa diakses oleh `admin`.
- Update/DELETE task hanya bisa oleh pemilik task atau admin.

## Format Error
Response error konsisten dengan struktur:
```json
{
  "message": "deskripsi error",
  "status": 400,
  "error": "BAD_REQUEST"
}
```
Nilai `error` dapat berupa: `INTERNAL_SERVER_ERROR`, `BAD_REQUEST`, `INVALID_REQUEST_BODY`, `NOT_FOUND`, `NOT_AUTHORIZED`.

## Referensi API

### Users

1) Register – `POST /users/register`
- Request body (NewUserRequest):
```json
{
  "full_name": "John Doe",
  "email": "john@example.com",
  "password": "secret123"
}
```
- Response (NewUserResponse):
```json
{
  "id": 1,
  "full_name": "John Doe",
  "email": "john@example.com",
  "created_at": "2024-01-01T00:00:00Z"
}
```

2) Login – `POST /users/login`
- Request body (NewLoginRequest):
```json
{
  "email": "john@example.com",
  "password": "secret123"
}
```
- Response (NewLoginResponse):
```json
{
  "token": "<jwt_token>"
}
```

3) Update Account – `PUT /users/update-account` (Auth: Bearer token)
- Request body (UpdateUserRequest):
```json
{
  "id": 1,
  "full_name": "John Updated",
  "email": "john.updated@example.com"
}
```
- Response (UpdateUserResponse):
```json
{
  "id": 1,
  "full_name": "John Updated",
  "email": "john.updated@example.com",
  "updated_at": "2024-01-02T00:00:00Z"
}
```

4) Delete Account – `DELETE /users/delete-account` (Auth: Bearer token)
- Tanpa body. Menghapus akun pengguna terautentikasi.

### Categories

1) Get Categories – `GET /categories` (Auth: Bearer token)
- Response (array of GetCategoriesResponse):
```json
[
  {
    "id": 1,
    "type": "Backlog",
    "created_at": "2024-01-01T00:00:00Z",
    "updated_at": "2024-01-01T00:00:00Z",
    "Tasks": [
      {
        "id": 10,
        "title": "Task A",
        "description": "Desc",
        "user_id": 1,
        "category_id": 1,
        "created_at": "2024-01-01T00:00:00Z",
        "updated_at": "2024-01-01T00:00:00Z"
      }
    ]
  }
]
```

2) Create Category – `POST /categories` (Auth: admin)
- Request (NewCategoryRequest):
```json
{ "type": "Backlog" }
```
- Response (NewCategoryResponse):
```json
{
  "id": 1,
  "type": "Backlog",
  "created_at": "2024-01-01T00:00:00Z"
}
```

3) Update Category – `PATCH /categories/:categoryId` (Auth: admin)
- Request (UpdateCategoryRequest):
```json
{ "id": 1, "type": "Todo" }
```
- Response (UpdateCategoryResponse):
```json
{
  "id": 1,
  "type": "Todo",
  "updated_at": "2024-01-02T00:00:00Z"
}
```

4) Delete Category – `DELETE /categories/:categoryId` (Auth: admin)
- Tanpa body. Menghapus kategori berdasarkan `categoryId`.

### Tasks

1) Get Tasks – `GET /tasks` (Auth: Bearer token)
- Response (array of GetTasksResponse) – termasuk info user pembuat task:
```json
[
  {
    "id": 10,
    "title": "Task A",
    "status": false,
    "description": "Desc",
    "user_id": 1,
    "category_id": 1,
    "created_at": "2024-01-01T00:00:00Z",
    "User": { "id": 1, "email": "john@example.com", "full_name": "John Doe" }
  }
]
```

2) Create Task – `POST /tasks` (Auth: Bearer token)
- Request (NewTaskRequest):
```json
{
  "title": "Implement API",
  "description": "Create endpoints",
  "category_id": 1,
  "user_id": 1
}
```
- Response (NewTaskResponse):
```json
{
  "id": 10,
  "title": "Implement API",
  "status": false,
  "description": "Create endpoints",
  "user_id": 1,
  "category_id": 1,
  "created_at": "2024-01-01T00:00:00Z"
}
```

3) Update Task – `PUT /tasks/:taskId` (Auth: owner/admin)
- Request (UpdateTaskRequest):
```json
{ "id": 10, "title": "Implement API v2", "description": "Improve endpoints" }
```
- Response (UpdateTaskResponse):
```json
{
  "id": 10,
  "title": "Implement API v2",
  "description": "Improve endpoints",
  "status": false,
  "user_id": 1,
  "category_id": 1,
  "updated_at": "2024-01-02T00:00:00Z"
}
```

4) Update Task Status – `PATCH /tasks/update-status/:taskId` (Auth: owner/admin)
- Request (UpdateTaskStatusRequest):
```json
{ "id": 10, "status": true }
```
- Response (UpdateTaskResponse) – status berubah sesuai input.

5) Update Task Category – `PATCH /tasks/update-category/:taskId` (Auth: owner/admin)
- Request (UpdateTaskCategoryRequest):
```json
{ "id": 10, "category_id": 2 }
```
- Response (UpdateTaskResponse) – category_id berubah sesuai input.

6) Delete Task – `DELETE /tasks/:taskId` (Auth: owner/admin)
- Tanpa body. Menghapus task berdasarkan `taskId`.

## Contoh Penggunaan (curl)
Login dan akses endpoint:
```bash
# Login
echo '{"email":"admin@mail.com","password":"admin123"}' \
| curl -s -X POST http://localhost:8080/users/login \
  -H 'Content-Type: application/json' \
  -d @-

# Gunakan token dari respons untuk Authorization header:
TOKEN=<jwt_token>
curl -s http://localhost:8080/tasks -H "Authorization: Bearer $TOKEN"
```

## Catatan Tambahan
- Password disimpan dalam bentuk hash (bcrypt) lewat hook `BeforeCreate` pada model `User`.
- Pastikan semua field berlabel `validate:"required"` pada DTO dipenuhi agar tidak gagal validasi.
- Untuk environment production (Railway), sesuaikan variabel env sesuai layanan tersebut.

## Dokumentasi API (Swagger)
Swagger UI sudah terintegrasi di proyek ini dan dapat digunakan untuk eksplorasi serta pengujian endpoint secara interaktif.

### Cara Menggunakan Swagger UI
1) Jalankan server:
```bash
go run .
```
2) Buka Swagger UI di browser:
```
http://localhost:8080/swagger/index.html
```
3) Klik tombol "Authorize" di kanan atas, lalu masukkan header Authorization dalam format:
```
Bearer <jwt_token>
```
Token dapat diperoleh dari endpoint `POST /users/login` (lihat bagian Referensi API di atas).
4) Gunakan tombol "Try it out" pada setiap endpoint untuk mengirim request langsung dari Swagger UI.

### Regenerasi Dokumentasi Swagger
Jika Anda mengubah atau menambahkan anotasi Swagger di kode:
- Pastikan CLI `swag` terpasang (sekali saja):
```bash
go install github.com/swaggo/swag/cmd/swag@v1.16.6
```
- Generate ulang file dokumentasi:
```bash
swag init -g main.go -o docs
```
- Jalankan kembali server jika diperlukan, lalu akses kembali `http://localhost:8080/swagger/index.html`.

### Catatan
- Endpoint dokumentasi tersedia di: `/swagger/*any` (misalnya `.../swagger/index.html`).
- Skema keamanan yang digunakan: `BearerAuth` (JWT di header `Authorization`).
- Gunakan token yang valid agar endpoint yang membutuhkan autentikasi dapat diakses dari Swagger UI.