# Golang Project Structure (Feature-Based Architecture)

### Overview

Pada project Golang modern, struktur folder umumnya dibangun berdasarkan **fitur (feature/domain)**, bukan berdasarkan jenis file.

Daripada:

```text
controllers/
services/
repositories/
models/
```

yang memisahkan file berdasarkan tanggung jawab teknis, Go lebih sering menggunakan:

```text
internal/
├── auth/
├── user/
├── package/
└── order/
```

yang memisahkan kode berdasarkan fitur bisnis.

Pendekatan ini dikenal sebagai:

* Package by Feature
* Feature-Based Architecture
* Vertical Slice Architecture


<br/>



# Struktur Project

```text
wedding-api/
│
├── cmd/
│   └── api/
│       └── main.go
│
├── internal/
│   ├── auth/
│   ├── package/
│   ├── user/
│   └── order/
│
├── database/
│
├── routes/
│
├── configs/
│
├── migrations/
│
├── docs/
│
├── go.mod
└── go.sum
```

<br/><br/>



# Folder Explanation

### ```cmd/```

Berisi entry point aplikasi.

Contoh:

```text
cmd/
└── api/
    └── main.go
```

Tanggung jawab:

* Membuat instance Gin
* Load konfigurasi
* Inisialisasi database
* Menjalankan HTTP server

Contoh:

```go
func main() {
    r := gin.Default()

    routes.SetupRoutes(r)

    r.Run(":8080")
}
```



### ```internal/```

Berisi seluruh business logic aplikasi.

Folder ini bersifat private terhadap project karena menggunakan konsep `internal package` milik Go.

Struktur:

```text
internal/
├── auth/
├── package/
├── user/
└── order/
```

Setiap folder mewakili satu domain bisnis.



<br/>



# Feature Structure

Contoh folder package:

```text
internal/package/
│
├── handler.go
├── service.go
├── repository.go
├── model.go
└── dto.go
```

<br/>


## ```handler.go```

Berinteraksi langsung dengan Gin.

Tugas:

* Menerima request
* Parsing JSON
* Mengirim response
* Memanggil service

Contoh:

```go
func CreatePackage(c *gin.Context)
```

<br/>



## ```service.go```

Berisi business logic.

Tugas:

* Validasi data
* Menjalankan aturan bisnis
* Mengatur alur proses

Contoh:

```go
func CreatePackage(req CreatePackageRequest)
```

Service tidak boleh mengetahui detail HTTP.


<br/>


## ```repository.go```

Berinteraksi dengan database.

Tugas:

* Query database
* Insert data
* Update data
* Delete data

Contoh:

```go
func Create(pkg Package) error
func FindAll() ([]Package, error)
```

Repository tidak boleh mengetahui HTTP ataupun Gin.


<br/>



## ```model.go```

Representasi entity/domain.

Contoh:

```go
type Package struct {
    ID          int
    Name        string
    Price       int
    Description string
}
```

Biasanya digunakan untuk:

* Database model
* Domain entity


<br/>



## ```dto.go```

Data Transfer Object.

Digunakan untuk request dan response API.

Contoh:

```go
type CreatePackageRequest struct {
    Name        string `json:"name"`
    Price       int    `json:"price"`
    Description string `json:"description"`
}
```

Tujuan DTO:

* Memisahkan data API dengan model database.
* Mencegah over-exposure field.


<br/>


## ```database/```

Berisi konfigurasi database.

Contoh:

```text
database/
└── postgres.go
```

Tugas:

* Membuat koneksi database
* Menyimpan instance database

Contoh:

```go
var DB *gorm.DB
```

<br/>

## ```routes/```

Berisi pendaftaran endpoint.

Contoh:

```text
routes/
└── routes.go
```

```go
func SetupRoutes(r *gin.Engine)
```

Contoh:

```go
r.POST("/login", auth.Login)

r.GET("/packages", packages.GetPackages)

r.POST("/packages", packages.CreatePackage)
```


<br/>


## ```configs/```

Berisi konfigurasi aplikasi.

Contoh:

```text
configs/
├── app.go
└── env.go
```

Digunakan untuk:

* Port
* JWT Secret
* Database URL
* Environment


<br/>


## ```migrations/```

Berisi file migrasi database.

Contoh:

```text
migrations/
├── 001_create_users.sql
├── 002_create_packages.sql
└── 003_create_orders.sql
```

<br/>


## ```docs/```

Berisi dokumentasi project.

Contoh:

```text
docs/
├── architecture.md
├── api.md
└── erd.png
```


<br/>


# Request Flow

```text
Client
   │
   ▼
Routes
   │
   ▼
Handler
   │
   ▼
Service
   │
   ▼
Repository
   │
   ▼
Database
```

Contoh:

```text
POST /packages
      │
      ▼
Package Handler
      │
      ▼
Package Service
      │
      ▼
Package Repository
      │
      ▼
PostgreSQL
```


<br/>



# Learning Roadmap

Tahap 1

```text
Gin
Routing
JSON Request
JSON Response
CRUD Memory
```

Tahap 2

```text
Repository Layer
PostgreSQL
GORM
```

Tahap 3

```text
JWT Authentication
Middleware
Authorization
```

Tahap 4

```text
Dependency Injection
Environment Config
Testing
```

Tahap 5

```text
Docker
CI/CD
Redis
Message Queue
```


<br/>


# Recommended Structure For Learning

```text
wedding-api/
│
├── cmd/
│   └── api/
│
├── internal/
│   ├── auth/
│   └── packages/
│       ├── dto.go
│       ├── handler.go
│       ├── model.go
│       ├── repository.go
│       └── service.go
│
├── database/
├── routes/
└── go.mod
```

Struktur ini cukup sederhana untuk dipelajari, tetapi sudah sangat dekat dengan pola yang digunakan pada startup dan perusahaan yang menggunakan Golang.



<br/>

#### Statement

> modul pembelajaran ini dibuat oleh benaya joshua dari kamar320 <br/>
**website**: [kamar320.com](https://www.kamar320.com/) <br/>
**instagram**: [@inside.kamar320](https://www.instagram.com/inside.kamar320/) <br/>
**email**: information@kamar320.com <br/>
>
