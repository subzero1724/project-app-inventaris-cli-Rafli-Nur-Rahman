# 📦 Project Aplikasi Sistem Inventaris Kantor (CLI)

Aplikasi **Sistem Inventaris Kantor** berbasis **Command Line Interface (CLI)** menggunakan bahasa pemrograman **Go (Golang)**.

Aplikasi ini digunakan untuk mengelola **kategori barang**, **data inventaris**, **pengecekan barang yang perlu diganti**, serta **laporan nilai investasi dan depresiasi**, dengan penyimpanan data menggunakan **PostgreSQL**.

---

## 👤 Informasi Umum

* **Nama Project**: project-app-inventaris-cli-rafli
* **Bahasa**: Go (Golang)
* **Database**: PostgreSQL
* **Interface**: Command Line Interface (CLI)
* **Parsing CLI**: Cobra
* **Project**: Individu

---

## 📂 Struktur Folder

```text
project-app-inventaris-cli-rafli/
│
├── cmd/
│   └── root.go
│
├── config/
│   └── database.go
│
├── internal/
│   ├── models/
|   |   ├── category_test.go
|   |   ├── item_test.go
│   │   ├── category.go
│   │   └── item.go
│   │
│   ├── repo/
│   │   ├── category_repo.go
│   │   └── item_repo.go
│   │
│   ├── service/
│   │   ├── category_service.go
│   │   └── item_service.go
│   │
│   ├── handler/
│   │   ├── category_handler.go
│   │   └── item_handler.go
│   │
│   └── utils/
│       ├── table.go
|       ├── validation_test.go
│       └── validation.go
├── migrations/
│   └── inventory.sql
│
├── go.mod
├── go.sum
└── main.go
```

---

## 🧩 Fitur Aplikasi

### ✅ Fitur Kategori Barang
* Menampilkan daftar kategori
* Menambahkan kategori baru
* Melihat detail kategori berdasarkan ID
* Mengedit kategori
* Menghapus kategori

### ✅ Fitur Manajemen Barang Inventaris
* Menampilkan seluruh barang inventaris
* Menambahkan barang baru
* Melihat detail barang berdasarkan ID
* Mengedit data barang
* Menghapus barang
* Relasi barang dengan kategori

### ✅ Laporan & Analisis
* **Barang Ganti**: Menampilkan barang yang telah digunakan lebih dari 100 hari.
* **Investasi**: Menampilkan total nilai investasi seluruh barang.
* **Depresiasi**: Menghitung penyusutan nilai barang (Saldo Menurun 20% per tahun).

### ✅ Fitur Tambahan
* Pencarian barang berdasarkan nama
* Tampilan tabel rapi menggunakan `tabwriter`
* Validasi data (input kosong & duplikasi)
* Error handling konsisten

---

## 🛠️ Persiapan & Instalasi

Sebelum menjalankan aplikasi, pastikan Anda telah menginstal **Go** dan **PostgreSQL**.

### 1. Clone Repository & Install Dependencies
Masuk ke folder project dan unduh library yang dibutuhkan.

```bash
# Masuk ke direktori project
cd project-app-inventaris-cli-rafli

# Download dependencies
go mod tidy
```

### 2. Setup Database
Buat database dan import tabel yang diperlukan.

```sql
-- Masuk ke terminal psql
psql -U postgres

-- Buat database baru
CREATE DATABASE inventaris;
```

Import struktur tabel dari file migrasi:
```bash
# Sesuaikan user 'postgres' dengan user database lokal Anda
sudo -u postgres psql -d inventaris -f migrations/inventory.sql
```

### 3. Konfigurasi Koneksi
Buka file `config/database.go` dan sesuaikan string koneksi dengan kredensial PostgreSQL Anda:

```go
// Contoh konfigurasi
connStr := "host=localhost user=postgres password=password123 dbname=inventaris sslmode=disable"
```

---

## ▶️ Cara Menjalankan Aplikasi

Anda bisa menjalankan aplikasi langsung menggunakan `go run` atau melakukan build menjadi binary file.

**Cara 1: Langsung Run**
```bash
go run main.go
```
*Catatan: Jika dijalankan tanpa argumen, akan muncul pesan bantuan (help).*

**Cara 2: Build Binary (Opsional)**
```bash
go build -o inventaris
./inventaris [command]
```

---

## 📖 Panduan Penggunaan (CRUD Command)

Berikut adalah daftar lengkap perintah untuk mengelola data menggunakan CLI.

### 📦 1. Manajemen Kategori (`category`)

| Fungsi | Command | Contoh Penggunaan |
| :--- | :--- | :--- |
| **List (Lihat Semua)** | `category list` | `go run main.go category list` |
| **Create (Tambah)** | `category add` | `go run main.go category add --name "Elektronik" --desc "Peralatan Listrik"` |
| **Detail (Lihat Satu)** | `category detail [ID]` | `go run main.go category detail 1` |
| **Update (Edit)** | `category update [ID]` | `go run main.go category update 1 --name "Gadget" --desc "Handphone & Laptop"` |
| **Delete (Hapus)** | `category delete [ID]` | `go run main.go category delete 1` |

### 🖥️ 2. Manajemen Barang (`item`)

| Fungsi | Command | Contoh Penggunaan |
| :--- | :--- | :--- |
| **List (Lihat Semua)** | `item list` | `go run main.go item list` |
| **Search (Cari)** | `item list --name` | `go run main.go item list --name "Macbook"` |
| **Create (Tambah)** | `item add` | `go run main.go item add --name "Macbook Pro" --price 20000000 --category 1` |
| **Detail (Lihat Satu)** | `item detail [ID]` | `go run main.go item detail 5` |
| **Update (Edit)** | `item update [ID]` | `go run main.go item update 5 --name "Macbook Air" --price 18000000` |
| **Delete (Hapus)** | `item delete [ID]` | `go run main.go item delete 5` |

### 📊 3. Laporan & Pengecekan

| Fungsi | Command | Deskripsi |
| :--- | :--- | :--- |
| **Cek Ganti** | `item replace` | Menampilkan barang yang sudah > 100 hari (perlu maintenance/ganti). |
| **Total Investasi** | `item investment` | Menampilkan total nilai uang dari seluruh aset. |
| **Cek Depresiasi** | `item depreciation [ID]` | Menghitung penurunan nilai aset berdasarkan ID barang. |

---

## 🧪 Menjalankan Unit Test

Aplikasi ini dilengkapi dengan unit testing untuk memastikan logika berjalan dengan benar.

```bash
# Menjalankan seluruh test
go test ./...

# Menjalankan test dengan laporan coverage
go test ./... -cover
```
